package promotion

import (
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/system/service"
)

// exportLinkMaxSize is the largest export an import fetches
const exportLinkMaxSize = 1 << 30

// exportLinkClient fetches export links; it follows no redirect, so a link
// reaches only the host it names
var exportLinkClient = &http.Client{
	Timeout: 5 * time.Minute,
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

// fetchableExportLink is the link when its host is one the instance may fetch
// from: a host named bare is fetched over https only, one named with http://
// over http as well
func fetchableExportLink(raw string, hosts []string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil {
		return nil, errors.InvalidData("%q is not an export link", raw)
	}
	if len(hosts) == 0 {
		return nil, errors.Unauthorized("this instance fetches from no host; add %s in Admin › Projects › Import from other instances (the promotion.fetch-hosts setting) first", u.Host)
	}

	host := strings.ToLower(u.Host)
	for _, h := range hosts {
		h = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(h), "/"))
		plain := strings.HasPrefix(h, "http://")
		h = strings.TrimPrefix(strings.TrimPrefix(h, "http://"), "https://")
		if h == host && (u.Scheme == "https" || plain) {
			return u, nil
		}
	}
	if u.Scheme == "http" {
		return nil, errors.Unauthorized("%s is not a host this instance fetches from over http; tick Plain HTTP for it in Admin › Projects › Import from other instances (the promotion.fetch-hosts setting names it as http://%s) to allow that", u.Host, u.Host)
	}
	return nil, errors.Unauthorized("%s is not a host this instance fetches from; add it in Admin › Projects › Import from other instances (the promotion.fetch-hosts setting)", u.Host)
}

// limitedBody refuses an export larger than exportLinkMaxSize
type limitedBody struct {
	r io.Reader
	n int64
}

func (b *limitedBody) Read(p []byte) (int, error) {
	n, err := b.r.Read(p)
	b.n += int64(n)
	if b.n > exportLinkMaxSize {
		return n, fmt.Errorf("the export is larger than %d MiB", exportLinkMaxSize>>20)
	}
	return n, err
}

// Fetch downloads an export by the link another instance gave and opens a
// session on it; only from a host the promotion.fetch-hosts setting names
func Fetch(ctx context.Context, link string) (*Session, error) {
	if err := mayImport(ctx); err != nil {
		return nil, err
	}
	u, err := fetchableExportLink(link, service.CurrentSettings.Promotion.FetchHosts)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	rsp, err := exportLinkClient.Do(req)
	if err != nil {
		return nil, errors.InvalidData("could not fetch the export from %s: %s", u.Host, err.Error())
	}
	defer rsp.Body.Close()
	if rsp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(rsp.Body, 512))
		return nil, errors.InvalidData("%s answered %d: %s", u.Host, rsp.StatusCode, strings.TrimSpace(string(msg)))
	}

	name := "export.zip"
	if _, params, err := mime.ParseMediaType(rsp.Header.Get("Content-Disposition")); err == nil && params["filename"] != "" {
		name = filepath.Base(params["filename"])
	}
	if !Importable(name) {
		return nil, errors.InvalidData("%s gave %s, which is not an export", u.Host, name)
	}
	return Open(ctx, name, &limitedBody{r: io.LimitReader(rsp.Body, exportLinkMaxSize+1)})
}
