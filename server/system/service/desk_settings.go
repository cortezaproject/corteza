package service

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/llm"
	"github.com/crusttech/human/server/system/types"

	a "github.com/crusttech/human/server/pkg/auth"
)

// deskChangeLogMax is how many saves the desk's change log keeps.
const deskChangeLogMax = 500

// reviewMonth is a queue's next review as it is stored: "2026-12".
var reviewMonth = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)

type (
	deskSettings struct {
		store    store.Storer
		settings interface {
			BulkSet(context.Context, types.SettingValueSet) error
		}
		ac interface {
			CanManageSettings(context.Context) bool
		}
		current func() *types.AppSettings
	}

	// DeskSettingsUpdate is a save of the Service Desk settings: the whole of
	// each part and why it changes.
	DeskSettingsUpdate struct {
		SLA    types.DeskSLASettings
		Queues map[string]types.DeskQueueSettings
		// The triage advisor's; nil keeps them.
		Advisor *types.DeskAdvisorSettings
		// The approval decision targets; nil keeps them.
		Approvals *types.DeskApprovalSettings
		Intake    *types.DeskIntakeSettings
		Reason    string
	}
)

func DeskSettings() *deskSettings {
	return &deskSettings{
		store:    DefaultStore,
		settings: DefaultSettings,
		ac:       DefaultAccessControl,
		current:  func() *types.AppSettings { return CurrentSettings },
	}
}

// Update saves the desk's service levels, queues, triage advisor and approval
// decision targets, logs what changed with who changed it, when and why, and
// moves the warning of every open request when the warning share changed.
// Targets apply to requests raised after.
func (svc *deskSettings) Update(ctx context.Context, upd DeskSettingsUpdate) (*types.DeskChange, error) {
	if !svc.ac.CanManageSettings(ctx) {
		return nil, SettingsErrNotAllowedToManage()
	}
	reason := strings.TrimSpace(upd.Reason)
	if reason == "" {
		return nil, errors.InvalidData("say why the desk settings change")
	}
	if err := checkDeskSLA(upd.SLA); err != nil {
		return nil, err
	}
	if err := svc.checkEscalateTo(ctx, upd.SLA.EscalateTo); err != nil {
		return nil, err
	}
	if err := checkDeskQueues(upd.Queues); err != nil {
		return nil, err
	}

	cur := svc.current().Desk
	advisor := cur.Advisor
	if upd.Advisor != nil {
		advisor = *upd.Advisor
		advisor.Model = strings.TrimSpace(advisor.Model)
		if err := svc.checkAdvisor(ctx, advisor); err != nil {
			return nil, err
		}
	}
	approvals := cur.Approvals
	if upd.Approvals != nil {
		approvals = *upd.Approvals
		if !approvals.Valid() {
			return nil, errors.InvalidData("a normal change is decided in 1, 2, 3, 5 or 10 days and an emergency in 1, 2, 4 or 8 hours")
		}
	}
	intake := cur.Intake
	if upd.Intake != nil {
		intake = normalizeIntake(*upd.Intake)
		if err := svc.checkIntake(ctx, cur.Intake, intake); err != nil {
			return nil, err
		}
	}
	changes := append(deskChanges(cur.SLA, cur.Queues, upd.SLA, upd.Queues), advisorChanges(cur.Advisor, advisor)...)
	changes = append(changes, approvalChanges(cur.Approvals, approvals)...)
	changes = append(changes, intakeChanges(cur.Intake, intake)...)
	if len(changes) == 0 {
		return nil, errors.InvalidData("nothing in the desk settings changed")
	}

	entry := types.DeskChange{At: *now(), By: a.GetIdentityFromContext(ctx).Identity(), Changes: changes, Reason: reason}
	log := append([]types.DeskChange{entry}, cur.ChangeLog...)
	if len(log) > deskChangeLogMax {
		log = log[:deskChangeLogMax]
	}

	vv := types.SettingValueSet{}
	for name, v := range map[string]any{"desk.sla": upd.SLA, "desk.queues": upd.Queues, "desk.advisor": advisor, "desk.approvals": approvals, "desk.intake": intake, "desk.change-log": log} {
		raw, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		vv = append(vv, &types.SettingValue{Name: name, Value: raw})
	}
	if err := svc.settings.BulkSet(ctx, vv); err != nil {
		return nil, err
	}

	if cur.SLA.Warn() != upd.SLA.Warn() {
		if err := svc.rewarn(ctx, upd.SLA); err != nil {
			return nil, err
		}
	}
	return &entry, nil
}

