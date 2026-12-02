package agentic

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/crusttech/human/server/system/agentic/iconargs"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/pkg/weburl"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

var aiSystemService = func() sysService.ProjectAiSystemService {
	return sysService.DefaultProjectAiSystem
}

// aiSystemAnswerKeys are the arguments that answer a classification question.
var aiSystemAnswerKeys = []string{"ai", "excl", "prohib", "annex1", "annex3", "profiling", "derog", "transp", "role"}

var aiSystemRiskClasses = []string{
	sysTypes.AiSystemOutOfScope, sysTypes.AiSystemProhibited, sysTypes.AiSystemHigh,
	sysTypes.AiSystemNotHigh, sysTypes.AiSystemLimited, sysTypes.AiSystemMinimal,
}

type aiSystemDetail struct {
	src              toolkit.Resource
	AiSystemID       string                                  `json:"aiSystemID"`
	ProjectID        string                                  `json:"projectID"`
	Name             string                                  `json:"name"`
	Handle           string                                  `json:"handle,omitempty"`
	RiskClass        string                                  `json:"riskClass"`
	Description      string                                  `json:"description,omitempty"`
	IntendedPurpose  string                                  `json:"intendedPurpose,omitempty"`
	ExpectedEndUsers string                                  `json:"expectedEndUsers,omitempty"`
	Entries          []string                                `json:"entries"`
	Classification   *sysTypes.ProjectAiSystemClassification `json:"classification"`
	Unanswered       []string                                `json:"unanswered"`
	Oversight        *sysTypes.ProjectAiSystemOversight      `json:"oversight,omitempty"`
	Transparency     *sysTypes.ProjectAiSystemTransparency   `json:"transparency,omitempty"`
	CreatedAt        time.Time                               `json:"createdAt"`
	UpdatedAt        *time.Time                              `json:"updatedAt,omitempty"`
}

func newAiSystemDetail(a *sysTypes.ProjectAiSystem, entries sysTypes.ProjectAiSystemEntrySet) aiSystemDetail {
	c := a.Meta.Classification
	if c == nil {
		c = &sysTypes.ProjectAiSystemClassification{}
	}
	refs := make([]string, 0, len(entries))
	for _, e := range entries {
		refs = append(refs, e.ResourceRef)
	}
	return aiSystemDetail{
		src:              a,
		AiSystemID:       idStr(a.ID),
		ProjectID:        idStr(a.ProjectID),
		Name:             a.Meta.Short,
		Handle:           a.Handle,
		RiskClass:        a.RiskClass,
		Description:      a.Meta.Description,
		IntendedPurpose:  a.Meta.IntendedPurpose,
		ExpectedEndUsers: a.Meta.ExpectedEndUsers,
		Entries:          refs,
		Classification:   c,
		Unanswered:       c.Unanswered(),
		Oversight:        a.Meta.Oversight,
		Transparency:     a.Meta.Transparency,
		CreatedAt:        a.CreatedAt,
		UpdatedAt:        a.UpdatedAt,
	}
}

type aiSystemItem struct {
	src        toolkit.Resource
	AiSystemID string `json:"aiSystemID"`
	Name       string `json:"name"`
	Handle     string `json:"handle,omitempty"`
	RiskClass  string `json:"riskClass"`
}

// aiSystemOut is a system's detail with its entries read back.
func aiSystemOut(ctx context.Context, a *sysTypes.ProjectAiSystem) (*mcp.CallToolResult, error) {
	entries, err := aiSystemService().MemberList(ctx, a.ID)
	if err != nil {
		return nil, toolkit.Errf("AI system entry list", err)
	}
	return toolkit.JSONResultWith(newAiSystemDetail(a, entries), aiSystemLinks(a.ProjectID))
}

