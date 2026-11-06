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
		Reason string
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

// Update saves the desk's service levels and queues, logs what changed with
// who changed it, when and why, and moves the warning of every open request
// when the warning share changed. Targets apply to requests raised after.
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
	changes := deskChanges(cur.SLA, cur.Queues, upd.SLA, upd.Queues)
	if len(changes) == 0 {
		return nil, errors.InvalidData("nothing in the desk settings changed")
	}

	entry := types.DeskChange{At: *now(), By: a.GetIdentityFromContext(ctx).Identity(), Changes: changes, Reason: reason}
	log := append([]types.DeskChange{entry}, cur.ChangeLog...)
	if len(log) > deskChangeLogMax {
		log = log[:deskChangeLogMax]
	}

	vv := types.SettingValueSet{}
	for name, v := range map[string]any{"desk.sla": upd.SLA, "desk.queues": upd.Queues, "desk.change-log": log} {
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