// checkAdvisor refuses a provider that is not an active one agents could run
// on; none named is the default provider.
func (svc *deskSettings) checkAdvisor(ctx context.Context, s types.DeskAdvisorSettings) error {
	if s.ProviderID == "" {
		if s.Model != "" {
			return errors.InvalidData("pick the provider the advisor's model belongs to")
		}
		return nil
	}
	id, err := strconv.ParseUint(s.ProviderID, 10, 64)
	if err != nil {
		return errors.InvalidData("no such LLM provider")
	}
	set, err := llm.ChatProviders(ctx, svc.store)
	if err != nil {
		return err
	}
	if set.FindByID(id) == nil {
		return errors.InvalidData("the triage advisor runs on an active LLM provider")
	}
	return nil
}

// advisorChanges are the triage advisor's settings that changed.
func advisorChanges(o, n types.DeskAdvisorSettings) (cc []types.DeskSettingChange) {
	add := func(field, o, n string) {
		if o != n {
			cc = append(cc, types.DeskSettingChange{Field: field, Old: o, New: n})
		}
	}
	add("advisor.on", fmt.Sprint(o.On), fmt.Sprint(n.On))
	add("advisor.privacy", fmt.Sprint(o.Privacy), fmt.Sprint(n.Privacy))
	add("advisor.providerID", o.ProviderID, n.ProviderID)
	add("advisor.model", o.Model, n.Model)
	return
}

// approvalChanges are the approval decision targets that changed: days for
// a normal change, hours for an emergency.
func approvalChanges(o, n types.DeskApprovalSettings) (cc []types.DeskSettingChange) {
	if o.Normal() != n.Normal() {
		cc = append(cc, types.DeskSettingChange{Field: "approvals.normalDays", Old: fmt.Sprint(o.Normal()), New: fmt.Sprint(n.Normal())})
	}
	if o.Emergency() != n.Emergency() {
		cc = append(cc, types.DeskSettingChange{Field: "approvals.emergencyHours", Old: fmt.Sprint(o.Emergency()), New: fmt.Sprint(n.Emergency())})
	}
	return
}

// normalizeIntake trims each channel's name and gives a new one an ID from it.
func normalizeIntake(in types.DeskIntakeSettings) types.DeskIntakeSettings {
	out := types.DeskIntakeSettings{Channels: make([]types.DeskChannel, 0, len(in.Channels))}
	taken := map[string]bool{}
	for _, c := range in.Channels {
		taken[strings.TrimSpace(c.ID)] = true
	}
	for _, c := range in.Channels {
		c.Name = strings.TrimSpace(c.Name)
		c.ID = strings.TrimSpace(c.ID)
		if c.ID == "" && c.Name != "" {
			c.ID = channelID(c.Name, taken)
			taken[c.ID] = true
		}
		out.Channels = append(out.Channels, c)
	}
	return out
}

// channelID is name in lower case with every run of other characters as one
// underscore ("Microsoft Teams" → "microsoft_teams"), numbered when taken.
func channelID(name string, taken map[string]bool) string {
	var b strings.Builder
	sep := false
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			if sep && b.Len() > 0 {
				b.WriteByte('_')
			}
			b.WriteRune(r)
			sep = false
			continue
		}
		sep = true
	}
	id := b.String()
	if id == "" {
		id = "channel"
	}
	for n, base := 2, id; taken[id]; n++ {
		id = base + "_" + strconv.Itoa(n)
	}
	return id
}

