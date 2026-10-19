package automation

import (
	"context"
	"errors"
	"io"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestHttpRequestMaker(t *testing.T) {
	validateBody := func(r *require.Assertions, req *http.Request, expected string) {
		reader, err := req.GetBody()
		r.NoError(err)
		body, err := ioutil.ReadAll(reader)
		r.NoError(err)

		r.Equal(expected, string(body))

	}

	t.Run("basic get", func(t *testing.T) {
		var (
			r = require.New(t)

			req, err = httpRequestHandler{}.makeRequest(context.Background(), &httpRequestSendArgs{
				Url:    "http://localhost/test",
				Method: "GET",
			})
		)

		r.NoError(err)
		r.Equal("GET", req.Method)
		r.Equal("http://localhost/test", req.URL.String())
	})

	t.Run("basic timeout", func(t *testing.T) {
		var (
			r   = require.New(t)
			ctx = context.Background()

			_, err = httpRequestHandler{}.send(ctx, &httpRequestSendArgs{
				Timeout:          time.Nanosecond,
				HeaderAuthBearer: "foo",
				Url:              "http://localhost/test",
				Method:           "GET",
			})
		)

		r.True(errors.Is(err, context.DeadlineExceeded))
	})

	t.Run("body readable after send with timeout", func(t *testing.T) {
		var (
			r       = require.New(t)
			payload = strings.Repeat("x", 64*1024)

			// the rest of the body is sent only to a client still connected after send returned
			srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				_, _ = w.Write([]byte(payload[:1024]))
				w.(http.Flusher).Flush()

				select {
				case <-req.Context().Done():
				case <-time.After(200 * time.Millisecond):
					_, _ = w.Write([]byte(payload[1024:]))
				}
			}))
		)

		defer srv.Close()

		rsp, err := httpRequestHandler{}.send(context.Background(), &httpRequestSendArgs{
			Timeout: 10 * time.Second,
			Url:     srv.URL,
			Method:  "GET",
		})
		r.NoError(err)

		body, err := io.ReadAll(rsp.Body)
		r.NoError(err)
		r.Equal(payload, string(body))
	})

	t.Run("post form", func(t *testing.T) {
		var (
			r  = require.New(t)
			in = &httpRequestSendArgs{
				Form: url.Values(map[string][]string{
					"a": {"a"},
					"b": {"b", "b"},
					"i": {"42"},
				}),
			}
			req, err = httpRequestHandler{}.makeRequest(context.Background(), in)
		)

		r.NoError(err)
		r.Equal("POST", req.Method)
		validateBody(r, req, "a=a&b=b&b=b&i=42")
	})

	t.Run("basic auth", func(t *testing.T) {
		var (
			r  = require.New(t)
			in = &httpRequestSendArgs{
				HeaderAuthUsername: "foo",
				HeaderAuthPassword: "bar",
			}
			req, err = httpRequestHandler{}.makeRequest(context.Background(), in)
		)

		r.NoError(err)
		r.Len(req.Header["Authorization"], 1)
		r.Equal(req.Header["Authorization"][0], "Basic Zm9vOmJhcg==")
	})
}
