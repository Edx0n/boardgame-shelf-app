package handlers

import (
	"net/http"
	"github.com/Edx0n/boardgame-shelf-app/internal/models"
	"github.com/Edx0n/boardgame-shelf-app/internal/store"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type GameHandler struct { s *store.Store }

func NewGameHandler() *GameHandler { return &GameHandler{s: store.New()} }

func (h *GameHandler) List(c echo.Context) error { return c.JSON(http.StatusOK, h.s.List()) }

func (h *GameHandler) Create(c echo.Context) error {
	g := new(models.Game)
	if err := c.Bind(g); err != nil || g.Title == "" { return echo.NewHTTPError(http.StatusBadRequest) }
	g.ID = uuid.New().String()
	h.s.Save(*g)
	return c.JSON(http.StatusCreated, g)
}

func (h *GameHandler) Get(c echo.Context) error {
	g, ok := h.s.Get(c.Param("id"))
	if !ok { return echo.NewHTTPError(http.StatusNotFound) }
	return c.JSON(http.StatusOK, g)
}

func (h *GameHandler) Update(c echo.Context) error {
	g, ok := h.s.Get(c.Param("id"))
	if !ok { return echo.NewHTTPError(http.StatusNotFound) }
	var req models.Game
	if err := c.Bind(&req); err != nil { return echo.NewHTTPError(http.StatusBadRequest) }
	req.ID = g.ID
	h.s.Save(req)
	return c.JSON(http.StatusOK, req)
}

func (h *GameHandler) Delete(c echo.Context) error {
	h.s.Delete(c.Param("id"))
	return c.NoContent(http.StatusNoContent)
}

func (h *GameHandler) Analytics(c echo.Context) error {
	games := h.s.List()
	var total float64
	for _, g := range games { total += g.TotalHours }
	return c.JSON(http.StatusOK, map[string]interface{}{"avgHours": total / float64(len(games)), "totalGames": len(games)})
}