// checkIntake refuses channels without a name or with a name or ID twice, a
// set with none enabled, and the removal of a channel a request was
// received by, so every request keeps where it came from.
func (svc *deskSettings) checkIntake(ctx context.Context, cur, upd types.DeskIntakeSettings) error {
	names, ids, enabled := map[string]bool{}, map[string]bool{}, false
	for _, c := range upd.Channels {
		name := strings.ToLower(c.Name)
		if c.Name == "" || c.ID == "" {
			return errors.InvalidData("every intake channel needs a name")
		}
		if names[name] || ids[c.ID] {
			return errors.InvalidData("two intake channels have the same name")
		}
		names[name], ids[c.ID] = true, true
		enabled = enabled || c.Enabled
	}
	if !enabled {
		return errors.InvalidData("keep at least one intake channel enabled")
	}
	for _, c := range cur.ChannelsOrDefault() {
		if ids[c.ID] {
			continue
		}
		_, f, err := store.SearchProjectRequests(ctx, svc.store, types.ProjectRequestFilter{
			Channel: c.ID,
			Test:    filter.StateInclusive,
			Deleted: filter.StateInclusive,
			Paging:  filter.Paging{Limit: 1, IncTotal: true},
		})
		if err != nil {
			return err
		}
		if f.Total > 0 {
			return errors.InvalidData("the intake channel %q has requests received by it, so it can be disabled but not removed", c.Name)
		}
	}
	return nil
}

// intakeChanges lists each channel added, removed, renamed, switched on or
// off, or with live contact switched, by its ID.
func intakeChanges(o, n types.DeskIntakeSettings) (cc []types.DeskSettingChange) {
	was := map[string]types.DeskChannel{}
	for _, c := range o.ChannelsOrDefault() {
		was[c.ID] = c
	}
	onOff := func(b bool) string {
		if b {
			return "on"
		}
		return "off"
	}
	for _, c := range n.ChannelsOrDefault() {
		f := "intake." + c.ID
		p, ok := was[c.ID]
		delete(was, c.ID)
		if !ok {
			cc = append(cc, types.DeskSettingChange{Field: f, New: c.Name})
			continue
		}
		if p.Name != c.Name {
			cc = append(cc, types.DeskSettingChange{Field: f + ".name", Old: p.Name, New: c.Name})
		}
		if p.Enabled != c.Enabled {
			cc = append(cc, types.DeskSettingChange{Field: f + ".enabled", Old: onOff(p.Enabled), New: onOff(c.Enabled)})
		}
		if p.LiveContact != c.LiveContact {
			cc = append(cc, types.DeskSettingChange{Field: f + ".liveContact", Old: onOff(p.LiveContact), New: onOff(c.LiveContact)})
		}
	}
	for _, c := range o.ChannelsOrDefault() {
		if _, gone := was[c.ID]; gone {
			cc = append(cc, types.DeskSettingChange{Field: "intake." + c.ID, Old: c.Name})
		}
	}
	return
}

// rewarn moves the warning of every open request to the new share.
func (svc *deskSettings) rewarn(ctx context.Context, sla types.DeskSLASettings) error {
	set, _, err := store.SearchProjectRequests(ctx, svc.store, types.ProjectRequestFilter{
		Status: types.ProjectRequestOpenStatuses,
		Test:   filter.StateInclusive,
	})
	if err != nil {
		return err
	}
	return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
		for _, r := range set {
			r.FillSLA(sla)
			r.SetSLAWarnAt(sla)
			if err := store.UpdateProjectRequest(ctx, s, r); err != nil {
				return err
			}
		}
		return nil
	})
}

