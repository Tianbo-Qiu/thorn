// Package llm provides a client for OpenAI-compatible chat completion APIs.
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
)

const (
	maxErrorBodyBytes    = 64 << 10
	maxResponseBodyBytes = 16 << 20
)

// Role identifies the author of a [Message] in a conversation.
type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

// Message represents a single turn in a conversation.
type Message struct {
	Role    Role
	Content string
}

// Request defines the inputs for a completion call.
// If Model is empty, [Client] falls back to its configured default model.
type Request struct {
	Model    string
	Messages []Message
}

// Response holds the assistant reply from a completion call.
type Response struct {
	Message Message
}

// APIError represents a non-2xx HTTP response from the model provider.
type APIError struct {
	StatusCode int
	Message    string
}

// Error formats the HTTP status and provider error message.
func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("llm api error (%d): %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("llm api error (%d)", e.StatusCode)
}

// Config configures an OpenAI-compatible [Client].
// APIKey may be empty for local servers that do not require authentication.
type Config struct {
	BaseURL    string
	APIKey     string
	Model      string
	HTTPClient *http.Client
}

// Client calls an OpenAI-compatible chat completions endpoint.
// A Client is safe for concurrent use by multiple goroutines.
type Client struct {
	endpoint   string
	apiKey     string
	model      string
	httpClient *http.Client
}

// NewClient validates cfg and returns a ready [Client].
// BaseURL should point to the API root (for example http://localhost:8000/v1).
func NewClient(cfg Config) (*Client, error) {
	rawURL := strings.TrimSpace(cfg.BaseURL)
	if rawURL == "" {
		return nil, errors.New("llm: base URL is required")
	}

	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("llm: invalid base URL: %w", err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("llm: base URL must include http or https scheme and host: %q", rawURL)
	}
	host := strings.ToLower(u.Hostname())
	if u.Scheme == "http" && !isLoopbackHost(host) {
		return nil, fmt.Errorf("llm: non-loopback base URL must use https: %q", rawURL)
	}

	// Canonicalize hostname casing so Go's proxy bypass recognizes localhost.
	if port := u.Port(); port != "" {
		u.Host = net.JoinHostPort(host, port)
	} else if strings.Contains(host, ":") {
		u.Host = "[" + host + "]"
	} else {
		u.Host = host
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/chat/completions"

	// Shallow-copy caller-provided clients so we enforce redirect blocking
	// without mutating the caller's http.Client.
	var httpClient http.Client
	if cfg.HTTPClient != nil {
		httpClient = *cfg.HTTPClient
	}
	httpClient.CheckRedirect = rejectRedirects

	return &Client{
		endpoint:   u.String(),
		apiKey:     strings.TrimSpace(cfg.APIKey),
		model:      strings.TrimSpace(cfg.Model),
		httpClient: &httpClient,
	}, nil
}

// Complete sends a non-streaming chat completion request and returns the reply.
func (c *Client) Complete(ctx context.Context, req Request) (Response, error) {
	model := strings.TrimSpace(req.Model)
	if model == "" {
		model = c.model
	}
	if model == "" {
		return Response{}, errors.New("llm: model is required")
	}
	if len(req.Messages) == 0 {
		return Response{}, errors.New("llm: at least one message is required")
	}

	wireMessages := make([]chatMessage, len(req.Messages))
	for i, m := range req.Messages {
		wireMessages[i] = chatMessage{
			Role:    string(m.Role),
			Content: m.Content,
		}
	}

	payload, err := json.Marshal(chatRequest{
		Model:    model,
		Messages: wireMessages,
	})
	if err != nil {
		return Response{}, fmt.Errorf("llm: encode request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(payload))
	if err != nil {
		return Response{}, fmt.Errorf("llm: build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	if c.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return Response{}, fmt.Errorf("llm: send request: %w", err)
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode < http.StatusOK || httpResp.StatusCode >= http.StatusMultipleChoices {
		return Response{}, parseAPIError(httpResp.StatusCode, httpResp.Body)
	}

	rawResp, err := io.ReadAll(io.LimitReader(httpResp.Body, maxResponseBodyBytes+1))
	if err != nil {
		return Response{}, fmt.Errorf("llm: read response: %w", err)
	}
	if int64(len(rawResp)) > maxResponseBodyBytes {
		return Response{}, fmt.Errorf("llm: response body exceeds %d bytes", maxResponseBodyBytes)
	}

	var wireResp chatResponse
	if err := json.Unmarshal(rawResp, &wireResp); err != nil {
		return Response{}, fmt.Errorf("llm: decode response: %w", err)
	}
	if len(wireResp.Choices) == 0 {
		return Response{}, errors.New("llm: provider returned no choices")
	}

	msg := wireResp.Choices[0].Message
	role := Role(msg.Role)
	if role == "" {
		role = RoleAssistant
	}

	return Response{
		Message: Message{
			Role:    role,
			Content: msg.Content,
		},
	}, nil
}

func rejectRedirects(*http.Request, []*http.Request) error {
	return errors.New("llm: redirects are not allowed")
}

func isLoopbackHost(host string) bool {
	if host == "localhost" {
		return true
	}
	addr, err := netip.ParseAddr(host)
	return err == nil && addr.IsLoopback()
}

func parseAPIError(statusCode int, body io.Reader) error {
	raw, _ := io.ReadAll(io.LimitReader(body, maxErrorBodyBytes))
	msg := strings.TrimSpace(string(raw))

	var envelope struct {
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if len(raw) > 0 && json.Unmarshal(raw, &envelope) == nil && envelope.Error != nil && envelope.Error.Message != "" {
		msg = envelope.Error.Message
	}

	return &APIError{
		StatusCode: statusCode,
		Message:    msg,
	}
}

type chatRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
}
