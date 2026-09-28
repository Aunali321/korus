package api

import (
	"database/sql"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
	"golang.org/x/time/rate"

	"github.com/Aunali321/korus/internal/api/handlers"
	"github.com/Aunali321/korus/internal/api/middleware"
	"github.com/Aunali321/korus/internal/api/validators"
	"github.com/Aunali321/korus/internal/services"
	aisvc "github.com/Aunali321/korus/internal/services/ai"
	"github.com/Aunali321/korus/internal/services/hls"
)

type Deps struct {
	DB                *sql.DB
	DBPath            string
	Auth              *services.AuthService
	Scanner           *services.ScannerService
	Search            *services.SearchService
	Library           *services.LibraryService
	Playlists         *services.PlaylistService
	Stats             *services.StatsService
	Transcoder        *services.Transcoder
	MusicBrainz       *services.MusicBrainzService
	ListenBrainz      *services.ListenBrainzService
	AI                *aisvc.Service
	HLS               *hls.Service
	MediaRoot         string
	AuthRate          int
	AuthWindow        time.Duration
	WebDistPath       string
	RadioDefaultLimit int
}

func New(deps Deps) *echo.Echo {
	e := echo.New()
	e.Validator = validators.New()
	e.HideBanner = true
	e.HTTPErrorHandler = func(err error, c echo.Context) {
		if he, ok := err.(*echo.HTTPError); ok {
			c.JSON(he.Code, he.Message)
			return
		}
		c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal", "code": "INTERNAL_ERROR"})
	}

	e.Use(echomw.Logger())
	e.Use(echomw.Recover())
	e.Use(echomw.CORS())

	h := handlers.New(handlers.Deps{
		DB:                deps.DB,
		DBPath:            deps.DBPath,
		Auth:              deps.Auth,
		Scanner:           deps.Scanner,
		Search:            deps.Search,
		Library:           deps.Library,
		Playlists:         deps.Playlists,
		Stats:             deps.Stats,
		Transcoder:        deps.Transcoder,
		MusicBrainz:       deps.MusicBrainz,
		ListenBrainz:      deps.ListenBrainz,
		AI:                deps.AI,
		MediaRoot:         deps.MediaRoot,
		RadioDefaultLimit: deps.RadioDefaultLimit,
	})
	hlsHandler := handlers.NewHLSHandler(deps.DB, deps.HLS)

	api := e.Group("/api")
	api.GET("/health", h.Health)

	window := deps.AuthWindow
	if window <= 0 {
		window = time.Minute
	}
	rateInt := max(deps.AuthRate, 1)
	authLimiter := echomw.RateLimiterWithConfig(echomw.RateLimiterConfig{
		Skipper:             echomw.DefaultSkipper,
		Store:               echomw.NewRateLimiterMemoryStoreWithConfig(echomw.RateLimiterMemoryStoreConfig{Rate: rate.Limit(float64(rateInt) / window.Seconds()), Burst: rateInt}),
		IdentifierExtractor: func(c echo.Context) (string, error) { return c.RealIP(), nil },
	})
	authGroup := api.Group("/auth", authLimiter)
	authGroup.POST("/register", h.Register)
	authGroup.POST("/login", h.Login)
	authGroup.POST("/refresh", h.Refresh)
	authGroup.POST("/logout", h.Logout, middleware.Auth(deps.Auth))
	authGroup.GET("/me", h.Me, middleware.Auth(deps.Auth))
	authGroup.POST("/onboarded", h.CompleteOnboarding, middleware.Auth(deps.Auth))

	api.GET("/library/songs", h.BrowseSongs, middleware.Auth(deps.Auth))
	api.GET("/library/albums", h.BrowseAlbums, middleware.Auth(deps.Auth))
	api.GET("/library/artists", h.BrowseArtists, middleware.Auth(deps.Auth))
	api.GET("/artists/:id", h.Artist, middleware.Auth(deps.Auth))
	api.GET("/artists/:id/radio-seed", h.ArtistRadioSeed, middleware.Auth(deps.Auth))
	api.GET("/albums/:id", h.Album, middleware.Auth(deps.Auth))
	api.GET("/songs/:id", h.Song, middleware.Auth(deps.Auth))
	api.GET("/search", h.Search, middleware.Auth(deps.Auth))

	// HLS streaming endpoints
	api.GET("/stream/:id/token", h.MediaToken, middleware.Auth(deps.Auth))
	api.GET("/stream/:id", hlsHandler.Stream, middleware.MediaAuth(deps.Auth))
	api.GET("/stream/:id/manifest.m3u8", hlsHandler.Manifest, middleware.MediaAuth(deps.Auth))
	api.GET("/stream/:id/init.mp4", hlsHandler.InitSegment, middleware.MediaAuth(deps.Auth))
	api.GET("/stream/:id/:segment", hlsHandler.Segment, middleware.MediaAuth(deps.Auth))
	api.GET("/streaming/options", hlsHandler.StreamingOptions, middleware.Auth(deps.Auth))
	api.GET("/download/:id", hlsHandler.Download, middleware.MediaAuth(deps.Auth))

	api.GET("/artwork/:id", hlsHandler.Artwork)
	api.GET("/artist-image/:id", hlsHandler.ArtistImage)
	api.GET("/lyrics/:id", hlsHandler.Lyrics, middleware.Auth(deps.Auth))

	api.GET("/playlists", h.ListPlaylists, middleware.Auth(deps.Auth))
	api.POST("/playlists", h.CreatePlaylist, middleware.Auth(deps.Auth))
	api.GET("/playlists/:id", h.GetPlaylist, middleware.Auth(deps.Auth))
	api.PUT("/playlists/:id", h.UpdatePlaylist, middleware.Auth(deps.Auth))
	api.DELETE("/playlists/:id", h.DeletePlaylist, middleware.Auth(deps.Auth))
	api.POST("/playlists/:id/songs", h.AddPlaylistSongs, middleware.Auth(deps.Auth))
	api.DELETE("/playlists/:id/songs", h.RemovePlaylistSongs, middleware.Auth(deps.Auth))
	api.PUT("/playlists/:id/reorder", h.ReorderPlaylistSongs, middleware.Auth(deps.Auth))
	api.POST("/playlists/:id/cover", h.UploadPlaylistCover, middleware.Auth(deps.Auth))
	api.GET("/playlists/:id/cover", h.GetPlaylistCover)

	api.POST("/favorites/songs", h.FavSongs, middleware.Auth(deps.Auth))
	api.DELETE("/favorites/songs", h.UnfavSongs, middleware.Auth(deps.Auth))
	api.POST("/favorites/albums/:id", h.FavAlbum, middleware.Auth(deps.Auth))
	api.DELETE("/favorites/albums/:id", h.UnfavAlbum, middleware.Auth(deps.Auth))
	api.POST("/follows/artists/:id", h.FollowArtist, middleware.Auth(deps.Auth))
	api.DELETE("/follows/artists/:id", h.UnfollowArtist, middleware.Auth(deps.Auth))
	api.GET("/favorites", h.ListFavorites, middleware.Auth(deps.Auth))

	api.POST("/history", h.RecordHistory, middleware.Auth(deps.Auth))
	api.GET("/history", h.ListHistory, middleware.Auth(deps.Auth))

	api.GET("/stats", h.Stats, middleware.Auth(deps.Auth))
	api.GET("/stats/wrapped", h.Wrapped, middleware.Auth(deps.Auth))
	api.GET("/stats/insights", h.Insights, middleware.Auth(deps.Auth))
	api.GET("/home", h.Home, middleware.Auth(deps.Auth))
	api.GET("/radio/:id", h.Radio, middleware.Auth(deps.Auth))

	api.POST("/ai/chat", h.AIChat, middleware.Auth(deps.Auth))
	api.GET("/ai/conversations", h.ListConversations, middleware.Auth(deps.Auth))
	api.GET("/ai/conversations/:id", h.GetConversation, middleware.Auth(deps.Auth))
	api.DELETE("/ai/conversations/:id", h.DeleteConversation, middleware.Auth(deps.Auth))
	api.GET("/ai/wrapped", h.AIWrapped, middleware.Auth(deps.Auth))

	api.GET("/settings", h.GetSettings, middleware.Auth(deps.Auth))
	api.PUT("/settings", h.UpdateSettings, middleware.Auth(deps.Auth))

	api.GET("/player/state", h.GetPlayerState, middleware.Auth(deps.Auth))
	api.PUT("/player/state", h.SavePlayerState, middleware.Auth(deps.Auth))
	api.POST("/player/state", h.SavePlayerState, middleware.Auth(deps.Auth))

	api.POST("/scan", h.StartScan, middleware.Auth(deps.Auth))
	api.GET("/scan/status", h.ScanStatus, middleware.Auth(deps.Auth))

	admin := api.Group("/admin", middleware.Auth(deps.Auth), middleware.AdminOnly)
	admin.GET("/system", h.SystemInfo)
	admin.DELETE("/sessions/cleanup", h.CleanupSessions)
	admin.POST("/musicbrainz/enrich", h.Enrich)
	admin.GET("/settings", h.GetAppSettings)
	admin.PUT("/settings", h.UpdateAppSettings)
	admin.GET("/database/backup", h.BackupDatabase)
	admin.POST("/database/restore", h.RestoreDatabase)

	api.POST("/musicbrainz/submit-listen", h.SubmitListen, middleware.Auth(deps.Auth))
	api.GET("/musicbrainz/recommendations", h.Recommendations, middleware.Auth(deps.Auth))

	// SPA fallback: serve static files, fall back to index.html for client-side routing
	if deps.WebDistPath != "" {
		e.Use(spaMiddleware(deps.WebDistPath))
	}

	return e
}

func spaMiddleware(distPath string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			path := c.Request().URL.Path

			// Skip API and swagger routes
			if strings.HasPrefix(path, "/api") || strings.HasPrefix(path, "/swagger") {
				return next(c)
			}

			// Check if file exists in dist folder
			filePath := distPath + path
			if _, err := os.Stat(filePath); err == nil {
				return c.File(filePath)
			}

			// Serve index.html for SPA routes
			return c.File(distPath + "/index.html")
		}
	}
}
