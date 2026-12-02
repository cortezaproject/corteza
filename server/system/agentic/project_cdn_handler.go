package agentic

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/pkg/weburl"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations for these handlers are in project_cdn_tools.go, in the same
// order. Updates merge the way the record tools do (see
// project_record_handler.go).

// cdnService is the service the content delivery network tools call; a
// variable so tests can stand in for it.
var cdnService = func() sysService.ProjectCdnService {
	return sysService.DefaultProjectCdn
}

// cdnDetail is one CDN as the tools return it, keyed by the same names the
// create and update tools take where they are flat.
type cdnDetail struct {
	src            toolkit.Resource
	CdnID          string                     `json:"cdnID"`
	ProjectID      string                     `json:"projectID"`
	Name           string                     `json:"name"`
	Hosts          []string                   `json:"hosts"`
	Operator       string                     `json:"operator,omitempty"`
	Description    string                     `json:"description,omitempty"`
	Purpose        string                     `json:"purpose,omitempty"`
	Nature         string                     `json:"nature,omitempty"`
	AI             bool                       `json:"ai"`
	AIWhy          string                     `json:"aiWhy,omitempty"`
	AiSystemID     string                     `json:"aiSystemID,omitempty"`
	Assets         []sysTypes.ProjectCdnAsset `json:"assets"`
	DataLeaves     string                     `json:"dataLeaves,omitempty"`
	Region         string                     `json:"region,omitempty"`
	Status         string                     `json:"status"`
	ApproverUserID string                     `json:"approverUserID,omitempty"`
	DecidedAt      string                     `json:"decidedAt,omitempty"`
	DeclineReason  string                     `json:"declineReason,omitempty"`
	UsedBy         []sysTypes.ProjectCdnUse   `json:"usedBy"`
	CreatedAt      time.Time                  `json:"createdAt"`
	UpdatedAt      *time.Time                 `json:"updatedAt,omitempty"`
}

// cdnItem is a CDN in list mode.
type cdnItem struct {
	src    toolkit.Resource
	CdnID  string                   `json:"cdnID"`
	Name   string                   `json:"name"`
	Hosts  []string                 `json:"hosts"`
	Status string                   `json:"status"`
	AI     bool                     `json:"ai"`
	UsedBy []sysTypes.ProjectCdnUse `json:"usedBy"`
}

func (h *projectHandler) cdnLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	id, err := toolkit.ID(args, "cdnID")
	if err != nil {
		return nil, err
	}
	if id > 0 {
		c, err := cdnInProject(ctx, projectID, id)
		if err != nil {
			return nil, err
		}
		return cdnResult(ctx, c)
	}

	flt := sysTypes.ProjectCdnFilter{
		ProjectID: projectID,
		Query:     toolkit.Str(args, "query"),
	}
	if err = setEnum(args, "status", sysTypes.CdnStatuses, true, &flt.Status); err != nil {
		return nil, err
	}
	if flt.Paging, err = paging(args); err != nil {
		return nil, err
	}

	set, out, err := cdnService().Search(ctx, flt)
	if err != nil {
		return nil, toolkit.Errf("content delivery network list", err)
	}

	uses, err := cdnService().Uses(ctx, projectID)
	if err != nil {
		return nil, toolkit.Errf("content delivery network uses", err)
	}
	cdnjs, err := cdnService().CdnjsAllowed(ctx, projectID)
	if err != nil {
		return nil, toolkit.Errf("cdnjs", err)
	}

	items := make([]cdnItem, 0, len(set))
	for _, c := range set {
		if c.ProjectID != projectID || c.DeletedAt != nil {
			continue
		}
		items = append(items, cdnItem{
			src:    c,
			CdnID:  idStr(c.ID),
			Name:   c.Name,
			Hosts:  nonNil(c.Meta.Hosts),
			Status: c.Status,
			AI:     c.Meta.AI,
			UsedBy: cdnUsedBy(c, uses),
		})
	}

	return toolkit.JSONResultWith(map[string]any{
		"cdns":           items,
		"cdnjs":          cdnjs,
		"cdnjsUsedBy":    nonNil(uses[sysTypes.CdnjsOrigin]),
		"nextPageCursor": out.NextPage,
	}, cdnLinks(projectID))
}

func (h *projectHandler) cdnCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

	c := &sysTypes.ProjectCdn{ProjectID: projectID}
	if err = applyCdnArgs(c, args); err != nil {
		return nil, err
	}

	if c, err = cdnService().Create(ctx, c); err != nil {
		return nil, toolkit.Errf("content delivery network creation", err)
	}
	return cdnResult(ctx, c)
}

func (h *projectHandler) cdnUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "cdnID")
	if err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	c, err := cdnInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	c = c.Clone()
	if err = applyCdnArgs(c, args); err != nil {
		return nil, err
	}

	if c.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	if c, err = cdnService().Update(ctx, c); err != nil {
		return nil, toolkit.Errf("content delivery network update", err)
	}
	return cdnResult(ctx, c)
}

func (h *projectHandler) cdnDelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "cdnID")
	if err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	c, err := cdnInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	if err = cdnService().DeleteByID(ctx, c.ID); err != nil {
		return nil, toolkit.Errf("content delivery network delete", err)
	}
	return toolkit.Done("content delivery network %d (%q) deleted from project %d", c.ID, c.Name, projectID), nil
}

