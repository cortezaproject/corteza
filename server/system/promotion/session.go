// Package promotion moves a release between instances: the import sessions an
// upload or a fetched export link opens, their plan and apply, and the export
// links another instance fetches. The REST API and the site-promotion MCP
// tools both call it, as the caller.
package promotion

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	automationEnvoy "github.com/crusttech/human/server/automation/envoy"
	automationService "github.com/crusttech/human/server/automation/service"
	composeService "github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/commands"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

type (
	// Session is what is to be imported, kept until it is applied or
	// discarded, for whoever opened it
	Session struct {
		ID       uint64
		Name     string
		Manifest bundle.Manifest

		userID  uint64
		dir     string
		path    string
		created time.Time
	}

	// Choices are those of a plan or an apply
	Choices struct {
		OnExisting      string
		Prune           bool
		AllowUnresolved bool
		Diff            bool

		// NameMatches are plan line refs, = and update or skip
		NameMatches []string
		// LLMProviders are package refs, = and a provider's handle or ID
		LLMProviders []string
	}

	// Plan is what applying a session would do
	Plan struct {
		// Resources names the resources the import holds; empty when it
		// holds only projects
		Resources string                `json:"resources"`
		Items     []commands.ImportItem `json:"items"`
		// Refusals is everything that stops the import; empty when it can run
		Refusals []string `json:"refusals"`
		// Leftovers is what the updated namespaces hold beyond the import;
		// LeftoversCompared is false for an import of chosen resources, which
		// is compared only in the namespaces LeftoversComparedIn names, those
		// chosen whole, and can prune only there
		Leftovers           []string `json:"leftovers"`
		LeftoversCompared   bool     `json:"leftoversCompared"`
		LeftoversComparedIn []string `json:"leftoversComparedIn"`
		// Requires and UsedBy are those of the parts holding chosen resources
		Requires []bundle.Item `json:"requires"`
		UsedBy   []bundle.Item `json:"usedBy"`
	}

	// Result is what applying a session wrote
	Result struct {
		Resources string                `json:"resources"`
		Items     []commands.ImportItem `json:"items"`
		Leftovers []string              `json:"leftovers"`
		// LeftoversCompared and LeftoversComparedIn are as for a Plan
		LeftoversCompared   bool                            `json:"leftoversCompared"`
		LeftoversComparedIn []string                        `json:"leftoversComparedIn"`
		Pruned              bool                            `json:"pruned"`
		Installed           []*service.ProjectPackageResult `json:"installed"`
	}

	// callerPromoter plans and installs project packages as the caller
	callerPromoter struct{}
)

// sessionTTL is how long an upload waits to be planned and applied
const sessionTTL = time.Hour

var (
	sessions    = map[uint64]*Session{}
	sessionLock sync.Mutex

	// what an import may be, by its extension
	importExts = map[string]bool{".zip": true, ".json": true, ".yaml": true, ".yml": true}
)

// Importable tells a file name an import can read
func Importable(name string) bool {
	return importExts[strings.ToLower(filepath.Ext(name))]
}

