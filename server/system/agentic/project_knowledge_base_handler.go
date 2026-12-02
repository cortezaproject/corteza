package agentic

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/crusttech/human/server/system/agentic/labelargs"
	"strings"
	"time"

	cmpService "github.com/crusttech/human/server/compose/service"
	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/pkg/weburl"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations for these handlers are in project_knowledge_base_tools.go, in
// the same order.

// projectKnowledgeBases are the calls the knowledge base tools make; a
// variable so tests can stand in for the services.
var projectKnowledgeBases = struct {
	find      func(ctx context.Context, id uint64) (*sysTypes.KnowledgeBase, error)
	search    func(ctx context.Context, f sysTypes.KnowledgeBaseFilter) (sysTypes.KnowledgeBaseSet, sysTypes.KnowledgeBaseFilter, error)
	create    func(ctx context.Context, kb *sysTypes.KnowledgeBase) (*sysTypes.KnowledgeBase, error)
	update    func(ctx context.Context, kb *sysTypes.KnowledgeBase) (*sysTypes.KnowledgeBase, error)
	delete    func(ctx context.Context, id uint64) error
	undelete  func(ctx context.Context, id uint64) error
	resolve   func(ctx context.Context, projectID uint64, ref string, deleted filter.State) (uint64, error)
	module    func(ctx context.Context, namespaceID uint64, ref string) (*cmpTypes.Module, error)
	moduleIDs func(ctx context.Context, namespaceID uint64, ids []uint64) (cmpTypes.ModuleSet, error)
}{
	find: func(ctx context.Context, id uint64) (*sysTypes.KnowledgeBase, error) {
		return sysService.DefaultKnowledgeBase.FindByID(ctx, id)
	},
	search: func(ctx context.Context, f sysTypes.KnowledgeBaseFilter) (sysTypes.KnowledgeBaseSet, sysTypes.KnowledgeBaseFilter, error) {
		return sysService.DefaultKnowledgeBase.Search(ctx, f)
	},
	create: func(ctx context.Context, kb *sysTypes.KnowledgeBase) (*sysTypes.KnowledgeBase, error) {
		return sysService.DefaultKnowledgeBase.Create(ctx, kb)
	},
	update: func(ctx context.Context, kb *sysTypes.KnowledgeBase) (*sysTypes.KnowledgeBase, error) {
		return sysService.DefaultKnowledgeBase.Update(ctx, kb)
	},
	delete: func(ctx context.Context, id uint64) error { return sysService.DefaultKnowledgeBase.DeleteByID(ctx, id) },
	undelete: func(ctx context.Context, id uint64) error {
		return sysService.DefaultKnowledgeBase.UndeleteByID(ctx, id)
	},
	resolve: knowledgeBaseInProject,
	module: func(ctx context.Context, namespaceID uint64, ref string) (*cmpTypes.Module, error) {
		return cmpService.DefaultModule.FindByAny(ctx, namespaceID, ref)
	},
	moduleIDs: func(ctx context.Context, namespaceID uint64, ids []uint64) (cmpTypes.ModuleSet, error) {
		strs := make([]string, 0, len(ids))
		for _, id := range ids {
			strs = append(strs, idStr(id))
		}
		set, _, err := cmpService.DefaultModule.Find(ctx, cmpTypes.ModuleFilter{NamespaceID: namespaceID, ModuleID: strs})
		return set, err
	},
}

type (
	kbModuleItem struct {
		ModuleID string   `json:"moduleID"`
		Handle   string   `json:"handle,omitempty"`
		Name     string   `json:"name,omitempty"`
		Fields   []string `json:"fields"`
	}

	kbDetail struct {
		src             toolkit.Resource
		KnowledgeBaseID string         `json:"knowledgeBaseID"`
		ProjectID       string         `json:"projectID"`
		Handle          string         `json:"handle,omitempty"`
		Title           string         `json:"title"`
		Description     string         `json:"description,omitempty"`
		AutoRetrieve    bool           `json:"autoRetrieve"`
		Modules         []kbModuleItem `json:"modules"`
		Labels          []string       `json:"labels,omitempty"`
		CreatedAt       time.Time      `json:"createdAt"`
		UpdatedAt       *time.Time     `json:"updatedAt,omitempty"`
		DeletedAt       *time.Time     `json:"deletedAt,omitempty"`
	}

	kbItem struct {
		src             toolkit.Resource
		KnowledgeBaseID string     `json:"knowledgeBaseID"`
		Handle          string     `json:"handle,omitempty"`
		Title           string     `json:"title"`
		Modules         int        `json:"modules"`
		Labels          []string   `json:"labels,omitempty"`
		DeletedAt       *time.Time `json:"deletedAt,omitempty"`
	}
)

