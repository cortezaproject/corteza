package agentic

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations for these handlers are in project_end_user_notice_tools.go, in
// the same order.

// projectNotice are the calls the privacy notice tools make; a variable so
// tests can stand in for the service.
var projectNotice = struct {
	save    func(ctx context.Context, projectID uint64, title, body string, checklist []string) (*sysTypes.ProjectPrivacyNoticeVersion, error)
	publish func(ctx context.Context, projectID uint64) (*sysTypes.ProjectPrivacyNoticeVersion, error)
}{
	save: func(ctx context.Context, projectID uint64, title, body string, checklist []string) (*sysTypes.ProjectPrivacyNoticeVersion, error) {
		return sysService.DefaultProject.SavePrivacyNoticeDraft(ctx, projectID, title, body, checklist, nil)
	},
	publish: func(ctx context.Context, projectID uint64) (*sysTypes.ProjectPrivacyNoticeVersion, error) {
		return sysService.DefaultProject.PublishPrivacyNotice(ctx, projectID)
	},
}

type noticeVersionItem struct {
	Version     int        `json:"version"`
	Title       string     `json:"title"`
	Body        string     `json:"body,omitempty"`
	Checklist   []string   `json:"checklist"`
	Status      string     `json:"status"`
	PublishedAt *time.Time `json:"publishedAt,omitempty"`
	PublishedBy string     `json:"publishedBy,omitempty"`
	CreatedBy   string     `json:"createdBy,omitempty"`
	UpdatedAt   *time.Time `json:"updatedAt,omitempty"`
}

func noticeItem(v *sysTypes.ProjectPrivacyNoticeVersion, withBody bool) *noticeVersionItem {
	if v == nil {
		return nil
	}
	it := &noticeVersionItem{Version: v.Number, Title: v.Title, Checklist: sysTypes.PrivacyNoticeChecklistOf(v.Meta.Checklist), Status: "draft", PublishedAt: v.PublishedAt, UpdatedAt: v.UpdatedAt}
	if v.Published() {
		it.Status = "published"
		it.PublishedBy = idStr(v.PublishedBy)
	}
	if v.CreatedBy != 0 {
		it.CreatedBy = idStr(v.CreatedBy)
	}
	if withBody {
		it.Body = v.Body
	}
	return it
}

func (h *projectHandler) endUserNoticeLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	p, err := findProject(ctx, projectID)
	if err != nil {
		return nil, toolkit.Errf("project lookup", err)
	}

	st, err := projectEndUsers.notice(ctx, p.ID)
	if err != nil {
		return nil, toolkit.Errf("privacy notice lookup", err)
	}

	history := make([]*noticeVersionItem, 0, len(st.Versions))
	for _, v := range st.Versions {
		history = append(history, noticeItem(v, false))
	}

	res := map[string]any{
		"projectID": idStr(p.ID),
		"current":   noticeItem(st.Current, true),
		"draft":     noticeItem(st.Draft, true),
		"versions":  history,
	}

	if raw := strings.TrimSpace(strings.TrimPrefix(strings.ToLower(toolkit.Str(args, "version")), "v")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			return nil, toolkit.WithCode(fmt.Errorf("version is a version number such as \"2\", got %q", toolkit.Str(args, "version")), toolkit.CodeInvalidArgument, "")
		}
		var found *sysTypes.ProjectPrivacyNoticeVersion
		for _, v := range st.Versions {
			if v.Number == n {
				found = v
			}
		}
		if found == nil {
			return nil, toolkit.NotFoundf("the privacy notice of project %s has no version %d", projectName(p), n)
		}
		res["version"] = noticeItem(found, true)
	}

	if st.Current == nil && st.Draft == nil {
		res["note"] = "no privacy notice yet; write one with system_project_end_user_notice_update, then publish it"
	}

	return toolkit.JSONResultWith(res, map[string]string{"url": projectSectionURL(p.ID, "build", "users")})
}

func (h *projectHandler) endUserNoticeUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	p, err := findProject(ctx, projectID)
	if err != nil {
		return nil, toolkit.Errf("project lookup", err)
	}

	title, err := toolkit.ReqStr(args, "title")
	if err != nil {
		return nil, err
	}
	body, err := toolkit.ReqStr(args, "body")
	if err != nil {
		return nil, err
	}

	var checklist []string
	present, err := toolkit.JSONArg(args, "checklist", "checklist", &checklist)
	if err != nil {
		return nil, toolkit.WithCode(err, toolkit.CodeInvalidArgument, "")
	}
	for _, k := range checklist {
		if !slices.Contains(sysTypes.PrivacyNoticeChecklist, k) {
			return nil, toolkit.WithCode(fmt.Errorf("checklist key %q is not one of %s", k, strings.Join(sysTypes.PrivacyNoticeChecklist, ", ")), toolkit.CodeInvalidArgument, "")
		}
	}
	if present && checklist == nil {
		checklist = []string{}
	}

	v, err := projectNotice.save(ctx, p.ID, strings.TrimSpace(title), body, checklist)
	if err != nil {
		return nil, toolkit.Errf("privacy notice update", err)
	}

	return toolkit.JSONResultWith(map[string]any{
		"projectID": idStr(p.ID),
		"draft":     noticeItem(v, false),
		"note":      fmt.Sprintf("saved as the draft of version %d; end-users see it once it is published with system_project_end_user_notice_publish", v.Number),
	}, map[string]string{"url": projectSectionURL(p.ID, "build", "users")})
}

func (h *projectHandler) endUserNoticePublish(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	p, err := findProject(ctx, projectID)
	if err != nil {
		return nil, toolkit.Errf("project lookup", err)
	}

	v, err := projectNotice.publish(ctx, p.ID)
	if err != nil {
		return nil, toolkit.Errf("privacy notice publish", err)
	}

	return toolkit.JSONResultWith(map[string]any{
		"projectID": idStr(p.ID),
		"current":   noticeItem(v, false),
		"note":      fmt.Sprintf("version %d is now current; every end-user who has not acknowledged it is asked to read and acknowledge it the next time they open the application", v.Number),
	}, map[string]string{"url": projectSectionURL(p.ID, "build", "users")})
}
