package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	pkgHttp "github.com/crusttech/human/server/pkg/http"
)

// sseEvent is one server-sent event: its name (empty when the stream names
// none) and its data lines joined.
type sseEvent struct {
	Name string
	Data string
}

// readSSE calls fn for each event in r until the stream ends, fn returns an
// error, or the data is the "[DONE]" sentinel some APIs end with.
func readSSE(r io.Reader, fn func(sseEvent) error) error {
	sc := bufio.NewScanner(r)
	// A single event can carry a whole tool result or a long reasoning
	// signature; the default 64 KiB line cap is too small for either.
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)

	var (
		name string
		data []string
	)

	flush := func() error {
		if len(data) == 0 {
			name = ""
			return nil
		}
		ev := sseEvent{Name: name, Data: strings.Join(data, "\n")}
		name, data = "", nil
		if ev.Data == "[DONE]" {
			return io.EOF
		}
		return fn(ev)
	}

	for sc.Scan() {
		line := sc.Text()
		switch {
		case line == "":
			if err := flush(); err != nil {
				if err == io.EOF {
					return nil
				}
				return err
			}
		case strings.HasPrefix(line, ":"):
			// comment / keep-alive
		case strings.HasPrefix(line, "event:"):
			name = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		case strings.HasPrefix(line, "data:"):
			data = append(data, strings.TrimPrefix(strings.TrimPrefix(line, "data:"), " "))
		}
	}
	if err := sc.Err(); err != nil {
		return err
	}
	if err := flush(); err != nil && err != io.EOF {
		return err
	}
	return nil
}

// postStream sends body as JSON and returns the response for the caller to
// read as a stream. A non-2xx answer is turned into an error naming the
// provider's own message.
func postStream(ctx context.Context, url string, headers map[string]string, body any, timeout time.Duration) (*http.Response, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := pkgHttp.RestrictedClientWithTimeout(timeout).Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		defer resp.Body.Close()
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
		return nil, providerError(resp.StatusCode, b)
	}

	return resp, nil
}

// providerError extracts the message an API put in an error body; the shapes
// differ by provider, so each known place is tried.
func providerError(status int, body []byte) error {
	var e struct {
		Error   json.RawMessage `json:"error"`
		Message string          `json:"message"`
		Detail  any             `json:"detail"`
	}
	if json.Unmarshal(body, &e) == nil {
		var inner struct {
			Message string `json:"message"`
		}
		if len(e.Error) > 0 && json.Unmarshal(e.Error, &inner) == nil && inner.Message != "" {
			return fmt.Errorf("%s (HTTP %d)", inner.Message, status)
		}
		var asString string
		if len(e.Error) > 0 && json.Unmarshal(e.Error, &asString) == nil && asString != "" {
			return fmt.Errorf("%s (HTTP %d)", asString, status)
		}
		if e.Message != "" {
			return fmt.Errorf("%s (HTTP %d)", e.Message, status)
		}
		if e.Detail != nil {
			d, _ := json.Marshal(e.Detail)
			return fmt.Errorf("%s (HTTP %d)", string(d), status)
		}
	}
	return fmt.Errorf("HTTP %d: %s", status, string(body))
}