func (h *projectHandler) cdnjsSet(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	allowed, ok := toolkit.OptBool(args, "allowed")
	if !ok {
		return nil, fmt.Errorf("allowed is required: true switches cdnjs on, false off")
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	if _, err = cdnService().Cdnjs(ctx, projectID, allowed); err != nil {
		return nil, toolkit.Errf("cdnjs switch", err)
	}
	return toolkit.JSONResultWith(map[string]any{"projectID": idStr(projectID), "cdnjs": allowed}, cdnLinks(projectID))
}

func cdnInProject(ctx context.Context, projectID, id uint64) (*sysTypes.ProjectCdn, error) {
	c, err := cdnService().FindByID(ctx, id)
	if err != nil {
		return nil, lookupErr("content delivery network", id, projectID, "content delivery network lookup", err)
	}
	return c, liveInProject("content delivery network", id, c.ProjectID, projectID, c.DeletedAt)
}

// cdnUsedBy is what of uses names one of c's hosts, each once.
func cdnUsedBy(c *sysTypes.ProjectCdn, uses map[string][]sysTypes.ProjectCdnUse) []sysTypes.ProjectCdnUse {
	out := []sysTypes.ProjectCdnUse{}
	seen := map[sysTypes.ProjectCdnUse]bool{}
	for _, h := range c.Meta.Hosts {
		for _, u := range uses[h] {
			if !seen[u] {
				seen[u] = true
				out = append(out, u)
			}
		}
	}
	return out
}

// cdnResult is the CDN in full, with what names its hosts.
func cdnResult(ctx context.Context, c *sysTypes.ProjectCdn) (*mcp.CallToolResult, error) {
	uses, err := cdnService().Uses(ctx, c.ProjectID)
	if err != nil {
		return nil, toolkit.Errf("content delivery network uses", err)
	}
	m := c.Meta
	return toolkit.JSONResultWith(cdnDetail{
		src:            c,
		CdnID:          idStr(c.ID),
		ProjectID:      idStr(c.ProjectID),
		Name:           c.Name,
		Hosts:          nonNil(m.Hosts),
		Operator:       m.Operator,
		Description:    m.Description,
		Purpose:        m.Purpose,
		Nature:         m.Nature,
		AI:             m.AI,
		AIWhy:          m.AIWhy,
		AiSystemID:     optIDStr(c.AiSystemID),
		Assets:         nonNil(m.Assets),
		DataLeaves:     m.DataLeaves,
		Region:         m.Region,
		Status:         c.Status,
		ApproverUserID: m.ApproverID,
		DecidedAt:      m.DecidedAt,
		DeclineReason:  m.DeclineReason,
		UsedBy:         cdnUsedBy(c, uses),
		CreatedAt:      c.CreatedAt,
		UpdatedAt:      c.UpdatedAt,
	}, cdnLinks(c.ProjectID))
}

// applyCdnArgs lays the arguments the caller sent over c.
func applyCdnArgs(c *sysTypes.ProjectCdn, args map[string]any) (err error) {
	if err = setName(args, "name", &c.Name); err != nil {
		return
	}
	if err = setEnum(args, "status", sysTypes.CdnStatuses, false, &c.Status); err != nil {
		return
	}
	if err = setID(args, "aiSystemID", &c.AiSystemID); err != nil {
		return
	}

	m := &c.Meta
	if err = setCdnHosts(args, &m.Hosts); err != nil {
		return
	}
	for key, dst := range map[string]*string{
		"operator": &m.Operator, "description": &m.Description, "purpose": &m.Purpose, "nature": &m.Nature,
		"aiWhy": &m.AIWhy, "dataLeaves": &m.DataLeaves, "region": &m.Region, "declineReason": &m.DeclineReason,
	} {
		setText(args, key, dst)
	}
	if ai, ok := toolkit.OptBool(args, "ai"); ok {
		m.AI = ai
	}
	if err = setList(args, "assets", &m.Assets); err != nil {
		return
	}

	var approver uint64
	if _, ok := toolkit.OptStr(args, "approverUserID"); ok {
		if err = setID(args, "approverUserID", &approver); err != nil {
			return
		}
		m.ApproverID = ""
		if approver != 0 {
			m.ApproverID = strconv.FormatUint(approver, 10)
		}
	}
	return nil
}

// setCdnHosts overlays the hosts, sent as a JSON array or a comma-separated
// list; the list is replaced whole.
func setCdnHosts(args map[string]any, dst *[]string) error {
	raw, ok := args["hosts"]
	if !ok || raw == nil {
		return nil
	}

	var vv []string
	if s, isStr := raw.(string); isStr && !strings.HasPrefix(strings.TrimSpace(s), "[") {
		for _, v := range strings.Split(s, ",") {
			if v = strings.TrimSpace(v); v != "" {
				vv = append(vv, v)
			}
		}
	} else if _, err := decodeJSONArg(args, "hosts", "a JSON array or a comma-separated list", &vv); err != nil {
		return err
	}
	*dst = vv
	return nil
}

func cdnLinks(projectID uint64) map[string]string {
	return map[string]string{"url": weburl.ProjectCdns(projectID)}
}

func (i cdnDetail) ItemSource() toolkit.Resource { return i.src }

func (i cdnItem) ItemSource() toolkit.Resource { return i.src }
