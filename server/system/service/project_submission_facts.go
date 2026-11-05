package service

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/comply"
	"github.com/crusttech/human/server/system/types"
)

// facts are the records sub is read from: the version's registers and what
// it is built from, the chain's members, requests and submissions. A
// register is read whole; whether a row may show what it holds is decided
// per row by its area.
func (svc *projectSubmission) facts(ctx context.Context, sub *types.ProjectSubmission, version *types.Project, sys *types.ProjectAiSystem) (f *comply.Facts, err error) {
	f = &comply.Facts{Version: version, AiSystem: sys}
	vID, root := version.ID, sub.ProjectID

	if f.Versions, err = chainVersions(ctx, svc.store, root); err != nil {
		return nil, err
	}
	slices.SortFunc(f.Versions, func(a, b *types.Project) int { return a.Revision - b.Revision })

	if f.Scenarios, _, err = store.SearchProjectFriaScenarios(ctx, svc.store, types.ProjectFriaScenarioFilter{ProjectID: vID}); err != nil {
		return nil, err
	}
	if f.Policies, _, err = store.SearchProjectPolicys(ctx, svc.store, types.ProjectPolicyFilter{ProjectID: vID}); err != nil {
		return nil, err
	}
	if f.MonitoringRules, _, err = store.SearchProjectMonitoringRules(ctx, svc.store, types.ProjectMonitoringRuleFilter{ProjectID: vID}); err != nil {
		return nil, err
	}
	if f.SensitiveData, _, err = store.SearchProjectSensitiveDatas(ctx, svc.store, types.ProjectSensitiveDataFilter{ProjectID: vID}); err != nil {
		return nil, err
	}
	if f.Knowledge, _, err = store.SearchProjectKnowledgeRegisters(ctx, svc.store, types.ProjectKnowledgeRegisterFilter{ProjectID: vID}); err != nil {
		return nil, err
	}
	if f.Dpias, _, err = store.SearchProjectDpias(ctx, svc.store, types.ProjectDpiaFilter{ProjectID: vID}); err != nil {
		return nil, err
	}
	if f.Requests, _, err = store.SearchProjectRequests(ctx, svc.store, types.ProjectRequestFilter{ProjectID: root}); err != nil {
		return nil, err
	}
	if sub.RequestID != 0 {
		if f.Incident = types.ProjectRequestSet(f.Requests).FindByID(sub.RequestID); f.Incident == nil {
			f.Incident, _ = store.LookupProjectRequestByID(ctx, svc.store, sub.RequestID)
		}
	}
	f.Regime = sub.Regime
	subs, _, err := store.SearchProjectSubmissions(ctx, svc.store, types.ProjectSubmissionFilter{ProjectID: root})
	if err != nil {
		return nil, err
	}
	for _, s := range subs {
		if s.ID != sub.ID {
			f.Submissions = append(f.Submissions, s)
		}
	}

	if f.Members, err = svc.members(ctx, root); err != nil {
		return nil, err
	}
	if err = svc.built(ctx, vID, f); err != nil {
		return nil, err
	}
	if f.Resources, err = svc.aiResources(ctx, version); err != nil {
		return nil, err
	}

	// The event log is read only by those its own rights let in.
	if c, err := svc.eventLog.EventLogCounts(ctx, vID, ProjectEventLogFilter{}); err == nil && c.Events > 0 {
		f.Activity.Events = int(c.Events)
		if len(c.Days) > 0 {
			f.Activity.From, f.Activity.To = parseDay(c.Days[0].Day), parseDay(c.Days[len(c.Days)-1].Day)
		}
	}
	return f, nil
}

// members are the chain's members with their roles, by name.
func (svc *projectSubmission) members(ctx context.Context, root uint64) ([]comply.Named, error) {
	mm, _, err := store.SearchProjectMembers(ctx, svc.store, types.ProjectMemberFilter{ProjectID: root})
	if err != nil || len(mm) == 0 {
		return nil, err
	}
	ids := make([]string, 0, len(mm))
	for _, m := range mm {
		ids = append(ids, strconv.FormatUint(m.UserID, 10))
	}
	uu, _, err := store.SearchUsers(ctx, svc.store, types.UserFilter{UserID: ids})
	if err != nil {
		return nil, err
	}
	out := make([]comply.Named, 0, len(mm))
	for _, m := range mm {
		u := uu.FindByID(m.UserID)
		if u == nil {
			continue
		}
		out = append(out, comply.Named{Kind: roleWords(string(m.Role)), Name: firstNonEmpty(u.Name, u.Email, u.Handle)})
	}
	return out, nil
}

// built fills what the version is built from, from its graph: the kinds the
// caller's roles do not read are left out.
func (svc *projectSubmission) built(ctx context.Context, versionID uint64, f *comply.Facts) error {
	_, sources, err := ProjectGraph(svc.store).fetch(ctx, versionID)
	if err != nil {
		return err
	}
	sources = withoutKinds(filterSources(sources), hiddenGraphKinds(ctx, versionID))

	for _, s := range sources {
		n := comply.Named{Name: s.Name}
		switch s.Kind {
		case "automation":
			n.Kind = "TAQ"
			f.Automations = append(f.Automations, n)
		case "workflow":
			n.Kind = "workflow"
			f.Automations = append(f.Automations, n)
		case "agent":
			n.Kind = "agent"
			f.Automations = append(f.Automations, n)
		case "module":
			f.DataLayer = append(f.DataLayer, n)
		case "connection":
			f.Connections = append(f.Connections, n)
		case "page":
			f.Pages = append(f.Pages, n)
		case "role":
			f.Roles = append(f.Roles, n)
			if len(s.Refs) > 0 {
				f.Permissions = append(f.Permissions, comply.Named{Name: s.Name, Kind: fmt.Sprintf("rules on %d resources", len(s.Refs))})
			}
		case "user":
			f.Users++
		}
	}
	return nil
}

// aiResources are the AI providers version permits, each with its model.
func (svc *projectSubmission) aiResources(ctx context.Context, version *types.Project) ([]comply.Named, error) {
	pp, err := (&project{store: svc.store}).projectAiProviders(ctx, version)
	if err != nil {
		return nil, err
	}
	var out []comply.Named
	for _, p := range pp {
		if p.Permitted {
			out = append(out, comply.Named{Name: p.Name, Kind: p.Model})
		}
	}
	return out, nil
}

// roleWords spells a project role ("governance-owner") as words
// ("Governance owner").
func roleWords(role string) string {
	w := strings.ReplaceAll(role, "-", " ")
	if w == "" {
		return ""
	}
	return strings.ToUpper(w[:1]) + w[1:]
}

func parseDay(day string) *time.Time {
	t, err := time.Parse("2006-01-02", day)
	if err != nil {
		return nil
	}
	return &t
}