func (h *projectHandler) knowledgeBaseLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	p, err := findProject(ctx, projectID)
	if err != nil {
		return nil, toolkit.Errf("project lookup", err)
	}

	deleted := filter.StateExcluded
	if toolkit.Bool(args, "includeDeleted") {
		deleted = filter.StateInclusive
	}

	ref, err := toolkit.Ref(args, "knowledgeBase")
	if err != nil {
		return nil, err
	}
	if ref = strings.TrimSpace(ref); ref != "" {
		kb, err := knowledgeBaseOf(ctx, p, ref, filter.StateInclusive)
		if err != nil {
			return nil, err
		}
		return kbResult(ctx, p, kb)
	}

	f := sysTypes.KnowledgeBaseFilter{
		ProjectID: p.ID,
		Query:     strings.TrimSpace(toolkit.Str(args, "query")),
		Deleted:   deleted,
	}
	if f.Labels, err = labelargs.Filter(args); err != nil {
		return nil, err
	}
	if f.Paging, err = paging(args); err != nil {
		return nil, err
	}

	set, out, err := projectKnowledgeBases.search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("knowledge base list", err)
	}

	items := make([]kbItem, 0, len(set))
	for _, kb := range set {
		items = append(items, kbItem{
			src:             kb,
			KnowledgeBaseID: idStr(kb.ID),
			Handle:          kb.Handle,
			Title:           kb.Title,
			Modules:         len(kbModuleIDs(kb, p.Config.NamespaceID)),
			Labels:          labelargs.Keys(kb.Labels),
			DeletedAt:       kb.DeletedAt,
		})
	}

	return toolkit.JSONResultWith(map[string]any{
		"projectID":      idStr(p.ID),
		"knowledgeBases": items,
		"nextPageCursor": out.NextPage,
	}, kbLinks(p))
}

func (h *projectHandler) knowledgeBaseCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	p, err := requireDraftProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if p.Config.NamespaceID == 0 {
		return nil, fmt.Errorf("project %s has no namespace for a knowledge base to describe", projectName(p))
	}

	title, err := toolkit.ReqStr(args, "title")
	if err != nil {
		return nil, err
	}

	kb := &sysTypes.KnowledgeBase{
		ProjectID:   p.ID,
		Handle:      strings.TrimSpace(toolkit.Str(args, "handle")),
		Title:       strings.TrimSpace(title),
		Description: strings.TrimSpace(toolkit.Str(args, "description")),
		Context:     kbContext(p.Config.NamespaceID, nil, nil),
	}
	kb.AutoRetrieve, _ = toolkit.OptBool(args, "autoRetrieve")
	if err = kbModulesArg(ctx, args, p, kb); err != nil {
		return nil, err
	}
	if kb.Labels, err = labelargs.Apply(ctx, args, p.ID, kb); err != nil {
		return nil, err
	}

	if kb, err = projectKnowledgeBases.create(ctx, kb); err != nil {
		return nil, toolkit.Errf("knowledge base create", err)
	}
	return kbResult(ctx, p, kb)
}

func (h *projectHandler) knowledgeBaseUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	p, err := requireDraftProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	ref, err := toolkit.ReqRef(args, "knowledgeBase")
	if err != nil {
		return nil, err
	}
	kb, err := knowledgeBaseOf(ctx, p, ref, filter.StateExcluded)
	if err != nil {
		return nil, err
	}

	if err = setName(args, "title", &kb.Title); err != nil {
		return nil, err
	}
	setText(args, "handle", &kb.Handle)
	setText(args, "description", &kb.Description)
	if v, ok := toolkit.OptBool(args, "autoRetrieve"); ok {
		kb.AutoRetrieve = v
	}
	if err = kbModulesArg(ctx, args, p, kb); err != nil {
		return nil, err
	}
	if kb.Labels, err = labelargs.Apply(ctx, args, p.ID, kb); err != nil {
		return nil, err
	}

	if kb.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	if kb, err = projectKnowledgeBases.update(ctx, kb); err != nil {
		return nil, toolkit.Errf("knowledge base update", err)
	}
	return kbResult(ctx, p, kb)
}