func (h *projectHandler) aiSystemLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	id, err := toolkit.ID(args, "aiSystemID")
	if err != nil {
		return nil, err
	}
	if id > 0 {
		a, err := aiSystemInProject(ctx, projectID, id)
		if err != nil {
			return nil, err
		}
		return aiSystemOut(ctx, a)
	}

	f := sysTypes.ProjectAiSystemFilter{ProjectID: projectID, Query: toolkit.Str(args, "query")}
	if err = setEnum(args, "riskClass", aiSystemRiskClasses, true, &f.RiskClass); err != nil {
		return nil, err
	}
	if f.Paging, err = paging(args); err != nil {
		return nil, err
	}

	set, out, err := aiSystemService().Search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("AI system list", err)
	}

	items := make([]aiSystemItem, 0, len(set))
	for _, a := range set {
		items = append(items, aiSystemItem{
			src:        a,
			AiSystemID: idStr(a.ID),
			Name:       a.Meta.Short,
			Handle:     a.Handle,
			RiskClass:  a.RiskClass,
		})
	}

	return toolkit.JSONResultWith(map[string]any{
		"aiSystems":      items,
		"nextPageCursor": out.NextPage,
	}, aiSystemLinks(projectID))
}

func (h *projectHandler) aiSystemCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	if _, err = toolkit.ReqStr(args, "name"); err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	a := &sysTypes.ProjectAiSystem{ProjectID: projectID}
	if err = applyAiSystemArgs(a, args); err != nil {
		return nil, err
	}
	var entries []string
	if err = setList(args, "entries", &entries); err != nil {
		return nil, err
	}

	if a, err = aiSystemService().Create(ctx, a); err != nil {
		return nil, toolkit.Errf("AI system creation", err)
	}
	if err = syncAiSystemEntries(ctx, a.ID, entries); err != nil {
		return nil, fmt.Errorf("AI system %d was recorded, but %w; correct its entries with system_project_ai_system_update", a.ID, err)
	}
	return aiSystemOut(ctx, a)
}

func (h *projectHandler) aiSystemUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "aiSystemID")
	if err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	a, err := aiSystemInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	a = a.Clone()
	if err = applyAiSystemArgs(a, args); err != nil {
		return nil, err
	}
	var entries []string
	if err = setList(args, "entries", &entries); err != nil {
		return nil, err
	}

	if a.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	if a, err = aiSystemService().Update(ctx, a); err != nil {
		return nil, toolkit.Errf("AI system update", err)
	}
	if entries != nil {
		if err = syncAiSystemEntries(ctx, a.ID, entries); err != nil {
			return nil, fmt.Errorf("AI system %d was updated, but %w", a.ID, err)
		}
	}
	return aiSystemOut(ctx, a)
}

func (h *projectHandler) aiSystemDelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "aiSystemID")
	if err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	a, err := aiSystemInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	if err = aiSystemService().DeleteByID(ctx, a.ID); err != nil {
		return nil, toolkit.Errf("AI system delete", err)
	}
	return toolkit.Done("AI system %d (%q) deleted from project %d", a.ID, a.Meta.Short, projectID), nil
}

func aiSystemInProject(ctx context.Context, projectID, id uint64) (*sysTypes.ProjectAiSystem, error) {
	a, err := aiSystemService().FindByID(ctx, id)
	if err != nil {
		return nil, lookupErr("AI system", id, projectID, "AI system lookup", err)
	}
	return a, liveInProject("AI system", id, a.ProjectID, projectID, a.DeletedAt)
}

