package main

import (
	"embed"
	"io/fs"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/introl/openlist-ext-web/internal/config"
	"github.com/introl/openlist-ext-web/internal/db"
	"github.com/introl/openlist-ext-web/internal/handler"
	"github.com/introl/openlist-ext-web/internal/middleware"
	"github.com/introl/openlist-ext-web/internal/openlist"
	"github.com/introl/openlist-ext-web/internal/session"
)

//go:embed web/dist
var spaFS embed.FS

func main() {
	cfg := config.Load()

	if err := db.Init(cfg.DBPath); err != nil {
		panic("failed to initialize database: " + err.Error())
	}

	olClient := openlist.NewClient(cfg.OpenListURL)
	sessionMgr := session.NewManager(cfg.SessionMaxAge)
	tempTokenMgr := handler.NewTempTokenManager()

	h := &handler.Handler{
		DB:           db.DB,
		OLClient:     olClient,
		SessionMgr:   sessionMgr,
		TempTokenMgr: tempTokenMgr,
		Cfg:          cfg,
	}

	if !cfg.DevMode {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.Default()
	if err := r.SetTrustedProxies(nil); err != nil {
		panic("failed to configure trusted proxies: " + err.Error())
	}

	// API routes
	api := r.Group("/api")
	{
		// Admin login (rate limited, no session needed)
		api.POST("/admin/login", middleware.LoginRateLimit(), h.Login)

		// Session-protected admin routes
		adminGuard := middleware.NewSessionAuth(func(token string) (interface{}, bool) {
			return sessionMgr.Get(token)
		})
		admin := api.Group("/admin")
		admin.Use(adminGuard)
		{
			admin.POST("/logout", h.Logout)
			admin.GET("/me", h.Me)
			admin.GET("/shares", h.ListShares)
			admin.POST("/shares", h.CreateShare)
			admin.PUT("/shares/:id", h.UpdateShare)
			admin.DELETE("/shares/:id", h.DeleteShare)
			admin.POST("/shares/:id/toggle", h.ToggleShare)
			admin.GET("/stats/shares/:id", h.ShareStats)

			admin.GET("/collections", h.ListCollections)
			admin.POST("/collections", h.CreateCollection)
			admin.PUT("/collections/:id", h.UpdateCollection)
			admin.DELETE("/collections/:id", h.DeleteCollection)
			admin.POST("/collections/:id/toggle", h.ToggleCollection)
			admin.GET("/collections/:id/submissions", h.CollectionSubmissions)

			admin.GET("/dirs", h.ListDirs)
			admin.GET("/files", h.ListFiles)
		}

		// Public share & collect routes
		api.GET("/share/:code", h.GetShare)
		api.POST("/share/:code/verify", h.VerifyShare)
		api.GET("/share/:code/files", h.ListShareFiles)
		api.GET("/share/:code/file", h.GetShareFile)

		api.GET("/collect/:code", h.GetCollection)
		api.POST("/collect/:code/submit", h.SubmitToCollection)

		api.GET("/proxy/download", h.ProxyDownload)
		api.GET("/proxy/download/batch", h.BatchDownload)
	}

	// SPA serving
	if cfg.DevMode {
		proxyURL, _ := url.Parse("http://localhost:5173")
		proxy := httputil.NewSingleHostReverseProxy(proxyURL)
		r.NoRoute(func(c *gin.Context) {
			if strings.HasPrefix(c.Request.URL.Path, "/api/") {
				c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "not found"})
				return
			}
			proxy.ServeHTTP(c.Writer, c.Request)
		})
	} else {
		spaHandler := createSPAHandler()
		r.NoRoute(func(c *gin.Context) {
			if strings.HasPrefix(c.Request.URL.Path, "/api/") {
				c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "not found"})
				return
			}
			spaHandler(c)
		})
	}

	r.Run(":" + cfg.Port)
}

func createSPAHandler() gin.HandlerFunc {
	subFS, err := fs.Sub(spaFS, "web/dist")
	if err != nil {
		panic("failed to create embedded filesystem: " + err.Error())
	}

	indexData, err := fs.ReadFile(subFS, "index.html")
	if err != nil {
		panic("index.html not found in embedded FS: " + err.Error())
	}

	return func(c *gin.Context) {
		name := strings.TrimPrefix(c.Request.URL.Path, "/")
		if name == "" {
			name = "index.html"
		}

		data, err := fs.ReadFile(subFS, name)
		if err != nil {
			c.Data(http.StatusOK, "text/html; charset=utf-8", indexData)
			return
		}
		c.Data(http.StatusOK, detectContentType(name), data)
	}
}

func detectContentType(name string) string {
	switch {
	case strings.HasSuffix(name, ".html"):
		return "text/html; charset=utf-8"
	case strings.HasSuffix(name, ".css"):
		return "text/css; charset=utf-8"
	case strings.HasSuffix(name, ".js"):
		return "application/javascript; charset=utf-8"
	case strings.HasSuffix(name, ".json"):
		return "application/json"
	case strings.HasSuffix(name, ".svg"):
		return "image/svg+xml"
	case strings.HasSuffix(name, ".png"):
		return "image/png"
	case strings.HasSuffix(name, ".ico"):
		return "image/x-icon"
	case strings.HasSuffix(name, ".woff2"):
		return "font/woff2"
	case strings.HasSuffix(name, ".woff"):
		return "font/woff"
	default:
		return "text/plain; charset=utf-8"
	}
}
