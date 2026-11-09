package automation

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	pkgHttp "github.com/crusttech/human/server/pkg/http"
	"github.com/crusttech/human/server/pkg/version"
)

type (
	httpRequestHandler struct {
		reg httpRequestHandlerRegistry
	}

	// cancelOnCloseBody releases the request's timeout context when the body is closed,
	// so the timeout covers reading the body that results hand to later steps
	cancelOnCloseBody struct {
		io.ReadCloser
		cancel context.CancelFunc
	}
)

func (b *cancelOnCloseBody) Close() error {
	defer b.cancel()
	return b.ReadCloser.Close()
}

func HttpRequestHandler(reg httpRequestHandlerRegistry) *httpRequestHandler {
	h := &httpRequestHandler{
		reg: reg,
	}

	h.register()
	return h
}

func (h httpRequestHandler) send(ctx context.Context, args *httpRequestSendArgs) (r *httpRequestSendResults, err error) {
	var (
		req *http.Request
		rsp *http.Response
	)

	r = &httpRequestSendResults{}

	req, err = h.makeRequest(ctx, args)
	if err != nil {
		return nil, err
	}

	var tfn context.CancelFunc
	if args.Timeout > 0 {
		ctx, tfn = context.WithTimeout(ctx, args.Timeout)
		req = req.WithContext(ctx)
	}

	// destination is controlled by the workflow, use client with network restrictions
	rsp, err = pkgHttp.RestrictedClient().Do(req)
	if err != nil {
		if tfn != nil {
			tfn()
		}
		return
	}

	if tfn != nil {
		rsp.Body = &cancelOnCloseBody{ReadCloser: rsp.Body, cancel: tfn}
	}

	r.StatusCode = int64(rsp.StatusCode)
	r.Status = rsp.Status
	r.Headers = rsp.Header
	r.ContentLength = rsp.ContentLength
	r.ContentType = rsp.Header.Get("Content-Type")
	r.Body = rsp.Body

	return
}

func (h httpRequestHandler) makeRequest(ctx context.Context, args *httpRequestSendArgs) (req *http.Request, err error) {
	args.Method = strings.ToUpper(args.Method)

	if args.Method == "" && (len(args.Form) > 0 || args.Body != nil) {
		// when no method is set and form or body are passed
		args.Method = http.MethodPost
	}

	err = func() error {
		switch args.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch:
		default:
			return nil
		}

		// @todo handle (multiple) file upload as well

		if len(args.Form) > 0 {
			if args.Body != nil {
				return fmt.Errorf("cannot not use form and body parameters at the same time")
			}

			if !args.hasHeaderContentType {
				args.HeaderContentType = "application/x-www-form-urlencoded"
			}

			args.bodyStream = &bytes.Buffer{}
			if _, err = args.bodyStream.(*bytes.Buffer).WriteString(args.Form.Encode()); err != nil {
				return err
			}
			return nil
		}

		if args.hasBody && args.bodyStream == nil {
			if args.bodyString != "" {
				args.bodyStream = strings.NewReader(args.bodyString)
			} else {
				switch raw := args.bodyRaw.(type) {
				case string:
					args.bodyStream = strings.NewReader(raw)
				case []byte:
					args.bodyStream = bytes.NewReader(raw)
				case io.Reader:
					args.bodyStream = raw
				default:
					args.bodyStream = &bytes.Buffer{}
					return json.NewEncoder(args.bodyStream.(*bytes.Buffer)).Encode(args.bodyRaw)
				}
			}
		}

		return nil
	}()
	if err != nil {
		return nil, err
	}

	if args.hasParams {
		purl, err := url.Parse(args.Url)
		if err != nil {
			return nil, err
		}

		purl.RawQuery = args.Params.Encode()
		args.Url = purl.String()
	}

	req, err = http.NewRequestWithContext(ctx, args.Method, args.Url, args.bodyStream)
	if err != nil {
		return nil, err
	}

	if args.Headers == nil {
		args.Headers = make(http.Header)
	}

	if args.HeaderUserAgent == "" {
		args.HeaderUserAgent = "@Human-Automation-Client/" + version.Version
	}

	args.Headers.Set("User-Agent", args.HeaderUserAgent)

	if len(args.HeaderContentType) > 0 {
		args.Headers.Add("Content-Type", args.HeaderContentType)
	}

	req.Header = args.Headers

	switch {
	case len(args.HeaderAuthBearer) > 0:
		req.Header.Add("Authorization", "Bearer "+args.HeaderAuthBearer)
	case len(args.HeaderAuthUsername+args.HeaderAuthPassword) > 0:
		req.SetBasicAuth(args.HeaderAuthUsername, args.HeaderAuthPassword)
	}

	return
}
