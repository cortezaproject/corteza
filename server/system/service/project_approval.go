package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strconv"
	"strings"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// versionFingerprint is the shape a gate request is raised against.
//
// The invalidation rule is "signing states that THIS revision, as it stands,
// is fit to ship" -- so a signature has to die when the revision changes, and
// only then. That "only then" is the hard half, because the deployment plan is
// computed from LIVE data on both sides: the parent is the running project, and
// someone adding a record to it between approval and publish must not retire an
// approval that had nothing to do with them.
//
// So the fingerprint covers the DRAFT's contribution and nothing else:
//
//   - what the revision contains: every resource the project graph enumerates
//     (kind + handle, the same identity the diff matches on), plus every module
//     with its fields and their types. This is what makes the fingerprint work
//     on a FIRST publish too, where there is no parent and the plan is empty by
//     definition -- an empty plan says nothing about risk (which is why a first
//     publish needs approval at all), so something else has to carry it.
//   - what publishing would change: each plan change's op/kind/module/name/
//     detail/path/risk, and the suggested record mapping.
//
// Deliberately EXCLUDED: ProjectChange.Records. It is moduleRecordCount over
// the PARENT namespace, so it moves every time anyone uses the live app.
// Including it would have made the approval expire on its own, with an error
// telling the approver the revision had changed when nobody had touched it.
// Plan.Risk is excluded for the same reason it is redundant -- it is derived
// from the per-change risks, which are all here.
func (svc *project) versionFingerprint(ctx context.Context, draft *types.Project) (string, error) {
	lines := make([]string, 0, 64)

	// -- what the revision contains -----------------------------------------
	_, src, err := ProjectGraph(svc.store).fetch(ctx, draft.ID)
	if err != nil {
		return "", err
	}
	for _, s := range src {
		// Modules are covered field-by-field below; users are membership rather
		// than something a publish deploys; knowledge bases are loaded unscoped
		// so they are identical on both sides by construction. Same exclusions
		// the diff makes, for the same reasons -- see resourceDiffSkip.
		if resourceDiffSkip[s.Kind] {
			continue
		}
		lines = append(lines, "res\x1f"+diffKey(s)+"\x1f"+firstNonEmpty(s.Name, s.Handle))
	}

	mods, _, err := store.SearchComposeModules(ctx, svc.store, composeTypes.ModuleFilter{
		NamespaceID: draft.Config.NamespaceID,
	})
	if err != nil {
		return "", err
	}
	for _, m := range mods {
		lines = append(lines, "mod\x1f"+m.Handle+"\x1f"+m.Name)
	}
	if len(mods) > 0 {
		ff, _, err := store.SearchComposeModuleFields(ctx, svc.store, composeTypes.ModuleFieldFilter{
			ModuleID: mods.IDs(),
		})
		if err != nil {
			return "", err
		}
		byID := make(map[uint64]string, len(mods))
		for _, m := range mods {
			byID[m.ID] = m.Handle
		}
		for _, f := range ff {
			lines = append(lines, "fld\x1f"+byID[f.ModuleID]+"\x1f"+f.Name+"\x1f"+f.Kind)
		}
	}

	// -- what the revision states and how it is governed ---------------------
	gov, err := svc.governanceLines(ctx, draft)
	if err != nil {
		return "", err
	}
	lines = append(lines, gov...)

	// -- what publishing would change ---------------------------------------
	if draft.ParentRevisionID != 0 {
		parent, err := loadProject(ctx, svc.store, draft.ParentRevisionID)
		if err != nil {
			return "", err
		}

		plan, err := svc.computeDeploymentPlan(ctx, parent, draft)
		if err != nil {
			return "", err
		}

		for _, c := range plan.Changes {
			lines = append(lines, strings.Join([]string{
				"chg", string(c.Op), c.Kind, c.Module, c.Name, c.Detail, c.Path, string(c.Risk),
			}, "\x1f"))
		}
		for _, m := range plan.SuggestedMappings {
			for _, f := range m.Fields {
				lines = append(lines, strings.Join([]string{
					"map", m.Module, f.SourceField, f.TargetField, f.Op, f.Value, f.OnError,
				}, "\x1f"))
			}
			if len(m.Fields) == 0 {
				lines = append(lines, "map\x1f"+m.Module)
			}
		}
	}

	// Every source above is a store search with no promised order, and a hash
	// over an unordered list is a coin flip: publishing would refuse an
	// untouched revision roughly whenever the rows came back differently.
	sort.Strings(lines)

	h := sha256.New()
	// Length-prefixed so no rearrangement of the same bytes across lines can
	// collide with a different set of lines.
	for _, l := range lines {
		h.Write([]byte(strconv.Itoa(len(l))))
		h.Write([]byte{'\x1e'})
		h.Write([]byte(l))
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}

// governanceLines are the parts of a revision the project graph does not
// enumerate: its Context registers, its Setup config and gate set, and its
// role matrices, which decide who may sign it. Each row is hashed by content;
// timestamps and authorship are left out so saving an unchanged record does
// not move the fingerprint.
func (svc *project) governanceLines(ctx context.Context, draft *types.Project) ([]string, error) {
	var lines []string

	add := func(kind string, v any) error {
		raw, err := json.Marshal(v)
		if err != nil {
			return err
		}
		var m map[string]any
		if err = json.Unmarshal(raw, &m); err != nil {
			return err
		}
		for _, k := range []string{"createdAt", "updatedAt", "deletedAt", "createdBy", "updatedBy", "deletedBy"} {
			delete(m, k)
		}
		raw, err = json.Marshal(m)
		if err != nil {
			return err
		}
		lines = append(lines, kind+"\x1f"+string(raw))
		return nil
	}

	policies, _, err := store.SearchProjectPolicys(ctx, svc.store, types.ProjectPolicyFilter{ProjectID: draft.ID})
	if err != nil {
		return nil, err
	}
	for _, r := range policies {
		if err = add("pol", r); err != nil {
			return nil, err
		}
	}

	sdr, _, err := store.SearchProjectSensitiveDatas(ctx, svc.store, types.ProjectSensitiveDataFilter{ProjectID: draft.ID})
	if err != nil {
		return nil, err
	}
	for _, r := range sdr {
		if err = add("sdr", r); err != nil {
			return nil, err
		}
	}

	dpia, _, err := store.SearchProjectDpias(ctx, svc.store, types.ProjectDpiaFilter{ProjectID: draft.ID})
	if err != nil {
		return nil, err
	}
	for _, r := range dpia {
		if err = add("dpia", r); err != nil {
			return nil, err
		}
	}

	forms, _, err := store.SearchProjectExternalForms(ctx, svc.store, types.ProjectExternalFormFilter{ProjectID: draft.ID})
	if err != nil {
		return nil, err
	}
	for _, r := range forms {
		if err = add("ef", r); err != nil {
			return nil, err
		}
	}

	pwas, _, err := store.SearchProjectPwas(ctx, svc.store, types.ProjectPwaFilter{ProjectID: draft.ID})
	if err != nil {
		return nil, err
	}
	for _, r := range pwas {
		if err = add("pwa", r); err != nil {
			return nil, err
		}
	}

	cdns, _, err := store.SearchProjectCdns(ctx, svc.store, types.ProjectCdnFilter{ProjectID: draft.ID})
	if err != nil {
		return nil, err
	}
	for _, r := range cdns {
		if err = add("cdn", r); err != nil {
			return nil, err
		}
	}

	kbr, _, err := store.SearchProjectKnowledgeRegisters(ctx, svc.store, types.ProjectKnowledgeRegisterFilter{ProjectID: draft.ID})
	if err != nil {
		return nil, err
	}
	for _, r := range kbr {
		if err = add("kbr", r); err != nil {
			return nil, err
		}
	}

	rte, _, err := store.SearchProjectRuntimeEnforcements(ctx, svc.store, types.ProjectRuntimeEnforcementFilter{ProjectID: draft.ID})
	if err != nil {
		return nil, err
	}
	for _, r := range rte {
		if err = add("rte", r); err != nil {
			return nil, err
		}
	}

	mr, _, err := store.SearchProjectMonitoringRules(ctx, svc.store, types.ProjectMonitoringRuleFilter{ProjectID: draft.ID})
	if err != nil {
		return nil, err
	}
	for _, r := range mr {
		if err = add("mr", r); err != nil {
			return nil, err
		}
	}

	scenarios, _, err := store.SearchProjectFriaScenarios(ctx, svc.store, types.ProjectFriaScenarioFilter{ProjectID: draft.ID})
	if err != nil {
		return nil, err
	}
	for _, r := range scenarios {
		if err = add("scn", r); err != nil {
			return nil, err
		}
	}

	frameworks, _, err := store.SearchProjectRiskFrameworks(ctx, svc.store, types.ProjectRiskFrameworkFilter{ProjectID: draft.ID})
	if err != nil {
		return nil, err
	}
	for _, r := range frameworks {
		if err = add("rfw", r); err != nil {
			return nil, err
		}
	}

	if err = add("res", draft.Config.ResourceManagement); err != nil {
		return nil, err
	}
	if err = add("gates", draft.Config.GateSet()); err != nil {
		return nil, err
	}
	// Only a switched-off cdnjs is a line, so a version that never touched it
	// keeps the fingerprint it had.
	if draft.Config.CdnjsOff {
		lines = append(lines, "cdnjs\x1foff")
	}

	for _, r := range types.ProjectMemberRoles {
		m, _ := draft.Config.RoleMatrix(r)
		if err = add("role\x1f"+string(r), m); err != nil {
			return nil, err
		}
	}

	return lines, nil
}
