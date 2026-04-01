package main

import (
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"conductor/internal/middleware"
	"conductor/internal/proxy"
)

func main() {
	if err := godotenv.Load(); err != nil {
		slog.Error("Error loading .env file")
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	apiKey := os.Getenv("CONDUCTOR_API_KEY")
	if apiKey == "" {
		slog.Error("CONDUCTOR_API_KEY not set")
		os.Exit(1)
	}

	ollamaURL := os.Getenv("OLLAMA_URL")
	if ollamaURL == "" {
		ollamaURL = "http://localhost:11434"
	}

	handler := proxy.NewHandler(ollamaURL)

	r := gin.Default()

	r.POST("/v1/chat/completions", middleware.Auth(), handler.Chat)

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	slog.Info("conductor starting", "port", "8080")

	if err := r.Run(":8080"); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}