// applyAiSystemArgs overlays the arguments sent; the classification answers
// and the oversight and transparency texts are laid over copies of the stored
// ones, so what is not sent keeps its value.
func applyAiSystemArgs(a *sysTypes.ProjectAiSystem, args map[string]any) (err error) {
	if err = iconargs.Apply(args, &a.Meta.Icon, &a.Meta.Color); err != nil {
		return err
	}
	if err = setName(args, "name", &a.Meta.Short); err != nil {
		return
	}
	setText(args, "handle", &a.Handle)
	setText(args, "description", &a.Meta.Description)
	setText(args, "intendedPurpose", &a.Meta.IntendedPurpose)
	setText(args, "expectedEndUsers", &a.Meta.ExpectedEndUsers)

	c := sysTypes.ProjectAiSystemClassification{}
	if a.Meta.Classification != nil {
		c = *a.Meta.Classification
	}
	for _, s := range []struct {
		key     string
		allowed []string
		dst     *string
	}{
		{"ai", sysTypes.AiSystemYesNoOptions, &c.AI},
		{"excl", sysTypes.AiSystemYesNoOptions, &c.Excl},
		{"annex1", sysTypes.AiSystemYesNoOptions, &c.Annex1},
		{"annex3", sysTypes.AiSystemAnnex3Options, &c.Annex3},
		{"profiling", sysTypes.AiSystemYesNoOptions, &c.Profiling},
		{"derog", sysTypes.AiSystemDerogOptions, &c.Derog},
		{"role", sysTypes.AiSystemRoleOptions, &c.Role},
	} {
		if err = setEnum(args, s.key, s.allowed, true, s.dst); err != nil {
			return
		}
	}
	if err = setOptionList(args, "prohib", sysTypes.AiSystemProhibOptions, &c.Prohib); err != nil {
		return
	}
	if err = setOptionList(args, "transp", sysTypes.AiSystemTranspOptions, &c.Transp); err != nil {
		return
	}
	if a.Meta.Classification != nil || slices.ContainsFunc(aiSystemAnswerKeys, func(k string) bool { _, ok := args[k]; return ok }) {
		a.Meta.Classification = &c
	}

	if a.Meta.Oversight, err = overlayTexts(args, "oversight", a.Meta.Oversight); err != nil {
		return
	}
	a.Meta.Transparency, err = overlayTexts(args, "transparency", a.Meta.Transparency)
	return
}

// overlayTexts lays an object argument of texts by key over a copy of a
// record's texts: a key sent replaces its text, an empty one clears it, and a
// key the record does not hold is refused.
func overlayTexts[T any](args map[string]any, key string, cur *T) (*T, error) {
	var sent map[string]string
	present, err := decodeJSONArg(args, key, "a JSON object of texts by key", &sent)
	if err != nil || !present {
		return cur, err
	}

	have := map[string]string{}
	if cur != nil {
		buf, _ := json.Marshal(cur)
		_ = json.Unmarshal(buf, &have)
	}
	var allowed []string
	t := reflect.TypeFor[T]()
	for i := 0; i < t.NumField(); i++ {
		allowed = append(allowed, strings.Split(t.Field(i).Tag.Get("json"), ",")[0])
	}

	for k, v := range sent {
		if !slices.Contains(allowed, k) {
			return nil, fmt.Errorf("%s takes only the keys %s; got %q", key, strings.Join(allowed, ", "), k)
		}
		have[k] = strings.TrimSpace(v)
	}

	out := new(T)
	buf, _ := json.Marshal(have)
	if err = json.Unmarshal(buf, out); err != nil {
		return nil, err
	}
	return out, nil
}

// syncAiSystemEntries makes an AI system's entries the references sent. New
// entries go in first and are taken back out if one is refused, so a refused
// list leaves the entries as they were.
func syncAiSystemEntries(ctx context.Context, id uint64, want []string) error {
	have, err := aiSystemService().MemberList(ctx, id)
	if err != nil {
		return fmt.Errorf("its entries could not be read: %w", err)
	}
	held := map[string]bool{}
	for _, e := range have {
		held[e.ResourceRef] = true
	}

	keep := map[string]bool{}
	var added []string
	for _, ref := range want {
		if ref = strings.TrimSpace(ref); ref == "" || keep[ref] {
			continue
		}
		keep[ref] = true
		if held[ref] {
			continue
		}
		if err = aiSystemService().MemberAdd(ctx, id, ref); err != nil {
			for _, a := range added {
				_ = aiSystemService().MemberRemove(ctx, id, a)
			}
			return fmt.Errorf("entry %q was refused (it must be one of this project's own resources, as \"<kind>/<id>\"), and the entries were left as they were: %w", ref, err)
		}
		added = append(added, ref)
	}

	for _, e := range have {
		if !keep[e.ResourceRef] {
			if err = aiSystemService().MemberRemove(ctx, id, e.ResourceRef); err != nil {
				return fmt.Errorf("entry %q could not be removed: %w", e.ResourceRef, err)
			}
		}
	}
	return nil
}

func aiSystemLinks(projectID uint64) map[string]string {
	return map[string]string{"url": weburl.ProjectAiSystems(projectID)}
}

func (i aiSystemDetail) ItemSource() toolkit.Resource { return i.src }

func (i aiSystemItem) ItemSource() toolkit.Resource { return i.src }
