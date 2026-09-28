package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/Aunali321/korus/internal/services"
)

type browseRequest struct {
	Sort  services.SortKey `query:"sort"`
	Order string           `query:"order" validate:"omitempty,oneof=asc desc"`
	Q     string           `query:"q"`
}

// browseParams reads a library listing request. Without an explicit order,
// recently added lists newest first and every other key ascends.
func browseParams(c echo.Context) (services.Browse, error) {
	req := browseRequest{Sort: services.SortAdded}
	if err := bindAndValidate(c, &req); err != nil {
		return services.Browse{}, err
	}
	limit, offset := parseLimitOffset(c, 100, 500)
	desc := req.Order == "desc" || (req.Order == "" && req.Sort == services.SortAdded)
	return services.Browse{Sort: req.Sort, Desc: desc, Filter: req.Q, Limit: limit, Offset: offset}, nil
}

// BrowseSongs godoc
// @Summary List library songs
// @Tags Library
// @Produce json
// @Param sort query string false "added, title, artist, album, year or random (default added)"
// @Param order query string false "asc or desc (default desc for added, asc otherwise)"
// @Param q query string false "filter across title, album and artist"
// @Param limit query int false "max items (default 100, max 500)"
// @Param offset query int false "offset"
// @Success 200 {object} services.Page[models.Song]
// @Failure 400 {object} map[string]string
// @Router /library/songs [get]
// @Security BearerAuth
func (h *Handler) BrowseSongs(c echo.Context) error {
	b, err := browseParams(c)
	if err != nil {
		return err
	}
	page, err := h.library.BrowseSongs(c.Request().Context(), b)
	if err != nil {
		return serviceError(err, "not found", "LIBRARY_FAILED")
	}
	return c.JSON(http.StatusOK, page)
}

// BrowseAlbums godoc
// @Summary List library albums
// @Tags Library
// @Produce json
// @Param sort query string false "added, title, artist or year (default added)"
// @Param order query string false "asc or desc (default desc for added, asc otherwise)"
// @Param q query string false "filter across title and album artist"
// @Param limit query int false "max items (default 100, max 500)"
// @Param offset query int false "offset"
// @Success 200 {object} services.Page[models.Album]
// @Failure 400 {object} map[string]string
// @Router /library/albums [get]
// @Security BearerAuth
func (h *Handler) BrowseAlbums(c echo.Context) error {
	b, err := browseParams(c)
	if err != nil {
		return err
	}
	page, err := h.library.BrowseAlbums(c.Request().Context(), b)
	if err != nil {
		return serviceError(err, "not found", "LIBRARY_FAILED")
	}
	return c.JSON(http.StatusOK, page)
}

// BrowseArtists godoc
// @Summary List library artists
// @Tags Library
// @Produce json
// @Param sort query string false "added or name (default added)"
// @Param order query string false "asc or desc (default desc for added, asc otherwise)"
// @Param q query string false "filter by name"
// @Param limit query int false "max items (default 100, max 500)"
// @Param offset query int false "offset"
// @Success 200 {object} services.Page[models.Artist]
// @Failure 400 {object} map[string]string
// @Router /library/artists [get]
// @Security BearerAuth
func (h *Handler) BrowseArtists(c echo.Context) error {
	b, err := browseParams(c)
	if err != nil {
		return err
	}
	page, err := h.library.BrowseArtists(c.Request().Context(), b)
	if err != nil {
		return serviceError(err, "not found", "LIBRARY_FAILED")
	}
	return c.JSON(http.StatusOK, page)
}

// Artist godoc
// @Summary Get artist by id
// @Tags Library
// @Produce json
// @Param id path int true "Artist ID"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} map[string]string
// @Router /artists/{id} [get]
// @Security BearerAuth
func (h *Handler) Artist(c echo.Context) error {
	ctx := c.Request().Context()
	id := pathID(c, "id")

	artist, err := h.library.Artist(ctx, id)
	if err != nil {
		return serviceError(err, "artist not found", "ARTIST_FAILED")
	}
	albums, err := h.library.AlbumsByArtist(ctx, id)
	if err != nil {
		return serviceError(err, "artist not found", "ARTIST_FAILED")
	}
	songs, err := h.library.SongsByArtist(ctx, id)
	if err != nil {
		return serviceError(err, "artist not found", "ARTIST_FAILED")
	}

	return c.JSON(http.StatusOK, map[string]any{
		"id":         artist.ID,
		"name":       artist.Name,
		"bio":        artist.Bio,
		"image_path": artist.ImagePath,
		"mbid":       artist.MBID,
		"albums":     albums,
		"songs":      songs,
	})
}

// Album godoc
// @Summary Get album by id
// @Tags Library
// @Produce json
// @Param id path int true "Album ID"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} map[string]string
// @Router /albums/{id} [get]
// @Security BearerAuth
func (h *Handler) Album(c echo.Context) error {
	ctx := c.Request().Context()
	id := pathID(c, "id")

	album, err := h.library.Album(ctx, id)
	if err != nil {
		return serviceError(err, "album not found", "ALBUM_FAILED")
	}
	songs, err := h.library.SongsByAlbum(ctx, id)
	if err != nil {
		return serviceError(err, "album not found", "ALBUM_FAILED")
	}

	return c.JSON(http.StatusOK, map[string]any{
		"id":         album.ID,
		"artist_id":  album.ArtistID,
		"title":      album.Title,
		"year":       album.Year,
		"cover_path": album.CoverPath,
		"mbid":       album.MBID,
		"created_at": album.CreatedAt,
		"artist":     album.Artist,
		"songs":      songs,
	})
}

// Song godoc
// @Summary Get song by id
// @Tags Library
// @Produce json
// @Param id path int true "Song ID"
// @Success 200 {object} models.Song
// @Failure 404 {object} map[string]string
// @Router /songs/{id} [get]
// @Security BearerAuth
func (h *Handler) Song(c echo.Context) error {
	song, err := h.library.Song(c.Request().Context(), pathID(c, "id"))
	if err != nil {
		return serviceError(err, "song not found", "SONG_FAILED")
	}
	return c.JSON(http.StatusOK, song)
}
