package main

import (
	"flag"
	"io/fs"
	"log"
	"net/http"
	"strings"

	"keys_keeper/internal/auth"
	"keys_keeper/internal/config"
	"keys_keeper/internal/db"
	"keys_keeper/internal/handlers"
	"keys_keeper/web"

	"github.com/gin-gonic/gin"
)

func main() {
	cfgPath := flag.String("config", "config.json", "path to config.json")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	database, err := db.Open(cfg.DBPath())
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer database.Close()

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	a := auth.New(database, cfg.Password, cfg.SessionTTL())
	api := handlers.New(database, a, cfg)
	api.Register(r)
	r.NoRoute(spaFallback())

	log.Printf("keys_keeper listening on http://%s", cfg.Listen)
	if err := r.Run(cfg.Listen); err != nil {
		log.Fatal(err)
	}
}

func spaFallback() gin.HandlerFunc {
	sub, err := fs.Sub(web.Dist, "dist")
	if err != nil {
		return func(c *gin.Context) {
			if strings.HasPrefix(c.Request.URL.Path, "/api/") {
				c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
				return
			}
			c.String(http.StatusServiceUnavailable, "frontend not built; run: cd web && npm run build")
		}
	}
	fileServer := http.FileServer(http.FS(sub))
	return func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		path := strings.TrimPrefix(c.Request.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}
		if f, err := sub.Open(path); err == nil {
			_ = f.Close()
			fileServer.ServeHTTP(c.Writer, c.Request)
			return
		}
		b, err := fs.ReadFile(sub, "index.html")
		if err != nil {
			c.String(http.StatusServiceUnavailable, "frontend not built; run: cd web && npm run build")
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", b)
	}
}
