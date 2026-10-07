// Package customapp resolves what a custom application's page declares.
//
// It sits beside the callers rather than in system/service: resolving reaches
// compose, and system/service cannot — the two services would import each
// other. The service checks the result is resolved, so a caller that skips
// this is refused rather than storing a declaration no viewer can follow.
package customapp

import (
	"context"
	"strconv"

	autoTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"

	cmpService "github.com/crusttech/human/server/compose/service"
	cmpTypes "github.com/crusttech/human/server/compose/types"
	sysService "github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

// Resolve fills in the IDs for the namespace slug and module handles a
// declaration names, as the caller: what it names is checked while whoever is
// storing the page can still correct it, and every viewer afterwards reads by
// ID, which asks nothing of them beyond the data itself.
func Resolve(ctx context.Context, meta *types.ApplicationSourceMeta) error {
	if meta == nil {
		return nil
	}

	meta.NamespaceID = 0
	meta.ModuleIDs = nil

	if meta.Namespace == "" {
		return nil
	}

	ns, err := findNamespace(ctx, meta.Namespace)
	if err != nil || ns == nil {
		return sysService.ApplicationErrUnknownNamespace()
	}
	meta.NamespaceID = ns.ID
	meta.Namespace = ns.Slug

	meta.ModuleIDs = make(map[string]string, len(meta.Modules))
	for _, handle := range meta.Modules {
		mod, err := cmpService.DefaultModule.FindByHandle(ctx, ns.ID, handle)
		if err != nil || mod == nil {
			return sysService.ApplicationErrUnknownModule()
		}
		meta.ModuleIDs[handle] = strconv.FormatUint(mod.ID, 10)
	}

	return checkRunnables(ctx, ns.ProjectID, meta)
}

// checkRunnables refuses an automation or chatbot the declaration names that
// is not one of the namespace's project — outside any project, one outside a
// project. A handle is unique within a project only, and the bridge runs the
// one in the app's own project; a name that matches nothing there would fail
// in front of a viewer.
func checkRunnables(ctx context.Context, projectID uint64, meta *types.ApplicationSourceMeta) error {
	s := sysService.DefaultStore
	if s == nil {
		return nil
	}

	for _, handle := range meta.Automations {
		taqs, _, err := store.SearchAutomationNgAutomations(ctx, s, autoTypes.NgAutomationFilter{Handle: handle, Disabled: filter.StateInclusive})
		if err != nil {
			return err
		}
		wfs, _, err := store.SearchAutomationWorkflows(ctx, s, autoTypes.WorkflowFilter{Handle: handle, Disabled: filter.StateInclusive})
		if err != nil {
			return err
		}
		found := false
		for _, t := range taqs {
			found = found || t.ProjectID == projectID
		}
		for _, w := range wfs {
			found = found || w.ProjectID == projectID
		}
		if !found {
			return sysService.ApplicationErrUnknownAutomation()
		}
	}

	for _, handle := range meta.Chatbots {
		bots, _, err := store.SearchChatbots(ctx, s, types.ChatbotFilter{Handle: handle})
		if err != nil {
			return err
		}
		found := false
		for _, b := range bots {
			found = found || b.ProjectID == projectID
		}
		if !found {
			return sysService.ApplicationErrUnknownChatbot()
		}
	}

	return nil
}

// findNamespace takes a slug, or an ID as the project tools pass it.
func findNamespace(ctx context.Context, ref string) (*cmpTypes.Namespace, error) {
	if id, err := strconv.ParseUint(ref, 10, 64); err == nil && id > 0 {
		return cmpService.DefaultNamespace.FindByID(ctx, id)
	}
	return cmpService.DefaultNamespace.FindByHandle(ctx, ref)
}

// UnknownModules lists the module handles the namespace does not have, or that
// the caller may not read.
func UnknownModules(ctx context.Context, namespaceID uint64, handles []string) []string {
	var out []string
	for _, handle := range handles {
		if mod, err := cmpService.DefaultModule.FindByHandle(ctx, namespaceID, handle); err != nil || mod == nil {
			out = append(out, handle)
		}
	}
	return out
}
