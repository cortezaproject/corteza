package agentic

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/system/comply"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

var submissionService = func() sysService.ProjectSubmissionService {
	return sysService.DefaultProjectSubmission
}

type submissionDetail struct {
	src            toolkit.Resource
	SubmissionID   string                              `json:"submissionID"`
	Ref            string                              `json:"ref"`
	ProjectID      string                              `json:"projectID"`
	RevisionID     string                              `json:"revisionID"`
	AiSystemID     string                              `json:"aiSystemID,omitempty"`
	RequestID      string                              `json:"requestID,omitempty"`
	Regime         string                              `json:"regime"`
	Obligation     string                              `json:"obligation"`
	Status         string                              `json:"status"`
	Next           string                              `json:"next,omitempty"`
	Scope          string                              `json:"scope,omitempty"`
	DueAt          *time.Time                          `json:"dueAt,omitempty"`
	DueNote        string                              `json:"dueNote,omitempty"`
	SubmittedAt    *time.Time                          `json:"submittedAt,omitempty"`
	AcknowledgedAt *time.Time                          `json:"acknowledgedAt,omitempty"`
	GeneratedAt    *time.Time                          `json:"generatedAt,omitempty"`
	Coverage       sysTypes.ProjectSubmissionCoverage  `json:"coverage"`
	Sections       []sysTypes.ProjectSubmissionSection `json:"sections"`
	CreatedAt      time.Time                           `json:"createdAt"`
	UpdatedAt      *time.Time                          `json:"updatedAt,omitempty"`
}

type submissionItem struct {
	src          toolkit.Resource
	SubmissionID string                             `json:"submissionID"`
	Ref          string                             `json:"ref"`
	Obligation   string                             `json:"obligation"`
	Status       string                             `json:"status"`
	RevisionID   string                             `json:"revisionID"`
	AiSystemID   string                             `json:"aiSystemID,omitempty"`
	Scope        string                             `json:"scope,omitempty"`
	DueAt        *time.Time                         `json:"dueAt,omitempty"`
	Coverage     sysTypes.ProjectSubmissionCoverage `json:"coverage"`
	CreatedAt    time.Time                          `json:"createdAt"`
}

// submissionAnswer is one answer the update tool writes.
type submissionAnswer struct {
	Section     string `json:"section"`
	Requirement string `json:"requirement"`
	Written     string `json:"written"`
	Accept      bool   `json:"accept"`
}

func submissionRef(s *sysTypes.ProjectSubmission) string {
	r, _ := comply.Lookup(s.Regime)
	if r == nil {
		return s.Ref("")
	}
	return s.Ref(r.RefPrefix)
}

func newSubmissionDetail(s *sysTypes.ProjectSubmission) submissionDetail {
	return submissionDetail{
		src:            s,
		SubmissionID:   idStr(s.ID),
		Ref:            submissionRef(s),
		ProjectID:      idStr(s.ProjectID),
		RevisionID:     idStr(s.RevisionID),
		AiSystemID:     optIDStr(s.AiSystemID),
		RequestID:      optIDStr(s.RequestID),
		Regime:         s.Regime,
		Obligation:     s.Obligation,
		Status:         s.Status,
		Next:           s.Next(),
		Scope:          s.Meta.Scope,
		DueAt:          s.DueAt,
		DueNote:        s.Meta.DueNote,
		SubmittedAt:    s.SubmittedAt,
		AcknowledgedAt: s.AcknowledgedAt,
		GeneratedAt:    s.Meta.GeneratedAt,
		Coverage:       s.Coverage(),
		Sections:       nonNil(s.Meta.Sections),
		CreatedAt:      s.CreatedAt,
		UpdatedAt:      s.UpdatedAt,
	}
}

func newSubmissionItem(s *sysTypes.ProjectSubmission) submissionItem {
	return submissionItem{
		src:          s,
		SubmissionID: idStr(s.ID),
		Ref:          submissionRef(s),
		Obligation:   s.Obligation,
		Status:       s.Status,
		RevisionID:   idStr(s.RevisionID),
		AiSystemID:   optIDStr(s.AiSystemID),
		Scope:        s.Meta.Scope,
		DueAt:        s.DueAt,
		Coverage:     s.Coverage(),
		CreatedAt:    s.CreatedAt,
	}
}

