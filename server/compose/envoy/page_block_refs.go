package envoy

import (
	"context"
	"fmt"
	"sort"
	"strconv"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/store"
	"github.com/spf13/cast"
)

// Agent chat and chatbot inbox blocks name agents and chatbots by ID. Neither
// travels in an export, and an ID only means something on the instance that
// minted it, so an export writes the handle in the ID's place and an import
// looks the handle up among the agents and chatbots of the project the page's
// namespace belongs to here (those of no project, for a namespace outside
// one).

type (
	// blockRefLookup finds the ID an agent or chatbot handle has in a project,
	// and the handle an ID has
	blockRefLookup struct {
		kind     string
		byID     func(ctx context.Context, s store.Storer, id uint64) (handle string, err error)
		byHandle func(ctx context.Context, s store.Storer, projectID uint64, handle string) (id uint64, err error)
	}
)

var (
	agentLookup = blockRefLookup{
		kind: "agent",
		byID: func(ctx context.Context, s store.Storer, id uint64) (string, error) {
			a, err := store.LookupAgentByID(ctx, s, id)
			if err != nil {
				return "", err
			}
			return a.Handle, nil
		},
		byHandle: func(ctx context.Context, s store.Storer, projectID uint64, handle string) (uint64, error) {
			a, err := store.LookupAgentByProjectIDHandle(ctx, s, projectID, handle)
			if err != nil {
				return 0, err
			}
			return a.ID, nil
		},
	}

	chatbotLookup = blockRefLookup{
		kind: "chatbot",
		byID: func(ctx context.Context, s store.Storer, id uint64) (string, error) {
			c, err := store.LookupChatbotByID(ctx, s, id)
			if err != nil {
				return "", err
			}
			return c.Handle, nil
		},
		byHandle: func(ctx context.Context, s store.Storer, projectID uint64, handle string) (uint64, error) {
			c, err := store.LookupChatbotByProjectIDHandle(ctx, s, projectID, handle)
			if err != nil {
				return 0, err
			}
			return c.ID, nil
		},
	}
)

// eachBlockRef calls fn with every agent and chatbot reference the page's
// blocks hold and stores what it returns in the reference's place
func eachBlockRef(pg *types.Page, fn func(block int, option string, l blockRefLookup, v string) (string, error)) (err error) {
	one := func(i int, opt map[string]interface{}, key string, l blockRefLookup) error {
		v := cast.ToString(opt[key])
		if v == "" || v == "0" {
			return nil
		}
		v, err := fn(i, key, l, v)
		if err != nil {
			return err
		}
		opt[key] = v
		return nil
	}

	many := func(i int, opt map[string]interface{}, key string, l blockRefLookup) error {
		if _, has := opt[key]; !has {
			return nil
		}
		vv := cast.ToStringSlice(opt[key])
		for j, v := range vv {
			if v == "" || v == "0" {
				continue
			}
			if vv[j], err = fn(i, key, l, v); err != nil {
				return err
			}
		}
		opt[key] = vv
		return nil
	}

	for i, b := range pg.Blocks {
		switch b.Kind {
		case "AgentChat":
			if err = one(i, b.Options, "defaultAgentID", agentLookup); err != nil {
				return
			}
			if err = many(i, b.Options, "allowedAgentIDs", agentLookup); err != nil {
				return
			}
		case "ChatbotInbox":
			if err = many(i, b.Options, "chatbotIDs", chatbotLookup); err != nil {
				return
			}
		}
	}
	return
}

func pageOf(n *envoyx.Node) *types.Page {
	if n.Placeholder || n.ResourceType != types.PageResourceType || n.Resource == nil {
		return nil
	}
	pg, _ := n.Resource.(*types.Page)
	return pg
}

// PortablePageBlockRefs writes the agents and chatbots the pages' blocks name
// by handle, for an export that leaves this instance. One without a handle,
// or that is no longer here, keeps its ID.
func PortablePageBlockRefs(ctx context.Context, s store.Storer, nodes envoyx.NodeSet) (err error) {
	for _, n := range nodes {
		pg := pageOf(n)
		if pg == nil {
			continue
		}

		err = eachBlockRef(pg, func(_ int, _ string, l blockRefLookup, v string) (string, error) {
			id, err := strconv.ParseUint(v, 10, 64)
			if err != nil {
				return v, nil
			}
			handle, err := l.byID(ctx, s, id)
			if err == store.ErrNotFound || (err == nil && handle == "") {
				return v, nil
			}
			if err != nil {
				return "", err
			}
			return handle, nil
		})
		if err != nil {
			return
		}
	}
	return
}

// ResolvePageBlockRefs gives the agents and chatbots the pages' blocks name
// the IDs they have here. It returns the ones this instance does not hold:
// handles are left as they are, and so are IDs.
func ResolvePageBlockRefs(ctx context.Context, s store.Storer, nodes envoyx.NodeSet) (unresolved []string, err error) {
	projects := make(map[string]uint64)
	projectOf := func(n *envoyx.Node) (uint64, error) {
		for _, ident := range n.References["NamespaceID"].Identifiers.Slice {
			if _, err := strconv.ParseUint(ident, 10, 64); err == nil {
				continue
			}
			if id, ok := projects[ident]; ok {
				return id, nil
			}
			ns, err := store.LookupComposeNamespaceBySlug(ctx, s, ident)
			if err == store.ErrNotFound {
				continue
			} else if err != nil {
				return 0, err
			}
			projects[ident] = ns.ProjectID
			return ns.ProjectID, nil
		}
		return 0, nil
	}

	for _, n := range nodes {
		pg := pageOf(n)
		if pg == nil {
			continue
		}

		projectID, err := projectOf(n)
		if err != nil {
			return nil, err
		}

		err = eachBlockRef(pg, func(i int, option string, l blockRefLookup, v string) (string, error) {
			missing := func() (string, error) {
				unresolved = append(unresolved, fmt.Sprintf("%s %v Blocks.%d.Options.%s: %s %q", n.ResourceType, n.Identifiers.Slice, i, option, l.kind, v))
				return v, nil
			}

			if id, err := strconv.ParseUint(v, 10, 64); err == nil {
				if _, err = l.byID(ctx, s, id); err == store.ErrNotFound {
					return missing()
				} else if err != nil {
					return "", err
				}
				return v, nil
			}

			id, err := l.byHandle(ctx, s, projectID, v)
			if err == store.ErrNotFound {
				return missing()
			} else if err != nil {
				return "", err
			}
			return strconv.FormatUint(id, 10), nil
		})
		if err != nil {
			return nil, err
		}
	}

	sort.Strings(unresolved)
	return
}
