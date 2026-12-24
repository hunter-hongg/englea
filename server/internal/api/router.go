package api

import (
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"

	"englea/internal/store"

	"github.com/gin-gonic/gin"
)

// NewRouter builds the HTTP API and optionally serves an embedded frontend.
func NewRouter(st *store.Store, static fs.FS) *gin.Engine {
	h := &handlers{store: st}
	r := gin.New()
	r.Use(gin.Recovery())

	api := r.Group("/api")
	{
		api.GET("/decks", h.listDecks)
		api.POST("/decks", h.createDeck)
		api.PATCH("/decks/:id", h.renameDeck)
		api.DELETE("/decks/:id", h.deleteDeck)
		api.GET("/decks/:deckId/export", h.exportDeck)
		api.POST("/decks/:deckId/import", h.importDeck)

		api.GET("/decks/:deckId/custom-fields", h.listFields)
		api.POST("/decks/:deckId/custom-fields", h.createField)
		api.PUT("/decks/:deckId/custom-fields/order", h.reorderFields)
		api.PATCH("/custom-fields/:id", h.updateField)
		api.DELETE("/custom-fields/:id", h.deleteField)

		api.GET("/decks/:deckId/words", h.listWords)
		api.GET("/decks/:deckId/words/exists", h.wordExists)
		api.POST("/decks/:deckId/words", h.createWord)
		api.GET("/words/:id", h.getWord)
		api.PATCH("/words/:id", h.updateWord)
		api.DELETE("/words/:id", h.deleteWord)
	}

	r.NoRoute(func(c *gin.Context) {
		serveStatic(c, static)
	})
	return r
}

func serveStatic(c *gin.Context, static fs.FS) {
	urlPath := c.Request.URL.Path
	if urlPath == "/api" || strings.HasPrefix(urlPath, "/api/") {
		c.JSON(http.StatusNotFound, gin.H{"error": "接口不存在"})
		return
	}
	if static == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "页面不存在"})
		return
	}
	if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
		c.JSON(http.StatusNotFound, gin.H{"error": "页面不存在"})
		return
	}
	name := strings.TrimPrefix(path.Clean("/"+urlPath), "/")
	if name != "" && fs.ValidPath(name) {
		if data, err := fs.ReadFile(static, name); err == nil {
			c.Data(http.StatusOK, contentType(name), data)
			return
		}
	}
	data, err := fs.ReadFile(static, "index.html")
	if err != nil {
		c.String(http.StatusServiceUnavailable, "前端尚未构建，请运行 make build")
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", data)
}

func contentType(name string) string {
	switch path.Ext(name) {
	case ".html":
		return "text/html; charset=utf-8"
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".ico":
		return "image/x-icon"
	case ".woff2":
		return "font/woff2"
	}
	if t := mime.TypeByExtension(path.Ext(name)); t != "" {
		return t
	}
	return "application/octet-stream"
}
