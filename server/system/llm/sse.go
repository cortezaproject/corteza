package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	stdErrors "errors"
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
//
// silence is how long the provider may send nothing — before it answers, or
// between the pieces of a streamed answer — before the call is given up. A
// reply that keeps arriving is never cut: the whole call is bounded by the
// caller's deadline, or by defaultTimeout when the caller sets none.
func postStream(ctx context.Context, url string, headers map[string]string, body any, silence time.Duration) (*http.Response, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// A caller's earlier deadline wins over this one.
	ctx, cancelTotal := context.WithTimeout(ctx, defaultTimeout)
	ctx, cancel := context.WithCancelCause(ctx)
	quiet := errSilent{silence}
	watchdog := time.AfterFunc(silence, func() { cancel(quiet) })
	stop := func() {
		watchdog.Stop()
		cancel(context.Canceled)
		cancelTotal()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		stop()
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := pkgHttp.RestrictedClientWithTimeout(0).Do(req)
	if err != nil {
		stop()
		return nil, fmt.Errorf("HTTP request failed: %w", silentOr(ctx, err))
	}
	watchdog.Reset(silence)

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		defer resp.Body.Close()
		defer stop()
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
		return nil, providerError(resp.StatusCode, b)
	}

	resp.Body = &watchedBody{ReadCloser: resp.Body, ctx: ctx, watchdog: watchdog, silence: silence, stop: stop}
	return resp, nil
}

// errSilent is a call given up because the provider sent nothing for the
// provider's timeout.
type errSilent struct{ after time.Duration }

func (e errSilent) Error() string {
	return fmt.Sprintf("LLM provider sent nothing for %s (provider timeout)", e.after)
}

// silentOr is err, or the silence that caused it when the watchdog fired.
func silentOr(ctx context.Context, err error) error {
	var quiet errSilent
	if stdErrors.As(context.Cause(ctx), &quiet) {
		return quiet
	}
	return err
}

// watchedBody restarts the silence watchdog each time the provider sends
// something, and releases the call's context when closed.
type watchedBody struct {
	io.ReadCloser
	ctx      context.Context
	watchdog *time.Timer
	silence  time.Duration
	stop     func()
}

func (b *watchedBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	if n > 0 {
		b.watchdog.Reset(b.silence)
	}
	if err != nil && err != io.EOF {
		err = silentOr(b.ctx, err)
	}
	return n, err
}

func (b *watchedBody) Close() error {
	defer b.stop()
	return b.ReadCloser.Close()
}

// providerError extracts the message an API put in an error body; the shapes
// differ by provider, so each known place is tried.
// ProviderError is a provider's refusal of a request: its HTTP status and
// what it said.
type ProviderError struct {
	Status  int
	Message string
}

func (e *ProviderError) Error() string { return e.Message }

// HTTPStatus is the status the provider answered with.
func (e *ProviderError) HTTPStatus() int { return e.Status }

func providerError(status int, body []byte) error {
	return &ProviderError{Status: status, Message: providerMessage(status, body).Error()}
}

func providerMessage(status int, body []byte) error {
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