// checkEscalateTo checks the escalation person, when one is named, is a user.
func (svc *deskSettings) checkEscalateTo(ctx context.Context, id string) error {
	if id == "" {
		return nil
	}
	uid, err := strconv.ParseUint(id, 10, 64)
	if err == nil && uid != 0 {
		_, err = store.LookupUserByID(ctx, svc.store, uid)
	}
	if err != nil || uid == 0 {
		return errors.InvalidData("no user %s to escalate breaches to", id)
	}
	return nil
}

func checkDeskSLA(s types.DeskSLASettings) error {
	for p, t := range s.Targets {
		if !slices.Contains(types.ProjectRequestPriorities, p) {
			return errors.InvalidData("no priority %q", p)
		}
		if t[0] < 1 || t[1] < 1 {
			return errors.InvalidData("the %s targets must be a minute or more", p)
		}
		if t[0] > t[1] {
			return errors.InvalidData("the %s first response cannot be due after its resolution", p)
		}
	}
	if s.WarnPct != 0 && (s.WarnPct < 1 || s.WarnPct > 99) {
		return errors.InvalidData("the warning share is a percentage from 1 to 99")
	}
	if s.Matrix != nil && !s.Matrix.Valid() {
		return errors.InvalidData("every impact × urgency cell is a priority from P1 to P4")
	}
	return nil
}

func checkDeskQueues(qq map[string]types.DeskQueueSettings) error {
	for q, v := range qq {
		if types.ProjectRequestQueuePolicies[q] == "" {
			return errors.InvalidData("no queue %q", q)
		}
		if v.ReviewOn != "" && !reviewMonth.MatchString(v.ReviewOn) {
			return errors.InvalidData("a review month is written 2026-12")
		}
	}
	return nil
}

// deskChanges are what a save changes, part by part, in a stable order.
func deskChanges(oldSLA types.DeskSLASettings, oldQ map[string]types.DeskQueueSettings, newSLA types.DeskSLASettings, newQ map[string]types.DeskQueueSettings) (cc []types.DeskSettingChange) {
	add := func(field, o, n string) {
		if o != n {
			cc = append(cc, types.DeskSettingChange{Field: field, Old: o, New: n})
		}
	}
	for _, p := range types.ProjectRequestPriorities {
		o, _ := oldSLA.Target(p)
		n, _ := newSLA.Target(p)
		add("sla.targets."+p+".respond", fmt.Sprint(o[0]), fmt.Sprint(n[0]))
		add("sla.targets."+p+".resolve", fmt.Sprint(o[1]), fmt.Sprint(n[1]))
	}
	add("sla.warnPct", fmt.Sprint(oldSLA.WarnPercent()), fmt.Sprint(newSLA.WarnPercent()))
	add("sla.pauseCustomer", fmt.Sprint(oldSLA.Pauses("waiting_customer")), fmt.Sprint(newSLA.Pauses("waiting_customer")))
	add("sla.pauseThirdParty", fmt.Sprint(oldSLA.Pauses("waiting_third_party")), fmt.Sprint(newSLA.Pauses("waiting_third_party")))
	add("sla.escalateTo", oldSLA.EscalateTo, newSLA.EscalateTo)
	om, nm := oldSLA.Table(), newSLA.Table()
	for i, impact := range types.ProjectRequestLevels {
		for u, urgency := range types.ProjectRequestLevels {
			add("sla.matrix."+impact+"."+urgency, fmt.Sprint(om[i][u]), fmt.Sprint(nm[i][u]))
		}
	}

	keys := map[string]bool{}
	for q := range oldQ {
		keys[q] = true
	}
	for q := range newQ {
		keys[q] = true
	}
	queues := make([]string, 0, len(keys))
	for q := range keys {
		queues = append(queues, q)
	}
	sort.Strings(queues)
	for _, q := range queues {
		add("queues."+q+".ownerID", oldQ[q].OwnerID, newQ[q].OwnerID)
		add("queues."+q+".reviewOn", oldQ[q].ReviewOn, newQ[q].ReviewOn)
	}
	return
}