func (h *projectHandler) submissionLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	regime, err := submissionRegime(args)
	if err != nil {
		return nil, err
	}

	id, err := toolkit.ID(args, "submissionID")
	if err != nil {
		return nil, err
	}
	if id > 0 {
		s, err := submissionInProject(ctx, projectID, id)
		if err != nil {
			return nil, err
		}
		return toolkit.JSONResult(newSubmissionDetail(s))
	}

	if _, ok := toolkit.OptStr(args, "catalogue"); ok {
		c, err := submissionService().Catalogue(ctx, projectID, regime)
		if err != nil {
			return nil, toolkit.Errf("submission catalogue", err)
		}
		return toolkit.JSONResult(c)
	}

	f := sysTypes.ProjectSubmissionFilter{ProjectID: projectID, Regime: regime}
	if err = setEnum(args, "obligation", obligationKeys(regime), false, &f.Obligation); err != nil {
		return nil, err
	}
	var status string
	if err = setEnum(args, "status", sysTypes.SubmissionStatuses, false, &status); err != nil {
		return nil, err
	}
	if status != "" {
		f.Status = []string{status}
	}
	if f.AiSystemID, err = toolkit.ID(args, "aiSystemID"); err != nil {
		return nil, err
	}
	if f.RevisionID, err = toolkit.ID(args, "revisionID"); err != nil {
		return nil, err
	}
	if f.Paging, err = paging(args); err != nil {
		return nil, err
	}
	f.Sort = filter.SortExprSet{{Column: "createdAt", Descending: true}}

	set, out, err := submissionService().Search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("submission list", err)
	}
	items := make([]submissionItem, 0, len(set))
	for _, s := range set {
		items = append(items, newSubmissionItem(s))
	}
	return toolkit.JSONResult(map[string]any{"submissions": items, "nextPageCursor": out.NextPage})
}

func (h *projectHandler) submissionCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	in := sysService.SubmissionGenerate{ProjectID: projectID}
	if in.Regime, err = submissionRegime(args); err != nil {
		return nil, err
	}
	if _, err = toolkit.ReqStr(args, "obligation"); err != nil {
		return nil, err
	}
	if err = setEnum(args, "obligation", obligationKeys(in.Regime), false, &in.Obligation); err != nil {
		return nil, err
	}
	if in.RevisionID, err = toolkit.ID(args, "revisionID"); err != nil {
		return nil, err
	}
	if in.AiSystemID, err = toolkit.ID(args, "aiSystemID"); err != nil {
		return nil, err
	}
	if in.DueAt, err = toolkit.OptTime(args, "dueAt"); err != nil {
		return nil, err
	}
	setText(args, "scope", &in.Scope)
	setText(args, "dueNote", &in.DueNote)

	s, err := submissionService().Generate(ctx, in)
	if err != nil {
		return nil, toolkit.Errf("submission generation", err)
	}
	return toolkit.JSONResult(newSubmissionDetail(s))
}

func (h *projectHandler) submissionUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "submissionID")
	if err != nil {
		return nil, err
	}
	s, err := submissionInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}

	var answers []submissionAnswer
	if err = setList(args, "answers", &answers); err != nil {
		return nil, err
	}

	_, scope := toolkit.OptStr(args, "scope")
	_, due := toolkit.OptStr(args, "dueAt")
	_, note := toolkit.OptStr(args, "dueNote")
	if scope || due || note {
		upd := s.Clone()
		setText(args, "scope", &upd.Meta.Scope)
		setText(args, "dueNote", &upd.Meta.DueNote)
		if due {
			if upd.DueAt, err = toolkit.OptTime(args, "dueAt"); err != nil {
				return nil, err
			}
		}
		if upd.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
			return nil, err
		}
		if s, err = submissionService().Update(ctx, upd); err != nil {
			return nil, toolkit.Errf("submission update", err)
		}
	}
	for i, a := range answers {
		if strings.TrimSpace(a.Section) == "" || strings.TrimSpace(a.Requirement) == "" {
			return nil, fmt.Errorf("answers[%d] needs its section and requirement, as the lookup shows them", i)
		}
		if s, err = submissionService().Answer(ctx, id, a.Section, a.Requirement, a.Written, a.Accept); err != nil {
			return nil, toolkit.Errf(fmt.Sprintf("answer to %q", a.Requirement), err)
		}
	}
	if toolkit.Bool(args, "regenerate") {
		if s, err = submissionService().Regenerate(ctx, id); err != nil {
			return nil, toolkit.Errf("submission regeneration", err)
		}
	}
	if toolkit.Bool(args, "advance") {
		if s, err = submissionService().Advance(ctx, id); err != nil {
			return nil, toolkit.Errf("submission advance", err)
		}
	}
	return toolkit.JSONResult(newSubmissionDetail(s))
}

// submissionInProject reads a live submission of the chain projectID belongs
// to.
func submissionInProject(ctx context.Context, projectID, id uint64) (*sysTypes.ProjectSubmission, error) {
	s, err := submissionService().FindByID(ctx, id)
	if err != nil {
		return nil, lookupErr("submission", id, projectID, "submission lookup", err)
	}
	return s, liveInProject("submission", id, s.ProjectID, submissionService().RootOf(ctx, projectID), s.DeletedAt)
}

// submissionRegime is the regime the arguments name, eu_ai_act when none.
func submissionRegime(args map[string]any) (string, error) {
	regime := sysTypes.ComplyRegimeEuAiAct
	if err := setEnum(args, "regime", []string{sysTypes.ComplyRegimeEuAiAct, sysTypes.ComplyRegimeIso42001, sysTypes.ComplyRegimeGdpr}, false, &regime); err != nil {
		return "", err
	}
	return regime, nil
}

func obligationKeys(regime string) []string {
	r, ok := comply.Lookup(regime)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(r.Obligations))
	for _, o := range r.Obligations {
		out = append(out, o.Key)
	}
	return out
}

func (i submissionDetail) ItemSource() toolkit.Resource { return i.src }

func (i submissionItem) ItemSource() toolkit.Resource { return i.src }
