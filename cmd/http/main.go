package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"

	handler "github.com/anggiedimasta/geo-auditor/internal/delivery/geo/http"
	repo "github.com/anggiedimasta/geo-auditor/internal/repository/geo"
	usecase "github.com/anggiedimasta/geo-auditor/internal/usecase/geo"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

//go:embed dist
var frontendFS embed.FS

func main() {
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Wire dependencies (pentools pattern)
	fetcher := repo.NewFetcherRepository()
	auditUsecase := usecase.NewAuditUsecase(fetcher)
	geoHandler := handler.NewGeoHandler(auditUsecase)
	geoHandler.RegisterRoutes(e)

	// Serve embedded frontend
	fsys, err := fs.Sub(frontendFS, "dist")
	if err != nil {
		log.Fatal(err)
	}
	e.GET("/*", echo.WrapHandler(http.FileServer(http.FS(fsys))))

	log.Println("GEO Auditor running on :8080")
	e.Start(":8080")
}
