package service

import (
	"context"
	"fmt"
	"slices"
	"strconv"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/store"
	systemService "github.com/crusttech/human/server/system/service"
	"github.com/spf13/cast"
)

// checkCustomBlocks holds a Custom block's own HTML to what a custom
// application's page is held to when it is stored: the sandbox must be able to
// run it, what it may change must be among what it reads, and every module it
// names must exist in the page's namespace. What it declares is stored the way
// the sandbox reads it — origins reduced to bare origins, and each module
// handle beside its ID, so a viewer reads by ID and needs no search. A block
// naming an application carries no HTML and is checked when that
// application's page is stored.
//
// On a page of a project, allowed holds the origins its version approves
// (systemService.ProjectAllowedOrigins): a Custom block may declare and load,
// and a Content block load, files only from those, and an IFrame block with a
// fixed address may embed only one of those. Outside a project it is nil and
// nothing is held to it.
func checkCustomBlocks(ctx context.Context, s store.ComposeModules, namespaceID uint64, blocks types.PageBlocks, allowed []string) error {
	for i, b := range blocks {
		if b.Kind == "Content" && allowed != nil {
			if err := systemService.CheckProjectHTML(cast.ToString(b.Options["body"]), allowed); err != nil {
				return fmt.Errorf("block %d (Content): %w", i+1, err)
			}
			continue
		}

		if b.Kind == "IFrame" && allowed != nil {
			if err := systemService.CheckProjectOrigins(systemService.PageOrigins(types.PageBlocks{b}), allowed); err != nil {
				return fmt.Errorf("block %d (IFrame): %w", i+1, err)
			}
			continue
		}

		if b.Kind != "Custom" {
			continue
		}

		fail := func(err error) error { return fmt.Errorf("block %d (Custom): %w", i+1, err) }

		source := cast.ToString(b.Options["source"])
		if cast.ToUint64(b.Options["applicationID"]) > 0 && source == "" {
			continue
		}

		origins, err := systemService.NormalizeSourceOrigins(cast.ToStringSlice(b.Options["origins"]))
		if err != nil {
			return fail(err)
		}

		if err = systemService.CheckApplicationSource(source, origins, systemService.ApplicationSourceMaxSize); err != nil {
			return fail(err)
		}
		if allowed != nil {
			if err = systemService.CheckProjectOrigins(origins, allowed); err != nil {
				return fail(err)
			}
			if err = systemService.CheckProjectHTML(source, allowed); err != nil {
				return fail(err)
			}
		}
		if err = systemService.CheckApplicationLinks(source, cast.ToBool(b.Options["links"])); err != nil {
			return fail(err)
		}

		modules := cast.ToStringSlice(b.Options["modules"])
		for _, w := range cast.ToStringSlice(b.Options["writes"]) {
			if !slices.Contains(modules, w) {
				return fail(fmt.Errorf("it may change module %q but does not read it; add it to modules too", w))
			}
		}
		for _, d := range cast.ToStringSlice(b.Options["deletes"]) {
			if !slices.Contains(modules, d) {
				return fail(fmt.Errorf("it may delete from module %q but does not read it; add it to modules too", d))
			}
		}

		for _, key := range []string{"askWrites", "askDeletes", "askAutomations"} {
			if !slices.Contains(systemService.ApplicationAskModes, cast.ToString(b.Options[key])) {
				return fail(fmt.Errorf("%s must be once, always or never", key))
			}
		}
		if !slices.Contains(systemService.ApplicationLinkAskModes, cast.ToString(b.Options["askLinks"])) {
			return fail(fmt.Errorf("askLinks must be always or never"))
		}

		moduleIDs := make(map[string]string, len(modules))
		for _, handle := range modules {
			mod, err := store.LookupComposeModuleByNamespaceIDHandle(ctx, s, namespaceID, handle)
			if err != nil || mod == nil || mod.DeletedAt != nil {
				return fail(fmt.Errorf("there is no module %q in this page's namespace", handle))
			}
			moduleIDs[handle] = strconv.FormatUint(mod.ID, 10)
		}

		if b.Options != nil {
			b.Options["origins"] = origins
			b.Options["moduleIDs"] = moduleIDs
		}
	}

	return nil
}

// projectOrigins is what a page of namespace ns may load files from: the
// origins its project version approves, or nil outside a project.
func projectOrigins(ctx context.Context, s store.Storer, ns *types.Namespace) ([]string, error) {
	if ns == nil || ns.ProjectID == 0 {
		return nil, nil
	}
	return systemService.ProjectAllowedOrigins(ctx, s, ns.ProjectID)
}
