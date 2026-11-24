package rest

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/errors"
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
		return nil, errors.Unauthorized("this instance fetches from no host; name %s in the promotion.fetch-hosts setting first", u.Host)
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
		return nil, errors.Unauthorized("%s is not a host this instance fetches from over http; the promotion.fetch-hosts setting names it as http://%s to allow that", u.Host, u.Host)
	}
	return nil, errors.Unauthorized("%s is not a host this instance fetches from; the promotion.fetch-hosts setting names those", u.Host)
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
