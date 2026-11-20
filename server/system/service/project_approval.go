package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"sort"
	"strconv"
	"strings"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/rbac"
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
//   - what the revision contains: every resource the project graph enumerates,
//     by the identity the diff matches on and by its stored content, plus every
//     module, field and page layout by content. Content leaves out when and by
//     whom a row was written (volatileKeys) and what the system writes into it
//     (contentDrop), so a save that changes nothing changes nothing here. This
//     is what makes the fingerprint work on a FIRST publish too, where there is no parent and the plan is empty by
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
	p, err := svc.gatePrints(ctx, draft)
	if err != nil {
		return "", err
	}
	return p.whole, nil
}

// printLine is one part of a version as the fingerprint hashes it, with the
// console areas it belongs to; a line with none belongs to every gate.
type printLine struct {
	text  string
	areas []string
}

// versionPrints is a version's fingerprint as a whole, and the lines it is
// hashed from, so each gate can be held to the part of the version it covers.
type versionPrints struct {
	whole string
	lines []printLine
}

// of is the fingerprint of the part of the version gate key covers; the
// conformity gate covers all of it.
func (p *versionPrints) of(key string) string {
	if key == types.GateRequiredKey {
		return p.whole
	}
	sub := make([]string, 0, len(p.lines))
	for _, l := range p.lines {
		if types.GateCovers(key, l.areas) {
			sub = append(sub, l.text)
		}
	}
	return hashLines(sub)
}

// For is the fingerprint request r is held to: its gate's area, or the whole
// version for a request raised before gates had areas.
func (p *versionPrints) For(r *types.ProjectApproval) string {
	if r != nil && r.FingerprintScope == types.GateFingerprintScopeGate {
		return p.of(r.Gate)
	}
	return p.whole
}

// graphKindAreas are the console sections each kind of resource the project
// graph enumerates belongs to; a kind not listed belongs to every gate.
var graphKindAreas = map[string][]string{
	"module":         {"build.dataLayer"},
	"field":          {"build.dataLayer"},
	"database-field": {"build.dataLayer"},
	"connection":     {"build.connections", "setup.connections"},
	"automation":     {"build.automations"},
	"workflow":       {"build.automations"},
	"agent":          {"build.agents"},
	"knowledge-base": {"build.agents", "govern.knowledgeBases"},
	"role":           {"build.roles", "build.permissions", "build.users"},
	"page":           {"build.pages"},
	"page-layout":    {"build.pages"},
	"chart":          {"build.pages"},
	"namespace":      {"build.pages"},
	"app":            {"build.customApp"},
	"chatbot":        {"build.chatbots"},
	"llm-provider":   {"setup.aiProviders"},
}

// governanceAreas are the console sections each governance line belongs to,
// by the kind it is added under.
var governanceAreas = map[string][]string{
	"pol":   {"context.policies"},
	"sdr":   types.ProjectSensitiveDataSections,
	"dpia":  types.ProjectDpiaSections,
	"ef":    types.ExternalFormSections,
	"pwa":   types.PwaSections,
	"cdn":   types.ProjectCdnSections,
	"cdnjs": types.ProjectCdnSections,
	"kbr":   types.ProjectKnowledgeRegisterSections,
	"rte":   types.ProjectRuntimeEnforcementSections,
	"mr":    types.ProjectMonitoringRuleSections,
	"scn":   types.ProjectRiskSections,
	"rfw":   types.ProjectRiskSections,
	"ais":   types.ProjectAiSystemSections,
	"sum":   {"setup.summary"},
	"res":   {"setup.aiProviders", "setup.infraProviders", "setup.connections"},
	"gates": {"setup.gates"},
	"role":  {"setup.members"},
}

