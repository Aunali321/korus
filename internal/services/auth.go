package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/Aunali321/korus/internal/models"
)

type AuthService struct {
	db         *sql.DB
	jwtSecret  []byte
	tokenTTL   time.Duration
	refreshTTL time.Duration
}

func NewAuthService(db *sql.DB, secret []byte, tokenTTL, refreshTTL time.Duration) *AuthService {
	return &AuthService{db: db, jwtSecret: secret, tokenTTL: tokenTTL, refreshTTL: refreshTTL}
}

// mediaTokenTTL outlasts a listening session, so a paused or backgrounded stream
// keeps access to its song while session tokens rotate underneath it. Logout
// ends it sooner, since the token is bound to the login.
const mediaTokenTTL = 24 * time.Hour

type Tokens struct {
	Access  string
	Refresh string
}

func (s *AuthService) Register(ctx context.Context, username, email, password string) (models.User, Tokens, error) {
	if username == "" || email == "" || password == "" {
		return models.User{}, Tokens{}, errors.New("missing credentials")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return models.User{}, Tokens{}, fmt.Errorf("hash password: %w", err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.User{}, Tokens{}, err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `
		INSERT INTO users (username, password_hash, email, role)
		VALUES (?, ?, ?, 'user')
	`, username, string(hash), email)
	if err != nil {
		return models.User{}, Tokens{}, fmt.Errorf("insert user: %w", err)
	}
	id, _ := res.LastInsertId()
	user := models.User{
		ID:           id,
		Username:     username,
		Email:        email,
		PasswordHash: string(hash),
		Role:         "user",
		CreatedAt:    time.Now(),
	}
	tokens, err := s.issueTokens(ctx, tx, user, uuid.NewString())
	if err != nil {
		return models.User{}, Tokens{}, err
	}
	return user, tokens, tx.Commit()
}

func (s *AuthService) Login(ctx context.Context, username, password string) (models.User, Tokens, error) {
	var user models.User
	err := s.db.QueryRowContext(ctx, `
		SELECT id, username, password_hash, email, role, onboarded, created_at
		FROM users
		WHERE username = ?
	`, username).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Email, &user.Role, &user.Onboarded, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.User{}, Tokens{}, errors.New("invalid credentials")
		}
		return models.User{}, Tokens{}, fmt.Errorf("query user: %w", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return models.User{}, Tokens{}, errors.New("invalid credentials")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.User{}, Tokens{}, err
	}
	defer tx.Rollback()

	tokens, err := s.issueTokens(ctx, tx, user, uuid.NewString())
	if err != nil {
		return models.User{}, Tokens{}, err
	}
	return user, tokens, tx.Commit()
}

// issueTokens starts a session within loginID, the refresh chain that rotation
// carries forward from the original sign-in.
func (s *AuthService) issueTokens(ctx context.Context, tx *sql.Tx, user models.User, loginID string) (Tokens, error) {
	sessionID := uuid.NewString()
	expiresAt := time.Now().Add(s.tokenTTL)
	claims := jwt.MapClaims{
		"sub": fmt.Sprintf("%d", user.ID),
		"sid": sessionID,
		"rol": user.Role,
		"exp": expiresAt.Unix(),
		"iat": time.Now().Unix(),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	access, err := tok.SignedString(s.jwtSecret)
	if err != nil {
		return Tokens{}, fmt.Errorf("sign token: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)
	`, sessionID, user.ID, expiresAt); err != nil {
		return Tokens{}, fmt.Errorf("store session: %w", err)
	}
	refresh, err := s.createRefreshToken(ctx, tx, user.ID, sessionID, loginID)
	if err != nil {
		return Tokens{}, err
	}
	return Tokens{Access: access, Refresh: refresh}, nil
}

func (s *AuthService) parseClaims(tokenStr string) (jwt.MapClaims, error) {
	if tokenStr == "" {
		return nil, errors.New("missing token")
	}
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method %v", t.Header["alg"])
		}
		return s.jwtSecret, nil
	})
	if err != nil || !token.Valid {
		return nil, errors.New("invalid token")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}
	return claims, nil
}

func (s *AuthService) ValidateToken(ctx context.Context, tokenStr string) (models.Session, error) {
	claims, err := s.parseClaims(tokenStr)
	if err != nil {
		return models.Session{}, err
	}
	sid, _ := claims["sid"].(string)
	uidStr, _ := claims["sub"].(string)
	var session models.Session
	user := &session.User
	var expires time.Time
	err = s.db.QueryRowContext(ctx, `
		SELECT u.id, u.username, u.password_hash, u.email, u.role, u.onboarded, u.created_at, s.expires_at, rt.login_id
		FROM users u
		JOIN sessions s ON s.user_id = u.id
		JOIN refresh_tokens rt ON rt.session_token = s.token
		WHERE u.id = ? AND s.token = ?
	`, uidStr, sid).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Email, &user.Role, &user.Onboarded, &user.CreatedAt, &expires, &session.LoginID)
	if err != nil {
		return models.Session{}, errors.New("session not found")
	}
	if time.Now().After(expires) {
		_, _ = s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token = ?`, sid)
		return models.Session{}, errors.New("session expired")
	}
	return session, nil
}

// IssueMediaToken signs a token that streams one song for as long as the
// session's login lasts.
func (s *AuthService) IssueMediaToken(session models.Session, songID int64) (models.MediaToken, error) {
	now := time.Now()
	expiresAt := now.Add(mediaTokenTTL)
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":   fmt.Sprintf("%d", session.User.ID),
		"lid":   session.LoginID,
		"song":  songID,
		"scope": "media",
		"exp":   expiresAt.Unix(),
		"iat":   now.Unix(),
	}).SignedString(s.jwtSecret)
	if err != nil {
		return models.MediaToken{}, fmt.Errorf("sign media token: %w", err)
	}
	return models.MediaToken{Token: token, ExpiresAt: expiresAt}, nil
}