// Open keeps what is to be imported under its name and opens a session on it
func Open(ctx context.Context, name string, src io.Reader) (*Session, error) {
	ext := strings.ToLower(filepath.Ext(name))
	if !importExts[ext] {
		return nil, errors.InvalidData("an import is a .zip, .json or .yaml file")
	}
	if err := mayImport(ctx); err != nil {
		return nil, err
	}

	dir, err := os.MkdirTemp("", "human-import-session-")
	if err != nil {
		return nil, err
	}
	ses := &Session{
		ID:      id.Next(),
		Name:    filepath.Base(name),
		userID:  auth.GetIdentityFromContext(ctx).Identity(),
		dir:     dir,
		path:    filepath.Join(dir, "upload"+ext),
		created: time.Now(),
	}

	dst, err := os.OpenFile(ses.path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err == nil {
		_, err = io.Copy(dst, src)
		if cerr := dst.Close(); err == nil {
			err = cerr
		}
	}
	if err != nil {
		ses.discard()
		return nil, err
	}

	ex, err := commands.OpenImport(ses.path)
	if err != nil {
		ses.discard()
		return nil, errors.InvalidData("%s: %s", ses.Name, strings.ReplaceAll(err.Error(), ses.path, ses.Name))
	}
	ses.Manifest = ex.Manifest()
	ex.Close()

	sessionLock.Lock()
	for k, old := range sessions {
		if time.Since(old.created) > sessionTTL {
			old.discard()
			delete(sessions, k)
		}
	}
	sessions[ses.ID] = ses
	sessionLock.Unlock()
	return ses, nil
}

// SessionOf is the caller's own session
func SessionOf(ctx context.Context, sessionID uint64) (*Session, error) {
	sessionLock.Lock()
	defer sessionLock.Unlock()
	ses := sessions[sessionID]
	if ses == nil || ses.userID != auth.GetIdentityFromContext(ctx).Identity() || time.Since(ses.created) > sessionTTL {
		return nil, errors.NotFound("import session not found; upload the file again")
	}
	return ses, nil
}

// Plan reports what applying the session would do, and writes nothing
func (ses *Session) Plan(ctx context.Context, c Choices) (*Plan, error) {
	opt, err := importOptions(ctx, c)
	if err != nil {
		return nil, err
	}
	ex, err := commands.OpenImport(ses.path)
	if err != nil {
		return nil, err
	}
	defer ex.Close()

	plan, err := ex.Plan(ctx, service.DefaultStore, dal.Service(), envoyx.Global(), callerPromoter{}, opt)
	if err != nil {
		return nil, err
	}

	out := &Plan{
		Resources: strings.ReplaceAll(plan.Label, ses.path, ses.Name),
		Items:     plan.Items(),
		Refusals:  plan.Refusals(),
		Leftovers: []string{},
		Requires:  []bundle.Item{},
		UsedBy:    []bundle.Item{},
	}
	for i := range out.Refusals {
		out.Refusals[i] = ses.Worded(out.Refusals[i])
	}
	if out.Items == nil {
		out.Items = []commands.ImportItem{}
	}
	if out.Refusals == nil {
		out.Refusals = []string{}
	}
	for _, l := range plan.File.Leftovers {
		out.Leftovers = append(out.Leftovers, l.Label())
	}
	out.LeftoversCompared, out.LeftoversComparedIn = leftoversCompared(plan.Manifest)
	for _, p := range plan.Manifest.PartsOf(bundle.PartResources) {
		if p.Partial {
			out.Requires = append(out.Requires, p.Requires...)
			out.UsedBy = append(out.UsedBy, p.UsedBy...)
		}
	}
	return out, nil
}

// Apply runs the session: everything is checked first and nothing is written
// when anything refuses. An applied session is closed.
func (ses *Session) Apply(ctx context.Context, c Choices) (*Result, error) {
	opt, err := importOptions(ctx, c)
	if err != nil {
		return nil, err
	}
	ex, err := commands.OpenImport(ses.path)
	if err != nil {
		return nil, err
	}
	defer ex.Close()

	res, err := ex.Run(ctx, service.DefaultStore, dal.Service(), envoyx.Global(), callerPromoter{}, opt)
	if err != nil {
		return nil, errors.InvalidData("%s", ses.Worded(err.Error()))
	}

	syncImportedAutomations(ctx, res.File)
	ses.Close()

	out := &Result{
		Resources: strings.ReplaceAll(res.Label, ses.path, ses.Name),
		Items:     res.File.Items,
		Leftovers: []string{},
		Pruned:    res.File.Pruned,
		Installed: res.Installed,
	}
	out.LeftoversCompared, out.LeftoversComparedIn = leftoversCompared(res.Manifest)
	if out.Items == nil {
		out.Items = []commands.ImportItem{}
	}
	if out.Installed == nil {
		out.Installed = []*service.ProjectPackageResult{}
	}
	for _, l := range res.File.Leftovers {
		out.Leftovers = append(out.Leftovers, l.Label())
	}
	return out, nil
}

// leftoversCompared tells whether an import is compared for what every
// namespace it updates holds beyond it; when it is not, in names the
// namespaces it is compared in: those chosen whole
func leftoversCompared(m bundle.Manifest) (all bool, in []string) {
	within := commands.LeftoversWithin(m)
	in = []string{}
	for ns := range within {
		in = append(in, ns)
	}
	sort.Strings(in)
	return within == nil, in
}

// mayImport refuses a caller who may import nothing at all; what a session
// holds is judged item by item when it is planned and applied
func mayImport(ctx context.Context) error {
	may, err := composeService.DefaultNamespace.MayImport(ctx)
	if err != nil {
		return err
	}
	if !may {
		return errors.Unauthorized("you may not import anything: importing takes the import permission of what the file carries")
	}
	return nil
}

// Close ends the session and deletes what it kept
func (ses *Session) Close() {
	sessionLock.Lock()
	delete(sessions, ses.ID)
	sessionLock.Unlock()
	ses.discard()
}

// Worded is a refusal as a caller reads it: the upload by its own name, and
// without the hints meant for the command line
func (ses *Session) Worded(msg string) string {
	msg = strings.ReplaceAll(msg, ses.path, ses.Name)
	msg = strings.ReplaceAll(msg, commands.NameMatchHint, "")
	msg = strings.ReplaceAll(msg, commands.PartialPruneHint, ", so it cannot prune: apply it without pruning, or export the namespace whole or the whole instance")
	return strings.ReplaceAll(msg, commands.UnresolvedHint, "")
}

func (ses *Session) discard() {
	_ = os.RemoveAll(ses.dir)
}

// importOptions are the choices of a plan or an apply, with the caller's rights
// held on every resource
func importOptions(ctx context.Context, c Choices) (commands.InstanceImportOptions, error) {
	opt := commands.InstanceImportOptions{
		OnExisting:      c.OnExisting,
		Prune:           c.Prune,
		AllowUnresolved: c.AllowUnresolved,
		Diff:            c.Diff,
		Authorize:       composeService.DefaultNamespace.AuthorizeImport,
		NameMatches:     make(map[string]string, len(c.NameMatches)),
		LLMProviders:    make(map[uint64]uint64, len(c.LLMProviders)),
	}
	// each is a plan line's ref, = and the answer
	for _, m := range c.NameMatches {
		if i := strings.LastIndex(m, "="); i > 0 {
			opt.NameMatches[m[:i]] = m[i+1:]
		}
	}
	// each is a package's ref, = and a provider of this instance
	for _, p := range c.LLMProviders {
		ref, here, _ := strings.Cut(p, "=")
		r, err := strconv.ParseUint(strings.TrimPrefix(strings.TrimSpace(ref), "llmProvider:"), 10, 64)
		if err != nil || here == "" {
			return opt, errors.InvalidData("%q names no stand-in: write it as the package's ref, = and a provider's handle or ID", p)
		}
		lp, err := llmProviderHere(ctx, strings.TrimSpace(here))
		if err != nil {
			return opt, err
		}
		opt.LLMProviders[r] = lp.ID
	}
	return opt, nil
}

// llmProviderHere is an active provider of this instance outside projects,
// by its ID or handle
func llmProviderHere(ctx context.Context, ref string) (lp *types.LlmProvider, err error) {
	if n, e := strconv.ParseUint(ref, 10, 64); e == nil {
		lp, err = store.LookupLlmProviderByID(ctx, service.DefaultStore, n)
	} else {
		lp, err = store.LookupLlmProviderByHandle(ctx, service.DefaultStore, ref)
	}
	if errors.IsNotFound(err) || (err == nil && (lp.DeletedAt != nil || lp.ProjectID != 0)) {
		return nil, errors.InvalidData("no LLM provider %q here to stand in", ref)
	}
	return lp, err
}

func (callerPromoter) PlanPromotion(ctx context.Context, in service.ProjectPackageInstall) (*service.PackagePromotion, error) {
	// a project this instance does not have is one the caller creates
	if h := in.Package.Source.Handle; h != "" && !service.DefaultAccessControl.CanCreateProject(ctx) {
		if _, err := store.LookupProjectByHandle(ctx, service.DefaultStore, h); errors.IsNotFound(err) {
			return &service.PackagePromotion{Handle: h, Name: in.Package.Name, Refusal: "not allowed to create projects"}, nil
		} else if err != nil {
			return nil, err
		}
	}
	return service.DefaultProject.PlanPromotion(ctx, in)
}

func (callerPromoter) Promote(ctx context.Context, in service.ProjectPackageInstall) (*service.ProjectPackageResult, error) {
	return service.DefaultProject.Promote(ctx, in)
}

// syncImportedAutomations puts the workflows and TAQs an import wrote on the
// running server, so their triggers fire as the store now holds them. A
// failure is logged: the import it follows is already written.
func syncImportedAutomations(ctx context.Context, rep commands.ImportReport) {
	var wfs, taqs []uint64
	for _, set := range [][]automationEnvoy.WorkflowImportItem{rep.Workflows.Created, rep.Workflows.Updated, rep.Workflows.Copied} {
		for _, w := range set {
			if w.WorkflowID != 0 {
				wfs = append(wfs, w.WorkflowID)
			}
		}
	}
	for _, t := range rep.TAQs {
		if t.ID != 0 && t.Action != "skip" {
			taqs = append(taqs, t.ID)
		}
	}

	warn := func(kind string, err error) {
		if err != nil && service.DefaultLogger != nil {
			service.DefaultLogger.Warn("could not register imported automations", zap.String("kind", kind), zap.Error(err))
		}
	}
	if svc := automationService.DefaultWorkflow; svc != nil {
		warn("workflow", svc.SyncWorkflows(ctx, wfs...))
	}
	if svc := automationService.DefaultNgAutomation; svc != nil {
		warn("taq", svc.SyncAutomations(ctx, taqs...))
	}
}
