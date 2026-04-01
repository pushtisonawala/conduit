package proxy

import (
	"bytes"
	"conductor/internal/models"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	ollamaURL  string
	httpClient *http.Client
}

func NewHandler(ollamaURL string) *Handler {
	return &Handler{
		ollamaURL:  ollamaURL,
		httpClient: &http.Client{},
	}
}

func (h *Handler) Chat(c *gin.Context) {
	var chatReq models.ChatRequest
	if err := c.ShouldBindJSON(&chatReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	slog.Info("incoming request", "model", chatReq.Model, "messages", len(chatReq.Messages))

	// If no model is provided, use a supported Groq model
	if chatReq.Model == "" {
		chatReq.Model = "llama-3.3-70b-versatile"
	}

	body, err := json.Marshal(chatReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to build request"})
		return
	}

	httpReq, err := http.NewRequest("POST", h.ollamaURL+"/v1/chat/completions", bytes.NewBuffer(body))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create request"})
		return
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+os.Getenv("LLM_API_KEY"))

	resp, err := h.httpClient.Do(httpReq)
	if err != nil {
		slog.Error("upstream unreachable", "error", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "upstream provider unavailable"})
		return
	}
	defer resp.Body.Close()

	// Read and log raw response for debugging
	rawBody, _ := io.ReadAll(resp.Body)
	slog.Info("groq raw response", "body", string(rawBody))
	resp.Body = io.NopCloser(bytes.NewBuffer(rawBody)) // put it back for decoding

	// Check for error field in Groq response
	var errResp struct {
		Error interface{} `json:"error"`
	}
	_ = json.Unmarshal(rawBody, &errResp)
	if errResp.Error != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": errResp.Error})
		return
	}

	var groqResp models.GroqResponse
	if err := json.NewDecoder(resp.Body).Decode(&groqResp); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to parse upstream response"})
		return
	}

	if len(groqResp.Choices) == 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "no response from upstream"})
		return
	}

	chatResp := models.ChatResponse{
		Model:   groqResp.Model,
		Message: groqResp.Choices[0].Message,
	}
	c.JSON(http.StatusOK, chatResp)
}
