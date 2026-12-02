package mcpkit

import (
	"bytes"
	"context"
	"encoding/json"
	"sort"
	"strings"

	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// ItemAccess returns, for one lookup call, what answers each item of its
// result: the operations the caller may perform on it, and the status of its
// project version when that version is not a draft and so refuses changes to
// what it holds. ok is false for an item no component knows; it is left as it
// is. The answering function lives for the one call, so it may cache.
type ItemAccess func(ctx context.Context) func(item toolkit.Resource) (can []string, locked string, ok bool)

// itemAccessNote is what a client reads at initialize about the fields every
// lookup item carries.
const itemAccessNote = "Every item a *_lookup tool returns lists in \"can\" the operations you may " +
	"perform on it (read, update, delete, run, members.manage…); an operation not in it fails, " +
	"so check it before a write rather than trying. An item of a project version that is not a " +
	"draft also carries \"locked\", the version's status: its build is read-only there and " +
	"\"can\" keeps only what that version still takes (reading, running, records, role " +
	"members); a change to the build is made on the project's draft."

// SetItemAccess installs the domain's answer to what a lookup asks of every
// item it returns, and tells clients about it at initialize.
func (r *Registry) SetItemAccess(fn ItemAccess) {
	if fn == nil {
		r.itemAccess.Store(nil)
		return
	}
	if r.itemAccess.Load() == nil {
		r.AddInstructions(itemAccessNote)
	}
	r.itemAccess.Store(&fn)
}

// IsLookup reports whether a tool's results list what the caller may do with
// each item they hold.
func IsLookup(name string) bool {
	return strings.HasSuffix(name, "_lookup")
}

// withItemAccess gives every item a lookup returns its "can" list and, in a
// locked project version, "locked"; any other tool's result only loses the
// item record JSONResult left on it.
func (r *Registry) withItemAccess(name string, next server.ToolHandlerFunc) server.ToolHandlerFunc {
	lookup := IsLookup(name)
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		res, err := next(ctx, req)
		items := toolkit.ItemsOf(res)
		toolkit.DropItems(res)

		if err != nil || res == nil || res.IsError || !lookup || len(items) == 0 {
			return res, err
		}
		fn := r.itemAccess.Load()
		if fn == nil {
			return res, nil
		}

		for i, c := range res.Content {
			tc, ok := c.(mcp.TextContent)
			if !ok {
				continue
			}
			tc.Text = string(annotateItems([]byte(tc.Text), items, (*fn)(ctx)))
			res.Content[i] = tc
			break
		}
		return res, nil
	}
}

// accessFields is what an item gains: "can" always, "locked" when set.
type accessFields struct {
	Can    []string `json:"can"`
	Locked string   `json:"locked,omitempty"`
}

// annotateItems writes each item's access into its JSON object, before the
// closing brace, leaving every other byte where it was. An item whose path
// does not lead to an object (omitted, or marshalled as something else) is
// skipped.
func annotateItems(text []byte, items []toolkit.Item, fn func(toolkit.Resource) ([]string, string, bool)) []byte {
	root := &pathNode{}
	for i, it := range items {
		n := root
		for _, p := range it.Path {
			n = n.child(p)
		}
		n.items = append(n.items, i)
	}

	type insert struct {
		at  int
		add []byte
	}
	var ins []insert

	var visit func(raw []byte, base int, n *pathNode)
	visit = func(raw []byte, base int, n *pathNode) {
		if len(n.items) > 0 && len(raw) > 1 && raw[0] == '{' {
			can, locked, ok := fn(items[n.items[0]].Value)
			if ok {
				if can == nil {
					can = []string{}
				}
				sort.Strings(can)
				enc, err := json.Marshal(accessFields{Can: can, Locked: locked})
				if err == nil {
					enc = enc[1 : len(enc)-1]
					if len(bytes.TrimSpace(raw[1:len(raw)-1])) > 0 {
						enc = append([]byte{','}, enc...)
					}
					ins = append(ins, insert{at: base + len(raw) - 1, add: enc})
				}
			}
		}
		if len(n.kids) == 0 {
			return
		}
		eachChild(raw, func(key any, start, end int) {
			if k := n.kids[key]; k != nil {
				visit(raw[start:end], base+start, k)
			}
		})
	}
	visit(bytes.TrimSpace(text), len(text)-len(bytes.TrimLeft(text, " \t\r\n")), root)

	if len(ins) == 0 {
		return text
	}
	sort.Slice(ins, func(i, j int) bool { return ins[i].at > ins[j].at })
	out := append([]byte(nil), text...)
	for _, in := range ins {
		out = append(out[:in.at], append(append([]byte(nil), in.add...), out[in.at:]...)...)
	}
	return out
}

// pathNode is a trie of item paths: object keys as strings, array indexes as
// ints.
type pathNode struct {
	kids  map[any]*pathNode
	items []int
}

func (n *pathNode) child(k any) *pathNode {
	if n.kids == nil {
		n.kids = map[any]*pathNode{}
	}
	if c := n.kids[k]; c != nil {
		return c
	}
	c := &pathNode{}
	n.kids[k] = c
	return c
}

// eachChild calls fn with the key (object) or index (array) of every member
// of a JSON container and the span of its value within raw.
func eachChild(raw []byte, fn func(key any, start, end int)) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	tok, err := dec.Token()
	if err != nil {
		return
	}
	delim, ok := tok.(json.Delim)
	if !ok {
		return
	}

	for i := 0; dec.More(); i++ {
		var key any = i
		if delim == '{' {
			kt, err := dec.Token()
			if err != nil {
				return
			}
			s, ok := kt.(string)
			if !ok {
				return
			}
			key = s
		}
		var v json.RawMessage
		if err = dec.Decode(&v); err != nil {
			return
		}
		end := int(dec.InputOffset())
		fn(key, end-len(v), end)
	}
}
