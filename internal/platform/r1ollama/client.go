// Package r1ollama performs one fixed local model invocation. Authority and durable
// dispatch claims belong to its caller; HTTP cancellation does not prove termination.
package r1ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

const Endpoint = "http://127.0.0.1:11434"
const Model = "qwen2.5-coder:1.5b"
const ManifestDigest = "d7372fd828518a4d38b1eb196c673c31a85f2ed302b3d1e406c4c2d1b64a0668"
const MaxOutputTokens = 256
const Timeout = 60 * time.Second
const maxResponseBytes = 65536

var ErrUnavailable = errors.New("local Ollama unavailable")
var ErrProtocol = errors.New("invalid Ollama response")
var ErrModelMismatch = errors.New("approved local model identity not found")
var ErrIncomplete = errors.New("model generation did not finish normally")

type Result struct {
	Text                      string
	InputTokens, OutputTokens *int64
	Effect                    string
	Model                     string
	Attempted                 bool
}
type Client struct{ http *http.Client }

// New accepts no URL, proxy or model configuration. Environment proxy settings
// and redirects cannot send prompts to another endpoint. No automatic retry.
func New() *Client {
	transport := &http.Transport{
		Proxy:                  nil,
		DialContext:            (&net.Dialer{Timeout: 2 * time.Second}).DialContext,
		DisableKeepAlives:      true,
		MaxResponseHeaderBytes: 16384,
	}
	return &Client{http: &http.Client{
		Transport: transport,
		Timeout:   Timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return ErrProtocol
		},
	}}
}

func (c *Client) Generate(ctx context.Context, prompt string) (out Result, err error) {
	out.Effect = "not_sent"
	if err := ctx.Err(); err != nil {
		return out, err
	}
	out.Effect = "not_sent"
	if strings.TrimSpace(prompt) == "" || len(prompt) > 4096 || !utf8.ValidString(prompt) {
		return out, ErrProtocol
	}
	if c == nil || c.http == nil {
		return out, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, Timeout)
	defer cancel()
	var tags struct {
		Models []struct{ Name, Digest string }
	}
	if err := c.request(ctx, http.MethodGet, "/api/tags", nil, &tags); err != nil {
		return out, err
	}
	matches := 0
	for _, entry := range tags.Models {
		if entry.Name == Model {
			if entry.Digest != ManifestDigest {
				return out, ErrModelMismatch
			}
			matches++
		}
	}
	if matches != 1 {
		return out, ErrModelMismatch
	}
	body, err := json.Marshal(struct {
		Model     string         `json:"model"`
		Prompt    string         `json:"prompt"`
		Stream    bool           `json:"stream"`
		KeepAlive int            `json:"keep_alive"`
		Options   map[string]int `json:"options"`
	}{Model, prompt, false, 0, map[string]int{"num_ctx": 2048, "num_predict": MaxOutputTokens, "temperature": 0, "seed": 42}})
	if err != nil {
		return out, fmt.Errorf("encode probe: %w", err)
	}
	var generated struct {
		Model           string `json:"model"`
		Response        string `json:"response"`
		Done            bool   `json:"done"`
		DoneReason      string `json:"done_reason"`
		PromptEvalCount *int64 `json:"prompt_eval_count"`
		EvalCount       *int64 `json:"eval_count"`
	}
	out.Attempted = true
	out.Effect = "may_have_run"
	if err := c.request(ctx, http.MethodPost, "/api/generate", body, &generated); err != nil {
		return out, err
	}
	out.Model = generated.Model
	out.InputTokens = generated.PromptEvalCount
	out.OutputTokens = generated.EvalCount
	out.Effect = "response_observed"
	if generated.Model != Model {
		return out, ErrModelMismatch
	}
	if !generated.Done || generated.DoneReason != "stop" {
		return out, ErrIncomplete
	}
	if generated.PromptEvalCount == nil || generated.EvalCount == nil || *generated.EvalCount > MaxOutputTokens {
		return out, ErrProtocol
	}
	if *generated.PromptEvalCount < 0 || *generated.EvalCount < 0 || len(generated.Response) == 0 || len(generated.Response) > 16384 || !utf8.ValidString(generated.Response) {
		return out, ErrProtocol
	}
	out.Text = generated.Response
	return out, nil
}

func (c *Client) request(ctx context.Context, method, path string, body []byte, target any) error {
	req, err := http.NewRequestWithContext(ctx, method, Endpoint+path, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create probe request: %w", err)
	}
	req.GetBody = nil // Disable transparent POST replay by net/http.
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	response, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if errors.Is(err, ErrProtocol) {
			return fmt.Errorf("%w: redirect rejected", ErrProtocol)
		}
		return fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		// Never echo server response bodies, which may contain user data.
		return fmt.Errorf("%w: HTTP status %d", ErrProtocol, response.StatusCode)
	}
	contentType, _, err := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if err != nil || contentType != "application/json" || response.ContentLength > maxResponseBytes {
		return ErrProtocol
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("%w: response read failed", ErrProtocol)
	}
	if len(data) > maxResponseBytes || !utf8.Valid(data) || validateJSON(data) != nil || json.Unmarshal(data, target) != nil {
		return ErrProtocol
	}
	return nil
}

// Reject duplicate keys rather than allowing a later key to silently replace a
// model identity, usage field, or completion flag.
func validateJSON(b []byte) error {
	d := json.NewDecoder(bytes.NewReader(b))
	var value func() error
	depth := 0
	value = func() error {
		depth++
		defer func() { depth-- }()
		if depth > 16 {
			return ErrProtocol
		}
		tok, e := d.Token()
		if e != nil {
			return e
		}
		switch tok {
		case json.Delim('{'):
			seen := map[string]bool{}
			for d.More() {
				k, e := d.Token()
				if e != nil {
					return e
				}
				s, ok := k.(string)
				if !ok || seen[s] {
					return ErrProtocol
				}
				seen[s] = true
				if e = value(); e != nil {
					return e
				}
			}
			_, e = d.Token()
			return e
		case json.Delim('['):
			for d.More() {
				if e = value(); e != nil {
					return e
				}
			}
			_, e = d.Token()
			return e
		}
		return nil
	}
	if e := value(); e != nil {
		return e
	}
	if _, e := d.Token(); e != io.EOF {
		return ErrProtocol
	}
	return nil
}