// gatePrints fingerprints a version, line by line with the areas each line
// belongs to.
func (svc *project) gatePrints(ctx context.Context, draft *types.Project) (*versionPrints, error) {
	lines := make([]printLine, 0, 64)
	add := func(text string, areas ...string) {
		lines = append(lines, printLine{text: text, areas: areas})
	}

	// -- what the revision contains -----------------------------------------
	_, src, err := ProjectGraph(svc.store).fetch(ctx, draft.ID)
	if err != nil {
		return nil, err
	}
	for _, s := range src {
		// Modules are covered field-by-field below; users are membership rather
		// than something a publish deploys; knowledge bases are loaded unscoped
		// so they are identical on both sides by construction. Same exclusions
		// the diff makes, for the same reasons -- see resourceDiffSkip.
		if resourceDiffSkip[s.Kind] {
			continue
		}
		add("res\x1f"+diffKey(s)+"\x1f"+firstNonEmpty(s.Name, s.Handle)+"\x1f"+contentPrint(s.Content, contentDrop[s.Kind]...), graphKindAreas[s.Kind]...)
	}

	mods, _, err := store.SearchComposeModules(ctx, svc.store, composeTypes.ModuleFilter{
		NamespaceID: draft.Config.NamespaceID,
	})
	if err != nil {
		return nil, err
	}
	for _, m := range mods {
		add("mod\x1f"+m.Handle+"\x1f"+contentPrint(m, "fields"), "build.dataLayer")
	}
	if len(mods) > 0 {
		ff, _, err := store.SearchComposeModuleFields(ctx, svc.store, composeTypes.ModuleFieldFilter{
			ModuleID: mods.IDs(),
		})
		if err != nil {
			return nil, err
		}
		byID := make(map[uint64]string, len(mods))
		for _, m := range mods {
			byID[m.ID] = m.Handle
		}
		for _, f := range ff {
			add("fld\x1f"+byID[f.ModuleID]+"\x1f"+f.Name+"\x1f"+contentPrint(f), "build.dataLayer")
		}
	}

	layouts, _, err := store.SearchComposePageLayouts(ctx, svc.store, composeTypes.PageLayoutFilter{
		NamespaceID: draft.Config.NamespaceID,
	})
	if err != nil {
		return nil, err
	}
	for _, l := range layouts {
		add("lay\x1f"+l.Handle+"\x1f"+contentPrint(l), "build.pages")
	}

	// -- what the revision states and how it is governed ---------------------
	gov, err := svc.governanceLines(ctx, draft)
	if err != nil {
		return nil, err
	}
	lines = append(lines, gov...)

	// -- what publishing would change ---------------------------------------
	if draft.ParentRevisionID != 0 {
		parent, err := loadProject(ctx, svc.store, draft.ParentRevisionID)
		if err != nil {
			return nil, err
		}

		plan, err := svc.computeDeploymentPlan(ctx, parent, draft)
		if err != nil {
			return nil, err
		}

		for _, c := range plan.Changes {
			add(strings.Join([]string{
				"chg", string(c.Op), c.Kind, c.Module, c.Name, c.Detail, c.Path, string(c.Risk),
			}, "\x1f"), graphKindAreas[c.Kind]...)
		}
		for _, m := range plan.SuggestedMappings {
			for _, f := range m.Fields {
				add(strings.Join([]string{
					"map", m.Module, f.SourceField, f.TargetField, f.Op, f.Value, f.OnError,
				}, "\x1f"), "build.dataLayer")
			}
			if len(m.Fields) == 0 {
				add("map\x1f"+m.Module, "build.dataLayer")
			}
		}
	}

	all := make([]string, len(lines))
	for i, l := range lines {
		all[i] = l.text
	}
	return &versionPrints{whole: hashLines(all), lines: lines}, nil
}

// hashLines hashes a set of fingerprint lines. Every source is a store search
// with no promised order, and a hash over an unordered list is a coin flip:
// publishing would refuse an untouched revision roughly whenever the rows came
// back differently, so the lines are sorted first.
func hashLines(lines []string) string {
	sorted := slices.Clone(lines)
	sort.Strings(sorted)

	h := sha256.New()
	// Length-prefixed so no rearrangement of the same bytes across lines can
	// collide with a different set of lines.
	for _, l := range sorted {
		h.Write([]byte(strconv.Itoa(len(l))))
		h.Write([]byte{'\x1e'})
		h.Write([]byte(l))
	}

	return hex.EncodeToString(h.Sum(nil))
}

