package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/Aunali321/korus/internal/services"
)

// Stats godoc
// @Summary Stats overview
// @Tags Stats
// @Produce json
// @Param period query string false "hour|today|week|month|year|all_time"
// @Param utc_offset query int false "listener's offset from UTC in minutes (default: server zone)"
// @Success 200 {object} models.StatsReport
// @Router /stats [get]
// @Security BearerAuth
func (h *Handler) Stats(c echo.Context) error {
	user, _ := currentUser(c)
	loc, err := listenerLocation(c)
	if err != nil {
		return err
	}
	period := services.ResolvePeriod(c.QueryParam("period"), loc)
	report, err := h.stats.Report(c.Request().Context(), user.ID, period)
	if err != nil {
		return serviceError(err, "not found", "STATS_FAILED")
	}
	return c.JSON(http.StatusOK, report)
}

// Wrapped godoc
// @Summary Wrapped stats
// @Tags Stats
// @Produce json
// @Param period query string false "year|all_time"
// @Param utc_offset query int false "listener's offset from UTC in minutes (default: server zone)"
// @Success 200 {object} models.ListeningSummary
// @Router /stats/wrapped [get]
// @Security BearerAuth
func (h *Handler) Wrapped(c echo.Context) error {
	user, _ := currentUser(c)
	loc, err := listenerLocation(c)
	if err != nil {
		return err
	}
	period := services.ResolvePeriod(c.QueryParam("period"), loc)
	summary, err := h.stats.Summary(c.Request().Context(), user.ID, period, 5, 5)
	if err != nil {
		return serviceError(err, "not found", "WRAPPED_FAILED")
	}
	return c.JSON(http.StatusOK, summary)
}

// Insights godoc
// @Summary Insights
// @Tags Stats
// @Produce json
// @Success 200 {object} models.Insights
// @Router /stats/insights [get]
// @Security BearerAuth
func (h *Handler) Insights(c echo.Context) error {
	user, _ := currentUser(c)
	insights, err := h.stats.Streaks(c.Request().Context(), user.ID)
	if err != nil {
		return serviceError(err, "not found", "INSIGHTS_FAILED")
	}
	return c.JSON(http.StatusOK, insights)
}

// Home godoc
// @Summary Home summary
// @Tags Stats
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /home [get]
// @Security BearerAuth
func (h *Handler) Home(c echo.Context) error {
	user, _ := currentUser(c)
	ctx := c.Request().Context()

	recent, err := h.library.UserSongs(ctx, user.ID, services.SliceRecent, 0, 27)
	if err != nil {
		return serviceError(err, "not found", "HOME_FAILED")
	}
	onRepeat, err := h.library.UserSongs(ctx, user.ID, services.SliceTop, 0, 6)
	if err != nil {
		return serviceError(err, "not found", "HOME_FAILED")
	}
	newAdditions, err := h.library.Albums(ctx, 10)
	if err != nil {
		return serviceError(err, "not found", "HOME_FAILED")
	}

	return c.JSON(http.StatusOK, map[string]any{
		"recent_plays":  recent,
		"on_repeat":     onRepeat,
		"new_additions": newAdditions,
	})
}

func listenerLocation(c echo.Context) (*time.Location, error) {
	raw := c.QueryParam("utc_offset")
	if raw == "" {
		return time.Local, nil
	}
	minutes, err := strconv.Atoi(raw)
	if err != nil || minutes < -14*60 || minutes > 14*60 {
		return nil, echo.NewHTTPError(http.StatusBadRequest, map[string]string{"error": "utc_offset must be minutes between -840 and 840", "code": "BAD_REQUEST"})
	}
	return time.FixedZone("", minutes*60), nil
}
