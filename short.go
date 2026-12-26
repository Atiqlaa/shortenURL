package main

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
)

var mu sync.Mutex
var urlStore = make(map[string]string)

func generateShortURL() string {
	b := make([]byte, 6)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)[:6]
}

func shortenURL(c *gin.Context) {
	var req struct {
		OriginalURL string `json:"original_url"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return

	}

	for {
		shortCode := generateShortURL()
		mu.Lock()
		if _, exists := urlStore[shortCode]; exists {
			mu.Unlock()
			continue
		}

		urlStore[shortCode] = req.OriginalURL
		mu.Unlock()
		c.JSON(http.StatusOK, gin.H{
			"short_url": "http://localhost:8080/" + shortCode,
		})
		break
	}

}

func redirectURL(c *gin.Context) {
	shortCode := c.Param("short")

	mu.Lock()
	originalURL, exists := urlStore[shortCode]
	mu.Unlock()
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "URL not found"})
		return
	}

	c.Redirect(http.StatusFound, originalURL)
}

func main() {
	r := gin.Default()
	r.POST("/shorten", shortenURL)
	r.GET("/:short", redirectURL)
	r.Run(":8080")
}
