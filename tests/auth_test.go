package tests

import (
	"context"
	"database/sql"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"github.com/Aunali321/korus/internal/db"
	"github.com/Aunali321/korus/internal/services"
)

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()
	database, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	database.SetMaxOpenConns(1) // each connection to ":memory:" is its own database
	if err := db.RunMigrations(database); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return database
}

func TestAuthRegisterLoginRefresh(t *testing.T) {
	database := newTestDB(t)
	defer database.Close()
	auth := services.NewAuthService(database, []byte("secret"), time.Hour, 24*time.Hour)

	user, tokens, err := auth.Register(context.Background(), "tester", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if tokens.Access == "" || tokens.Refresh == "" {
		t.Fatalf("expected access and refresh tokens")
	}

	user2, tokens2, err := auth.Login(context.Background(), "tester", "password123")
	if err != nil || user2.ID != user.ID {
		t.Fatalf("login failed: %v", err)
	}
	if tokens2.Access == "" || tokens2.Refresh == "" {
		t.Fatalf("expected tokens on login")
	}

	_, tokens3, err := auth.Refresh(context.Background(), tokens2.Refresh)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if tokens3.Access == tokens2.Access {
		t.Fatalf("access token should rotate on refresh")
	}
}

// A media token streams exactly one song for as long as its login lasts: it
// survives session rotation, ends at logout, and never stands in for a session
// token.
func TestMediaTokenScope(t *testing.T) {
	database := newTestDB(t)
	defer database.Close()
	ctx := context.Background()
	auth := services.NewAuthService(database, []byte("secret"), time.Hour, 24*time.Hour)

	user, tokens, err := auth.Register(ctx, "listener", "listener@example.com", "password123")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	session, err := auth.ValidateToken(ctx, tokens.Access)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	media, err := auth.IssueMediaToken(session, 7)
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	if time.Until(media.ExpiresAt) < 23*time.Hour {
		t.Fatalf("media token expires at %v, want about a day out", media.ExpiresAt)
	}

	if got, err := auth.ValidateMediaToken(ctx, media.Token, 7); err != nil || got.User.ID != user.ID {
		t.Fatalf("media token for its song: user %d, err %v", got.User.ID, err)
	}
	if _, err := auth.ValidateMediaToken(ctx, media.Token, 8); err == nil {
		t.Fatal("media token must not stream another song")
	}
	if _, err := auth.ValidateMediaToken(ctx, tokens.Access, 7); err == nil {
		t.Fatal("a session token is not a media token")
	}
	if _, err := auth.ValidateToken(ctx, media.Token); err == nil {
		t.Fatal("a media token must not authorize the rest of the API")
	}

	_, rotated, err := auth.Refresh(ctx, tokens.Refresh)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if _, err := auth.ValidateToken(ctx, tokens.Access); err == nil {
		t.Fatal("refresh should end the old session")
	}
	if _, err := auth.ValidateMediaToken(ctx, media.Token, 7); err != nil {
		t.Fatalf("media token should survive session rotation: %v", err)
	}

	_, other, err := auth.Login(ctx, "listener", "password123")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if err := auth.Logout(ctx, other.Access); err != nil {
		t.Fatalf("logout other login: %v", err)
	}
	if _, err := auth.ValidateMediaToken(ctx, media.Token, 7); err != nil {
		t.Fatalf("another login's logout must not end this one: %v", err)
	}

	if err := auth.Logout(ctx, rotated.Access); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if _, err := auth.ValidateMediaToken(ctx, media.Token, 7); err == nil {
		t.Fatal("logout should end the login's media tokens")
	}
}
