package handlers

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/Aunali321/korus/internal/models"
)

type historyRequest struct {
	SongID           int64   `json:"song_id" validate:"required"`
	DurationListened int     `json:"duration_listened"`
	Timestamp        *int64  `json:"timestamp"`
	Source           string  `json:"source"`
	CompletionRate   float64 `json:"completion_rate"`
}

// RecordHistory godoc
// @Summary Record play history
// @Tags History
// @Accept json
// @Produce json
// @Param body body historyRequest true "history"
// @Success 200 {object} map[string]bool
// @Router /history [post]
// @Security BearerAuth
func (h *Handler) RecordHistory(c echo.Context) error {
	user, _ := currentUser(c)
	var req historyRequest
	if err := bindAndValidate(c, &req); err != nil {
		return err
	}
	playedAt := time.Now()
	if req.Timestamp != nil {
		playedAt = time.Unix(*req.Timestamp, 0)
	}
	err := h.stats.Record(c.Request().Context(), user.ID, models.PlayHistory{
		SongID:           req.SongID,
		PlayedAt:         playedAt,
		DurationListened: req.DurationListened,
		CompletionRate:   req.CompletionRate,
		Source:           req.Source,
	})
	if err != nil {
		return serviceError(err, "song not found", "HISTORY_SAVE_FAILED")
	}
	return c.JSON(http.StatusOK, map[string]bool{"success": true})
}

// ListHistory godoc
// @Summary List play history
// @Tags History
// @Produce json
// @Param limit query int false "limit (default 50, max 200)"
// @Param offset query int false "offset"
// @Success 200 {array} models.PlayHistory
// @Router /history [get]
// @Security BearerAuth
func (h *Handler) ListHistory(c echo.Context) error {
	user, _ := currentUser(c)
	limit, offset := parseLimitOffset(c, 50, 200)
	plays, err := h.stats.History(c.Request().Context(), user.ID, limit, offset)
	if err != nil {
		return serviceError(err, "history not found", "HISTORY_QUERY_FAILED")
	}
	return c.JSON(http.StatusOK, plays)
}
