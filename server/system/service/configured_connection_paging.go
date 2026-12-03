package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/system/types"
)

// maxStepPages is the most pages one paged operation step reads.
const maxStepPages = 50

type stepExecutor func(ctx context.Context, method, path string, headers map[string][]string, payload []byte) (int, map[string][]string, []byte, error)

// runPagedStep sends a paged http step page after page and returns one
// response: the first page with every page's items under the items path and
// no next-page token. It stops at the limit, trimming the items to it, or when
// no token comes back. Without a limit, a list still going after maxStepPages
// is an error, so a search never reports "not found" for an item it did not
// reach.
func runPagedStep(ctx context.Context, execute stepExecutor, method, path string, headers map[string][]string, payload []byte, pg *types.ConnectionStepPaging, vars map[string]any) (int, map[string][]string, []byte, error) {
	limit, err := pagingLimit(pg, vars)
	if err != nil {
		return 0, nil, nil, err
	}

	var (
		first       map[string]any
		firstStatus int
		firstHdr    map[string][]string
		items       []any
		token       string
	)
	for page := 0; ; page++ {
		if page == maxStepPages {
			if limit > 0 {
				break
			}
			return 0, nil, nil, fmt.Errorf("the list goes on past %d pages; narrow the search", maxStepPages)
		}

		set := map[string]string{}
		if token != "" {
			set[pg.Param] = token
		}
		if pg.Size != "" {
			if n := pageSize(pg.SizeMax, limit, len(items)); n > 0 {
				set[pg.Size] = strconv.Itoa(n)
			}
		}
		pagePath, err := withQuery(path, set)
		if err != nil {
			return 0, nil, nil, err
		}

		status, hdr, body, err := execute(ctx, method, pagePath, headers, payload)
		if err != nil {
			return status, hdr, body, err
		}
		if err = checkHTTPResponse(status, hdr, body); err != nil {
			return status, hdr, body, err
		}

		var parsed map[string]any
		if json.Unmarshal(body, &parsed) != nil {
			if page == 0 {
				return status, hdr, body, nil
			}
			return 0, nil, nil, fmt.Errorf("page %d is not a JSON object", page+1)
		}
		if page == 0 {
			first, firstStatus, firstHdr = parsed, status, hdr
		}
		if list, ok := extractByPath(parsed, pg.Items).([]any); ok {
			items = append(items, list...)
		}
		if limit > 0 && len(items) >= limit {
			items = items[:limit]
			break
		}
		if token = extractString(parsed, pg.Token); token == "" {
			break
		}
	}

	if items == nil {
		items = []any{}
	}
	setByPath(first, pg.Items, items)
	deleteByPath(first, pg.Token)

	body, err := json.Marshal(first)
	if err != nil {
		return 0, nil, nil, err
	}
	return firstStatus, firstHdr, body, nil
}

// pagingLimit resolves the step's limit: 0 when it is absent or blank.
func pagingLimit(pg *types.ConnectionStepPaging, vars map[string]any) (int, error) {
	if strings.TrimSpace(pg.Limit) == "" {
		return 0, nil
	}
	raw, err := resolveTemplate(types.ConnectionTemplate{Value: pg.Limit}, vars)
	if err != nil {
		return 0, err
	}
	if raw = strings.TrimSpace(raw); raw == "" {
		return 0, nil
	}
	f, err := strconv.ParseFloat(raw, 64)
	if err != nil || f < 1 || f != math.Trunc(f) {
		return 0, fmt.Errorf("the most results to return must be a whole number of at least 1, not %q", raw)
	}
	return int(f), nil
}

// pageSize is the page size to ask for: the provider's largest page, or what
// is left of the limit when that is less. 0 leaves the parameter as it is.
func pageSize(sizeMax, limit, have int) int {
	n := sizeMax
	if limit > 0 && (n == 0 || limit-have < n) {
		n = limit - have
	}
	return n
}

// withQuery sets query parameters on a request path, which may start with a
// Google custom verb (":batchUpdate") that url.Parse refuses.
func withQuery(path string, set map[string]string) (string, error) {
	if len(set) == 0 {
		return path, nil
	}
	base, raw, _ := strings.Cut(path, "?")
	q, err := url.ParseQuery(raw)
	if err != nil {
		return "", fmt.Errorf("invalid query in %q: %w", path, err)
	}
	for k, v := range set {
		q.Set(k, v)
	}
	return base + "?" + q.Encode(), nil
}

// setByPath sets value at path in a tree of JSON objects, making the objects
// on the way.
func setByPath(m map[string]any, path []string, value any) {
	if len(path) == 0 {
		return
	}
	for _, k := range path[:len(path)-1] {
		next, ok := m[k].(map[string]any)
		if !ok {
			next = map[string]any{}
			m[k] = next
		}
		m = next
	}
	m[path[len(path)-1]] = value
}

// deleteByPath removes the value at path from a tree of JSON objects.
func deleteByPath(m map[string]any, path []string) {
	if len(path) == 0 {
		return
	}
	for _, k := range path[:len(path)-1] {
		next, ok := m[k].(map[string]any)
		if !ok {
			return
		}
		m = next
	}
	delete(m, path[len(path)-1])
}
