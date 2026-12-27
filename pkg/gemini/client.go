package gemini

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/genai"
)

const (
	// DefaultModel answers chat messages unless GEMINI_MODEL says otherwise.
	DefaultModel = "gemini-3.5-flash-lite"
	// embeddingModel returns 3072 numbers, the size of the vector column. Changing it needs a full re-index.
	embeddingModel = "gemini-embedding-2"
	// maxAnswerTokens keeps the cost of one public chat request bounded.
	maxAnswerTokens = 1024
)

// ErrNoKey is returned by every call when the client was created without an API key.
var ErrNoKey = errors.New("GEMINI_API_KEY is not set")

type Client struct {
	client *genai.Client
	model  string
}

// NewClient builds a client. Without an API key it still works, but every call returns ErrNoKey,
// so the rest of the API can run while the chatbot is off.
func NewClient(ctx context.Context, apiKey, model string) (*Client, error) {
	if model == "" {
		model = DefaultModel
	}
	if apiKey == "" {
		return &Client{model: model}, nil
	}
	c, err := genai.NewClient(ctx, &genai.ClientConfig{APIKey: apiKey, Backend: genai.BackendGeminiAPI})
	if err != nil {
		return nil, fmt.Errorf("failed to create gemini client: %w", err)
	}
	return &Client{client: c, model: model}, nil
}

// EmbedDocument turns a knowledge chunk into a vector. The text format is the one
// the embedding model expects for documents in a search task.
func (c *Client) EmbedDocument(ctx context.Context, title, text string) ([]float32, error) {
	return c.embed(ctx, fmt.Sprintf("title: %s | text: %s", title, text))
}

// EmbedQuery turns a user question into a vector that matches EmbedDocument vectors.
func (c *Client) EmbedQuery(ctx context.Context, question string) ([]float32, error) {
	return c.embed(ctx, "task: search result | query: "+question)
}

func (c *Client) embed(ctx context.Context, text string) ([]float32, error) {
	if c.client == nil {
		return nil, ErrNoKey
	}
	res, err := c.client.Models.EmbedContent(ctx, embeddingModel, []*genai.Content{genai.NewContentFromText(text, genai.RoleUser)}, nil)
	if err != nil {
		return nil, fmt.Errorf("embedding failed: %w", err)
	}
	if len(res.Embeddings) == 0 {
		return nil, errors.New("embedding failed: empty response")
	}
	return res.Embeddings[0].Values, nil
}

// ChatMessage represents a single turn in a conversation.
type ChatMessage struct {
	Role    string // "user" or "model"
	Content string
}

// Generate produces a response given a system prompt, conversation history, and a new user message.
func (c *Client) Generate(ctx context.Context, systemPrompt string, history []ChatMessage, userMessage string) (string, error) {
	if c.client == nil {
		return "", ErrNoKey
	}
	var contents []*genai.Content
	for _, h := range history {
		contents = append(contents, genai.NewContentFromText(h.Content, genai.Role(h.Role)))
	}
	contents = append(contents, genai.NewContentFromText(userMessage, genai.RoleUser))

	resp, err := c.client.Models.GenerateContent(ctx, c.model, contents, &genai.GenerateContentConfig{
		SystemInstruction: genai.NewContentFromText(systemPrompt, genai.RoleUser),
		MaxOutputTokens:   maxAnswerTokens,
		// One question is one billed request; a cut-off answer is not continued.
		AutomaticContinuation: genai.Ptr(false),
	})
	if err != nil {
		return "", fmt.Errorf("generation failed: %w", err)
	}
	if text := resp.Text(); text != "" {
		return text, nil
	}
	return "", errors.New("generation failed: empty answer")
}
