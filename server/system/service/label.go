package service

import (
	"context"
	"strconv"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/store"
	systemTypes "github.com/crusttech/human/server/system/types"
)

type (
	labelSvc struct {
		store store.Storer
		ac    labelAccessController
	}

	labelAccessController interface {
		CanManageSettings(context.Context) bool
		CanDeleteLabelDefinition(context.Context, *systemTypes.LabelDefinition) bool
	}
	LabelService interface {
		List(ctx context.Context, filter types.LabelFilter) (types.LabelSet, types.LabelFilter, error)
		Delete(ctx context.Context, name, kind string) error
	}
)

func Label() LabelService {
	return &labelSvc{
		store: DefaultStore,
		ac:    DefaultAccessControl,
	}
}

func (svc labelSvc) List(ctx context.Context, f types.LabelFilter) (set types.LabelSet, outF types.LabelFilter, err error) {
	set, outF, err = store.SearchLabels(ctx, svc.store, f)
	if err != nil {
		return nil, outF, err
	}

	set, err = svc.filterActiveResources(ctx, set)
	return set, outF, err
}

// Delete removes every label entry with the given name, optionally restricted
// to a single resource kind. It takes what Admin › Labels takes to delete the
// label: delete on every label definition with that key, or managing settings
// for a name no definition describes
func (svc labelSvc) Delete(ctx context.Context, name, kind string) error {
	if name == "" {
		return nil
	}

	if err := svc.canDelete(ctx, name); err != nil {
		return err
	}

	set, _, err := store.SearchLabels(ctx, svc.store, types.LabelFilter{Name: name, Kind: kind})
	if err != nil {
		return err
	}
	if len(set) == 0 {
		return nil
	}

	return store.DeleteLabel(ctx, svc.store, set...)
}

// filterActiveResources removes label entries whose resource has been deleted.
// Unknown kinds are passed through unchanged.
func (svc labelSvc) filterActiveResources(ctx context.Context, set types.LabelSet) (types.LabelSet, error) {
	// Group resource IDs by kind
	kindIDs := make(map[string][]uint64)
	for _, l := range set {
		kindIDs[l.Kind] = append(kindIDs[l.Kind], l.ResourceID)
	}

	// Resolve active IDs per kind
	active := make(map[string]map[uint64]bool, len(kindIDs))
	for kind, ids := range kindIDs {
		m, err := svc.activeIDsForKind(ctx, kind, ids)
		if err != nil {
			return nil, err
		}
		active[kind] = m
	}

	// Keep only labels whose resource is active
	out := set[:0]
	for _, l := range set {
		if active[l.Kind][l.ResourceID] {
			out = append(out, l)
		}
	}
	return out, nil
}

func uint64sToStrings(ids []uint64) []string {
	ss := make([]string, len(ids))
	for i, id := range ids {
		ss[i] = strconv.FormatUint(id, 10)
	}
	return ss
}