// ValidateMediaToken accepts a media token issued for songID while its login
// still holds a live refresh token.
func (s *AuthService) ValidateMediaToken(ctx context.Context, tokenStr string, songID int64) (models.Session, error) {
	claims, err := s.parseClaims(tokenStr)
	if err != nil {
		return models.Session{}, err
	}
	song, _ := claims["song"].(float64)
	if claims["scope"] != "media" || int64(song) != songID {
		return models.Session{}, errors.New("token not valid for this song")
	}
	session := models.Session{}
	session.LoginID, _ = claims["lid"].(string)
	user := &session.User
	var expires time.Time
	err = s.db.QueryRowContext(ctx, `
		SELECT u.id, u.username, u.password_hash, u.email, u.role, u.onboarded, u.created_at, rt.expires_at
		FROM users u
		JOIN refresh_tokens rt ON rt.user_id = u.id
		WHERE u.id = ? AND rt.login_id = ? AND rt.revoked = 0
	`, claims["sub"], session.LoginID).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Email, &user.Role, &user.Onboarded, &user.CreatedAt, &expires)
	if err != nil {
		return models.Session{}, errors.New("login ended")
	}
	if time.Now().After(expires) {
		return models.Session{}, errors.New("login expired")
	}
	return session, nil
}

func (s *AuthService) Logout(ctx context.Context, tokenStr string) error {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		return s.jwtSecret, nil
	})
	if err != nil || !token.Valid {
		return errors.New("invalid token")
	}
	claims, _ := token.Claims.(jwt.MapClaims)
	sid, _ := claims["sid"].(string)
	if sid == "" {
		return errors.New("missing session id")
	}
	_, err = s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token = ?`, sid)
	_, _ = s.db.ExecContext(ctx, `DELETE FROM refresh_tokens WHERE session_token = ?`, sid)
	return err
}

func (s *AuthService) CleanupSessions(ctx context.Context, olderThan time.Duration) (int64, error) {
	cutoff := time.Now().Add(-olderThan)
	res, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at < ?`, cutoff)
	if err != nil {
		return 0, fmt.Errorf("cleanup sessions: %w", err)
	}
	n, _ := res.RowsAffected()
	return n, nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (models.User, Tokens, error) {
	if refreshToken == "" {
		return models.User{}, Tokens{}, errors.New("missing refresh token")
	}
	hash := hashToken(refreshToken)
	var user models.User
	var sessionToken, loginID string
	var expires time.Time
	err := s.db.QueryRowContext(ctx, `
		SELECT rt.session_token, rt.login_id, rt.expires_at, u.id, u.username, u.password_hash, u.email, u.role, u.onboarded, u.created_at
		FROM refresh_tokens rt
		JOIN users u ON u.id = rt.user_id
		WHERE rt.token_hash = ? AND rt.revoked = 0
	`, hash).Scan(&sessionToken, &loginID, &expires, &user.ID, &user.Username, &user.PasswordHash, &user.Email, &user.Role, &user.Onboarded, &user.CreatedAt)
	if err != nil {
		return models.User{}, Tokens{}, errors.New("invalid refresh token")
	}
	if time.Now().After(expires) {
		_, _ = s.db.ExecContext(ctx, `UPDATE refresh_tokens SET revoked = 1 WHERE token_hash = ?`, hash)
		return models.User{}, Tokens{}, errors.New("refresh expired")
	}
	// Revoking and reissuing in one transaction keeps the login alive throughout,
	// so a media token checked mid-rotation still finds it.
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.User{}, Tokens{}, err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `UPDATE refresh_tokens SET revoked = 1 WHERE token_hash = ?`, hash); err != nil {
		return models.User{}, Tokens{}, fmt.Errorf("revoke refresh: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE token = ?`, sessionToken); err != nil {
		return models.User{}, Tokens{}, fmt.Errorf("end session: %w", err)
	}
	tokens, err := s.issueTokens(ctx, tx, user, loginID)
	if err != nil {
		return models.User{}, Tokens{}, err
	}
	return user, tokens, tx.Commit()
}

func (s *AuthService) createRefreshToken(ctx context.Context, tx *sql.Tx, userID int64, sessionToken, loginID string) (string, error) {
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", fmt.Errorf("refresh token: %w", err)
	}
	token := fmt.Sprintf("%x", tokenBytes)
	hash := hashToken(token)
	expires := time.Now().Add(s.refreshTTL)
	_, err := tx.ExecContext(ctx, `
		INSERT INTO refresh_tokens (token_hash, user_id, session_token, login_id, expires_at)
		VALUES (?, ?, ?, ?, ?)
	`, hash, userID, sessionToken, loginID, expires)
	if err != nil {
		return "", fmt.Errorf("store refresh: %w", err)
	}
	return token, nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return fmt.Sprintf("%x", sum[:])
}