func (h *projectHandler) knowledgeBaseDelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	p, err := requireDraftProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	ref, err := toolkit.ReqRef(args, "knowledgeBase")
	if err != nil {
		return nil, err
	}
	id, err := projectKnowledgeBases.resolve(ctx, p.ID, strings.TrimSpace(ref), filter.StateExcluded)
	if err != nil {
		return nil, err
	}

	if err = projectKnowledgeBases.delete(ctx, id); err != nil {
		return nil, toolkit.Errf("knowledge base delete", err)
	}
	return toolkit.Done("knowledge base %d deleted; system_project_knowledge_base_undelete restores it", id), nil
}

func (h *projectHandler) knowledgeBaseUndelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	p, err := requireDraftProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	ref, err := toolkit.ReqRef(args, "knowledgeBase")
	if err != nil {
		return nil, err
	}
	id, err := projectKnowledgeBases.resolve(ctx, p.ID, strings.TrimSpace(ref), filter.StateInclusive)
	if err != nil {
		return nil, err
	}

	if err = projectKnowledgeBases.undelete(ctx, id); err != nil {
		return nil, toolkit.Errf("knowledge base undelete", err)
	}
	kb, err := projectKnowledgeBases.find(ctx, id)
	if err != nil {
		return nil, toolkit.Errf("knowledge base lookup", err)
	}
	return kbResult(ctx, p, kb)
}

// knowledgeBaseOf loads a knowledge base the project owns.
func knowledgeBaseOf(ctx context.Context, p *sysTypes.Project, ref string, deleted filter.State) (*sysTypes.KnowledgeBase, error) {
	id, err := projectKnowledgeBases.resolve(ctx, p.ID, strings.TrimSpace(ref), deleted)
	if err != nil {
		return nil, err
	}
	kb, err := projectKnowledgeBases.find(ctx, id)
	if err != nil {
		return nil, toolkit.Errf("knowledge base lookup", err)
	}
	if err = sameProject("knowledge base", kb.ID, kb.ProjectID, p.ID); err != nil {
		return nil, err
	}
	return kb, nil
}

// kbModuleArg is one entry of 'modules': a module ref alone, or the module
// with the fields its records are searched by.
type kbModuleArg struct {
	Module string   `json:"module"`
	Fields []string `json:"fields"`
}

func (m *kbModuleArg) UnmarshalJSON(b []byte) error {
	var ref string
	if err := json.Unmarshal(b, &ref); err == nil {
		m.Module = ref
		return nil
	}
	type plain kbModuleArg
	return json.Unmarshal(b, (*plain)(m))
}

// kbModulesArg resolves 'modules' inside the project's namespace onto the
// knowledge base's context, which then names that namespace only. A field
// named for a module must be one of its text fields.
func kbModulesArg(ctx context.Context, args map[string]any, p *sysTypes.Project, kb *sysTypes.KnowledgeBase) error {
	var refs []kbModuleArg
	present, err := decodeJSONArg(args, "modules", `a JSON array of module IDs or handles, or of {"module": ..., "fields": [...]}`, &refs)
	if err != nil || !present {
		return err
	}

	var (
		ns     = p.Config.NamespaceID
		ids    = make([]uint64, 0, len(refs))
		fields []sysTypes.KnowledgeBaseModuleFields
	)
	for _, arg := range refs {
		ref := strings.TrimSpace(arg.Module)
		if ref == "" {
			continue
		}
		m, err := projectKnowledgeBases.module(ctx, ns, ref)
		if err != nil {
			return fmt.Errorf("modules: no module %q in project %s's namespace; system_project_module_lookup lists them: %w", ref, projectName(p), err)
		}
		if m.NamespaceID != ns {
			return fmt.Errorf("modules: module %q is not in project %s's namespace", ref, projectName(p))
		}
		ids = append(ids, m.ID)

		var names []string
		for _, name := range arg.Fields {
			if name = strings.TrimSpace(name); name == "" {
				continue
			}
			f := m.Fields.FindByName(name)
			if f == nil {
				return fmt.Errorf("modules: module %q has no field %q", ref, name)
			}
			if !f.IsKnowledgeText() {
				return fmt.Errorf("modules: field %q of module %q is a %s field; only String, Email, Url and Select fields are searched", name, ref, f.Kind)
			}
			names = append(names, f.Name)
		}
		if len(names) > 0 {
			fields = append(fields, sysTypes.KnowledgeBaseModuleFields{ModuleID: m.ID, Fields: names})
		}
	}

	kb.Context = kbContext(ns, ids, fields)
	return nil
}

