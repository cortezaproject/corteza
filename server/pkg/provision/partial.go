package provision

import (
	"context"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

type (
	uConfigFn func(context.Context, store.Storer, *zap.Logger) bool
	uConfig   struct {
		dir string
		fn  uConfigFn
	}
)

// provisionPartialBase check for roles and permissions
//
// It checks if there are any roles and any RBAC rules. If there are, we assume
// the provision for the base dir was already done.
//
// The "already done" test is per-install, not per-file-version, so a base
// config that gains grants for a NEW resource type would never reach an
// existing database. That is how projects shipped without a single
// corteza::system:project rule anywhere: the whole feature was usable only by
// super-admin, which bypasses RBAC entirely. Hence the per-resource-type probe
// below: it fires once on an install that predates the resource type, then
// never again.
func provisionPartialBase(ctx context.Context, s store.Storer, log *zap.Logger) bool {
	rr, _, err := store.SearchRoles(ctx, s, types.RoleFilter{Deleted: filter.StateInclusive})
	if err != nil {
		log.Warn("could not make a partial import of base: roles", zap.Error(err))
		return false
	}
	if len(rr) == 0 {
		return true
	}

	pp, _, err := store.SearchRbacRules(ctx, s, rbac.RuleFilter{})
	if err != nil {
		log.Warn("could not make a partial import of base: permissions", zap.Error(err))
		return false
	}
	if len(pp) == 0 {
		return true
	}

	return baseMarkerMissing(rr, pp, log)
}

// baseMarker is a grant the base config makes to one of its own roles, chosen
// so that its absence dates the install.
//
// It is scoped to the role on purpose. "Does any rule of this shape exist" is
// satisfied by any ad-hoc role a deployment happens to have made — a probe
// role carrying one user-group rule was enough to convince this check that an
// install had permissions it had never been given — and then the re-import it
// is supposed to trigger never happens.
type baseMarker struct {
	what      string
	role      string
	resource  string
	operation string
	// anyAccess: a rule that denies the operation holds the marker too
	anyAccess bool
}

// Deliberately a named few of the grants the base config makes rather than all
// of them: a re-import restates the whole file, so a deployment that has
// removed one of the base grants would get it back. Once per newly-introduced
// model is a defensible price for the feature being reachable at all; once per
// anything would not be.
//
// Adding a grant to the base config means adding a row here, or it reaches new
// installs only.
var baseMarkers = []baseMarker{
	// The whole project feature shipped without a single rule, so it was usable
	// only by super-admin, which bypasses RBAC entirely.
	{"project permissions", "admin", "corteza::system:project/*", "read", false},
	// Applications predate webapp access control, so every install already holds
	// `read` — `access` is the operation that dates this one.
	{"webapp access permissions", "admin", "corteza::system:application/*", "access", false},
	// User groups, connections and data sources have admin screens that were
	// never granted to the role those screens belong to.
	{"connection permissions", "admin", "corteza::system/", "connections.search", false},
	// Labels and Corredor scripts were listed by endpoints that checked nothing
	// at all, so no rule for them existed anywhere.
	{"label permissions", "admin", "corteza::system/", "labels.search", false},
	// Page layouts and TAQs shipped their screens without the operations those
	// screens run on, and the compose half of the legacy everyone-may-read
	// baseline is revoked by the same re-import.
	{"page layout permissions", "admin", "corteza::compose:page/*/*", "page-layout.create", false},
	// A project's members reached it only when somebody also made them admin.
	{"project member access", "project-member", "corteza::system:user/*", "name.unmask", false},
	// Builders could not put sample data in the draft they were building.
	{"project builder sample data", "project-builder", "corteza::compose:record/*/*/*", "update", false},
	// Builders could not read the runs of the workflows they had built.
	{"project builder workflow runs", "project-builder", "corteza::automation:workflow/*", "sessions.manage", false},
	// Builders could not stop the runs of the TAQs they had built.
	{"project builder TAQ runs", "project-builder", "corteza::automation:ng-automation/*", "executions.manage", false},
	// Builders could not make the configured connections of their draft.
	{"project builder connections", "project-builder", "corteza::system:configured-connection/*", "update", false},
	// Policies and Risk and Setup › members were editable in a role's matrix
	// but by nobody below an organisation admin.
	{"project context editor", "project-context-editor", "corteza::system:project-policy/*", "update", false},
	{"project setup editor", "project-setup-editor", "corteza::system:project/*", "members.manage", false},
	// Govern › AI Systems was editable in a role's matrix but by nobody below
	// an organisation admin.
	{"AI system section editor", "project-context-editor", "corteza::system:project-ai-system/*", "resources.manage", false},
	// The knowledge register shipped after the grants
	// above were marked.
	{"knowledge register section editor", "project-context-editor", "corteza::system:project-knowledge-register/*", "update", false},
	// Govern › DPIA shipped after the grants above were marked.
	{"DPIA section editor", "project-context-editor", "corteza::system:project-dpia/*", "update", false},
	// Govern › Runtime Enforcement shipped after the grants above were marked.
	{"runtime enforcement section editor", "project-context-editor", "corteza::system:project-runtime-enforcement/*", "update", false},
	// Govern › Monitoring Rules shipped after the grants above were marked.
	{"monitoring rule section editor", "project-context-editor", "corteza::system:project-monitoring-rule/*", "update", false},
	// Manage requests shipped after the grants above were marked.
	{"Manage request section editor", "project-context-editor", "corteza::system:project-request/*", "update", false},
	// Build › Auth clients shipped after the grants above were marked.
	{"auth client section editor", "project-context-editor", "corteza::system:auth-client/*", "update", false},
	// Build › External Forms shipped after the grants above were marked.
	{"external form builder", "project-builder", "corteza::system:project-external-form/*", "update", false},
	// Build › Progressive web apps shipped after the grants above were marked.
	{"progressive web app builder", "project-builder", "corteza::system:project-pwa/*", "update", false},
	// Setup › Content Delivery Networks shipped after the grants above were marked.
	{"content delivery network section editor", "project-context-editor", "corteza::system:project-cdn/*", "update", false},
	// Comply submissions shipped after the grants above were marked.
	{"Comply submission section editor", "project-context-editor", "corteza::system:project-submission/*", "update", false},
	// Messaging's permissions came after the grants above were marked; a
	// deployment that denies reading has seen them.
	{"Messaging permissions", "authenticated", "corteza::system/", "messaging-messages.read", true},
	// Exports took read or update until each kind had an export operation.
	// An older install already holds the module, page and chart export of an
	// earlier baseline, so records.export dates this one.
	{"export permissions", "admin", "corteza::compose:module/*/*", "records.export", false},
	// Imports took create or update until each kind had an import operation.
	{"import permissions", "admin", "corteza::compose:module/*/*", "records.import", false},
	// Database import connections took the data source operations until they
	// had their own.
	{"database import permissions", "admin", "corteza::system:dml-connection/*", "import", false},
	// Acting as a person and managing their sign-in links were granted to no
	// role, so only super-admin could set a run-as user.
	{"user impersonation and credential permissions", "admin", "corteza::system:user/*", "impersonate", false},
}

// baseMarkerMissing reports whether the base config should be re-imported,
// which it should exactly when one of its markers is not already granted.
func baseMarkerMissing(rr types.RoleSet, pp rbac.RuleSet, log *zap.Logger) bool {
	// allowed holds the rules that allow, ruled every rule that allows or denies
	allowed := make(map[baseMarker]bool, len(pp))
	ruled := make(map[baseMarker]bool, len(pp))

	for _, r := range pp {
		if r.Access != rbac.Allow && r.Access != rbac.Deny {
			continue
		}

		role := rr.FindByID(r.RoleID)
		if role == nil {
			continue
		}

		key := baseMarker{role: role.Handle, resource: r.Resource, operation: r.Operation}
		ruled[key] = true
		if r.Access == rbac.Allow {
			allowed[key] = true
		}
	}

	for _, m := range baseMarkers {
		probe := baseMarker{role: m.role, resource: m.resource, operation: m.operation}
		if allowed[probe] || (m.anyAccess && ruled[probe]) {
			continue
		}

		log.Info("base config carries "+m.what+" this install has never seen; re-importing it",
			zap.String("role", m.role),
			zap.String("resource", m.resource),
			zap.String("operation", m.operation))

		return true
	}

	return false
}

// provisionPartialTemplates reports whether the system templates should be
// imported: into a store with none at all, or one missing a template the
// config added after the install was made. The import skips every template
// already there, edited or deleted, so it only ever adds the missing ones.
func provisionPartialTemplates(ctx context.Context, s store.Storer, log *zap.Logger) bool {
	set, _, err := store.SearchTemplates(ctx, s, types.TemplateFilter{Deleted: filter.StateInclusive})
	if err != nil {
		log.Warn("could not make a partial import of templates", zap.Error(err))
		return true
	}

	return len(set) == 0 || templateMarkerMissing(set, log)
}

// Handles of system templates added to 002_templates after installs existed.
// Adding a template there means adding its handle here, or it reaches new
// installs only.
var templateMarkers = []string{
	"notification_mention_subject",
	"notification_mention_content",
	"email_body",
	"federation_node_invite_subject",
	"federation_node_invite_content",
}

// templateMarkerMissing reports whether a marker template is not in the set.
func templateMarkerMissing(set types.TemplateSet, log *zap.Logger) bool {
	held := make(map[string]bool, len(set))
	for _, t := range set {
		held[t.Handle] = true
	}

	for _, h := range templateMarkers {
		if !held[h] {
			log.Info("template config carries a template this install has never seen; re-importing it", zap.String("handle", h))
			return true
		}
	}

	return false
}
