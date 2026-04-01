package models

type GroqResponse struct {
	Model   string       `json:"model"`
	Choices []GroqChoice `json:"choices"`
}

type GroqChoice struct {
	Message Message `json:"message"`
}
type ChatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
}
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
type OllamaRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
}

type OllamaResponse struct {
	Model     string  `json:"model"`
	CreatedAt string  `json:"created_at"`
	Message   Message `json:"message"`
	Done      bool    `json:"done"`
}
type ChatResponse struct {
	Model   string  `json:"model"`
	Message Message `json:"message"`
}