func (svc labelSvc) activeIDsForKind(ctx context.Context, kind string, ids []uint64) (map[uint64]bool, error) {
	result := make(map[uint64]bool, len(ids))
	strIDs := uint64sToStrings(ids)

	switch kind {
	case "agent":
		rr, _, err := store.SearchAgents(ctx, svc.store, systemTypes.AgentFilter{
			AgentID: strIDs,
			Deleted: filter.StateExcluded,
		})
		if err != nil {
			return nil, err
		}
		for _, r := range rr {
			result[r.ID] = true
		}

	case "executable":
		rr, _, err := store.SearchAutomationNgAutomations(ctx, svc.store, automationTypes.NgAutomationFilter{
			AutomationID: strIDs,
			Deleted:      filter.StateExcluded,
			Disabled:     filter.StateInclusive,
		})
		if err != nil {
			return nil, err
		}
		for _, r := range rr {
			result[r.ID] = true
		}

	case "compose:namespace":
		rr, _, err := store.SearchComposeNamespaces(ctx, svc.store, composeTypes.NamespaceFilter{
			NamespaceID: strIDs,
			Deleted:     filter.StateExcluded,
		})
		if err != nil {
			return nil, err
		}
		for _, r := range rr {
			result[r.ID] = true
		}

	case "compose:module":
		rr, _, err := store.SearchComposeModules(ctx, svc.store, composeTypes.ModuleFilter{ModuleID: strIDs, Deleted: filter.StateExcluded})
		if err != nil {
			return nil, err
		}
		for _, r := range rr {
			result[r.ID] = true
		}

	case "compose:page":
		rr, _, err := store.SearchComposePages(ctx, svc.store, composeTypes.PageFilter{PageID: strIDs, Deleted: filter.StateExcluded})
		if err != nil {
			return nil, err
		}
		for _, r := range rr {
			result[r.ID] = true
		}

	case "compose:chart":
		rr, _, err := store.SearchComposeCharts(ctx, svc.store, composeTypes.ChartFilter{ChartID: strIDs, Deleted: filter.StateExcluded})
		if err != nil {
			return nil, err
		}
		for _, r := range rr {
			result[r.ID] = true
		}

	case "workflow":
		rr, _, err := store.SearchAutomationWorkflows(ctx, svc.store, automationTypes.WorkflowFilter{WorkflowID: strIDs, Deleted: filter.StateExcluded, Disabled: filter.StateInclusive})
		if err != nil {
			return nil, err
		}
		for _, r := range rr {
			result[r.ID] = true
		}

	case "chatbot":
		rr, _, err := store.SearchChatbots(ctx, svc.store, systemTypes.ChatbotFilter{ChatbotID: strIDs, Deleted: filter.StateExcluded})
		if err != nil {
			return nil, err
		}
		for _, r := range rr {
			result[r.ID] = true
		}

	case "knowledgeBase":
		rr, _, err := store.SearchKnowledgeBases(ctx, svc.store, systemTypes.KnowledgeBaseFilter{KnowledgeBaseID: ids, Deleted: filter.StateExcluded})
		if err != nil {
			return nil, err
		}
		for _, r := range rr {
			result[r.ID] = true
		}

	case "project":
		rr, _, err := store.SearchProjects(ctx, svc.store, systemTypes.ProjectFilter{ProjectID: strIDs, Deleted: filter.StateExcluded})
		if err != nil {
			return nil, err
		}
		for _, r := range rr {
			result[r.ID] = true
		}

	case "role":
		rr, _, err := store.SearchRoles(ctx, svc.store, systemTypes.RoleFilter{RoleID: strIDs, Deleted: filter.StateExcluded, Archived: filter.StateInclusive})
		if err != nil {
			return nil, err
		}
		for _, r := range rr {
			result[r.ID] = true
		}

	case "userGroup":
		rr, _, err := store.SearchUserGroups(ctx, svc.store, systemTypes.UserGroupFilter{UserGroupID: strIDs, Deleted: filter.StateExcluded})
		if err != nil {
			return nil, err
		}
		for _, r := range rr {
			result[r.ID] = true
		}

	case "template":
		rr, _, err := store.SearchTemplates(ctx, svc.store, systemTypes.TemplateFilter{TemplateID: strIDs, Deleted: filter.StateExcluded})
		if err != nil {
			return nil, err
		}
		for _, r := range rr {
			result[r.ID] = true
		}

	case "user":
		rr, _, err := store.SearchUsers(ctx, svc.store, systemTypes.UserFilter{UserID: strIDs, Deleted: filter.StateExcluded, Suspended: filter.StateInclusive})
		if err != nil {
			return nil, err
		}
		for _, r := range rr {
			result[r.ID] = true
		}

	default:
		// Unknown kind — don't filter, include all
		for _, id := range ids {
			result[id] = true
		}
	}

	return result, nil
}

func (svc labelSvc) canDelete(ctx context.Context, name string) error {
	refused := errors.Unauthorized("not allowed to delete this label: it takes delete on its label definition in Admin › Labels")

	dd, _, err := store.SearchLabelDefinitions(ctx, svc.store, systemTypes.LabelDefinitionFilter{Key: []string{name}})
	if err != nil {
		return err
	}

	if len(dd) == 0 {
		if !svc.ac.CanManageSettings(ctx) {
			return refused
		}
		return nil
	}

	for _, d := range dd {
		if !svc.ac.CanDeleteLabelDefinition(ctx, d) {
			return refused
		}
	}

	return nil
}