// governanceLines are the parts of a revision the project graph does not
// enumerate: its Context registers, its AI systems, its Summary, its Setup
// config and gate set, and its role matrices, which decide who may sign it.
// Each row is hashed by content;
// timestamps and authorship are left out so saving an unchanged record does
// not move the fingerprint.
func (svc *project) governanceLines(ctx context.Context, draft *types.Project) ([]printLine, error) {
	var lines []printLine

	add := func(kind string, v any) error {
		m, err := contentMap(v)
		if err != nil {
			return err
		}
		raw, err := json.Marshal(m)
		if err != nil {
			return err
		}
		area, _, _ := strings.Cut(kind, "\x1f")
		lines = append(lines, printLine{text: kind + "\x1f" + string(raw), areas: governanceAreas[area]})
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

	systems, _, err := store.SearchProjectAiSystems(ctx, svc.store, types.ProjectAiSystemFilter{ProjectID: draft.ID})
	if err != nil {
		return nil, err
	}
	for _, r := range systems {
		entries, _, err := store.SearchProjectAiSystemEntrys(ctx, svc.store, types.ProjectAiSystemEntryFilter{ProjectAiSystemID: r.ID})
		if err != nil {
			return nil, err
		}
		refs := make([]string, 0, len(entries))
		for _, e := range entries {
			refs = append(refs, e.ResourceRef)
		}
		sort.Strings(refs)
		if err = add("ais", aiSystemContent{r, refs}); err != nil {
			return nil, err
		}
	}

	if err = add("sum", draft.Meta); err != nil {
		return nil, err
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
		lines = append(lines, printLine{text: "cdnjs\x1foff", areas: governanceAreas["cdnjs"]})
	}

	for _, r := range types.ProjectMemberRoles {
		m, _ := draft.Config.RoleMatrix(r)
		if err = add("role\x1f"+string(r), m); err != nil {
			return nil, err
		}
	}

	return lines, nil
}

// volatileKeys are the parts of a stored row that change when it is written
// without its content changing: when, and by whom.
var volatileKeys = map[string]bool{
	"createdAt": true, "updatedAt": true, "deletedAt": true,
	"createdBy": true, "updatedBy": true, "deletedBy": true,
	"qmsUpdatedAt": true, "qmsUpdatedBy": true,
}

// contentDrop are the top-level keys of a graph resource that the system or
// the instance writes rather than the revision: an agent's save counter, an
// application's per-user flags and its place in the instance's app list.
var contentDrop = map[string][]string{
	"agent": {"revision"},
	"app":   {"flags", "weight"},
}

// contentMap is v as a JSON object without its volatile keys, at any depth.
func contentMap(v any) (map[string]any, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err = json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	stripVolatile(m)
	return m, nil
}

func stripVolatile(v any) {
	switch t := v.(type) {
	case map[string]any:
		for k, c := range t {
			if volatileKeys[k] {
				delete(t, k)
				continue
			}
			stripVolatile(c)
		}
	case []any:
		for _, c := range t {
			stripVolatile(c)
		}
	}
}

// contentPrint is a digest of v's content: v as JSON, without its volatile keys
// and without the top-level keys in drop. JSON objects marshal with sorted
// keys, so the same content always prints the same.
func contentPrint(v any, drop ...string) string {
	if v == nil {
		return ""
	}
	m, err := contentMap(v)
	if err != nil {
		return "!" + err.Error()
	}
	for _, k := range drop {
		delete(m, k)
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return "!" + err.Error()
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// configuredConnectionContent is what a configured connection holds for the
// revision: not the connector definition it snapshots, and not the discovery
// state the poller writes into its config.
func configuredConnectionContent(c *types.ConfiguredConnection) any {
	cfg := c.Config
	cfg.Discovery = nil
	return struct {
		Name         string                           `json:"name"`
		Status       string                           `json:"status"`
		ConnectionID uint64                           `json:"connectionID,string"`
		Config       types.ConfiguredConnectionConfig `json:"config"`
	}{c.Name, c.Status, c.ConnectionID, cfg}
}

// workflowContent is a workflow with the triggers that start it.
type workflowContent struct {
	*automationTypes.Workflow
	Triggers automationTypes.TriggerSet `json:"triggers"`
}

// applicationContent is an application with its source, which its JSON leaves out.
type applicationContent struct {
	*types.Application
	Source string `json:"source"`
}

// roleContent is a role with the permission rules it holds.
type roleContent struct {
	*types.Role
	Rules rbac.RuleSet `json:"rules"`
}

// aiSystemContent is an AI system with the resources it includes.
type aiSystemContent struct {
	*types.ProjectAiSystem
	Entries []string `json:"entries"`
}

// sortedRules orders a role's rules, which the store returns in no set order.
func sortedRules(rr rbac.RuleSet) rbac.RuleSet {
	out := slices.Clone(rr)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Resource != out[j].Resource {
			return out[i].Resource < out[j].Resource
		}
		if out[i].Operation != out[j].Operation {
			return out[i].Operation < out[j].Operation
		}
		return out[i].Access < out[j].Access
	})
	return out
}