func kbContext(namespaceID uint64, moduleIDs []uint64, fields []sysTypes.KnowledgeBaseModuleFields) *sysTypes.KnowledgeBaseContext {
	return &sysTypes.KnowledgeBaseContext{Namespaces: []sysTypes.KnowledgeBaseNamespaceContext{
		{NamespaceID: namespaceID, ModuleIDs: nonNil(moduleIDs), Fields: fields},
	}}
}

// kbFieldsOf are the fields chosen for a module of the namespace a knowledge
// base names.
func kbFieldsOf(kb *sysTypes.KnowledgeBase, namespaceID, moduleID uint64) []string {
	if kb.Context != nil {
		for _, n := range kb.Context.Namespaces {
			if n.NamespaceID == namespaceID {
				if ff := n.FieldsOf(moduleID); ff != nil {
					return ff
				}
			}
		}
	}
	return []string{}
}

// kbModuleIDs are the modules of the namespace a knowledge base names.
func kbModuleIDs(kb *sysTypes.KnowledgeBase, namespaceID uint64) []uint64 {
	if kb.Context == nil {
		return nil
	}
	var out []uint64
	for _, n := range kb.Context.Namespaces {
		if n.NamespaceID == namespaceID {
			out = append(out, n.ModuleIDs...)
		}
	}
	return out
}

func kbResult(ctx context.Context, p *sysTypes.Project, kb *sysTypes.KnowledgeBase) (*mcp.CallToolResult, error) {
	d := kbDetail{
		src:             kb,
		KnowledgeBaseID: idStr(kb.ID),
		ProjectID:       idStr(kb.ProjectID),
		Handle:          kb.Handle,
		Title:           kb.Title,
		Description:     kb.Description,
		AutoRetrieve:    kb.AutoRetrieve,
		Modules:         []kbModuleItem{},
		Labels:          labelargs.Keys(kb.Labels),
		CreatedAt:       kb.CreatedAt,
		UpdatedAt:       kb.UpdatedAt,
		DeletedAt:       kb.DeletedAt,
	}

	ids := kbModuleIDs(kb, p.Config.NamespaceID)
	named := map[uint64]*cmpTypes.Module{}
	if len(ids) > 0 {
		if set, err := projectKnowledgeBases.moduleIDs(ctx, p.Config.NamespaceID, ids); err == nil {
			for _, m := range set {
				named[m.ID] = m
			}
		}
	}
	for _, id := range ids {
		item := kbModuleItem{ModuleID: idStr(id), Fields: kbFieldsOf(kb, p.Config.NamespaceID, id)}
		if m := named[id]; m != nil {
			item.Handle, item.Name = m.Handle, m.Name
		}
		d.Modules = append(d.Modules, item)
	}

	return toolkit.JSONResultWith(d, kbLinks(p))
}

// kbLinks points at Build › Agents, where the console edits an agent's
// knowledge.
func kbLinks(p *sysTypes.Project) map[string]string {
	return map[string]string{"url": projectSectionURL(p.ID, "build", "agents")}
}

// projectSectionURL is one section of a stage of the project's console.
func projectSectionURL(projectID uint64, stage, section string) string {
	return weburl.ProjectStage(projectID, stage) + "/" + section
}

func (i kbDetail) ItemSource() toolkit.Resource { return i.src }

func (i kbItem) ItemSource() toolkit.Resource { return i.src }
