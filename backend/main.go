package main

import (
	"net/http"
	"os"

	"github.com/Edx0n/boardgame-shelf-app/internal/handlers"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	h := handlers.NewGameHandler()

	e.GET("/games", h.List)
	e.POST("/games", h.Create)
	e.GET("/games/:id", h.Get)
	e.PUT("/games/:id", h.Update)
	e.DELETE("/games/:id", h.Delete)
	e.GET("/analytics", h.Analytics)

	port := os.Getenv("PORT")
	if port == "" { port = "8080" }
	e.Logger.Fatal(e.Start(":" + port))
}