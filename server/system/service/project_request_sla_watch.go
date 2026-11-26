package service

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/pkg/sentry"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

// slaWatchInterval is how often the desk looks for clocks to tell of.
const slaWatchInterval = time.Minute

// WatchSLA tells of the service level clocks of open requests, every minute
// until ctx ends.
func (svc *projectRequest) WatchSLA(ctx context.Context) {
	go func() {
		defer sentry.Recover()
		tick := time.NewTicker(slaWatchInterval)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				if err := svc.TellSLA(ctx, *now()); err != nil && svc.log != nil {
					svc.log.Error("could not tell of service levels", zap.Error(err))
				}
			}
		}
	}()
}

// TellSLA tells of each stage the clocks of open requests reached by at that
// was not told of yet: a warning to the queue's owner and the assignee, a
// breach to the desk's escalation person. Each is logged on its request.
func (svc *projectRequest) TellSLA(ctx context.Context, at time.Time) error {
	sla := slaSettings()
	set, _, err := store.SearchProjectRequests(ctx, svc.store, types.ProjectRequestFilter{
		Status: types.ProjectRequestOpenStatuses,
		SLAHot: true,
	})
	if err != nil {
		return err
	}
	for _, r := range set {
		if tell := r.SLAToTell(at, sla); len(tell) > 0 {
			if err := svc.tellSLA(ctx, r, tell, sla); err != nil && svc.log != nil {
				svc.log.Error("could not tell of a request's service level", zap.Uint64("requestID", r.ID), zap.Error(err))
			}
		}
	}
	return nil
}

// tellSLA records the stages as told, then tells whoever reads the request
// and logs who was told; a stage is told once, whether or not anyone was.
func (svc *projectRequest) tellSLA(ctx context.Context, r *types.ProjectRequest, tell map[string]string, sla types.DeskSLASettings) error {
	cur, err := store.LookupProjectRequestByID(ctx, svc.store, r.ID)
	if err != nil {
		return err
	}
	if cur.Meta.SLATold == nil {
		cur.Meta.SLATold = map[string]string{}
	}
	for clock, stage := range tell {
		cur.Meta.SLATold[clock] = stage
	}
	if err = store.UpdateProjectRequest(ctx, svc.store, cur); err != nil {
		return err
	}

	ctx = asProjectRun(scope.SetScopeToContext(ctx, scope.Scope{TenantID: cur.TenantID}), cur)
	readers := requestReaders(cur)
	for _, clock := range types.SLAClocks {
		stage, ok := tell[clock]
		if !ok {
			continue
		}
		ids := slices.DeleteFunc(slaRecipients(cur, stage, sla), func(id uint64) bool {
			return !slices.Contains(readers, id)
		})
		told := make([]string, 0, len(ids))
		for _, id := range ids {
			_, err := svc.notifications.Create(ctx, &types.Notification{
				ProjectID: cur.ProjectID,
				Kind:      types.NotificationKindSimple,
				Source:    types.NotificationSourceRequest,
				Recipient: id,
				Config: types.NotificationConfig{Simple: types.SimpleNotificationConfig{
					Title:       fmt.Sprintf("%s · %s", cur.Ref(), cur.Title),
					Description: slaNotice(cur, clock, stage, sla),
					Link:        cur.Link(),
				}},
			})
			if err != nil {
				svc.logNotice(cur, err)
				continue
			}
			told = append(told, strconv.FormatUint(id, 10))
		}
		action := ProjectRequestActionSlaWarned
		if stage == types.SLABreached {
			action = ProjectRequestActionSlaBreached
		}
		aProps := (&projectRequestActionProps{projectRequest: cur}).setSlaClock(clock).setNotifiedIDs(strings.Join(told, ","))
		if err := svc.recordAction(ctx, aProps, action, nil); err != nil {
			return err
		}
	}
	return nil
}

// slaRecipients are who is told a clock reached stage: of a warning the
// queue's owner and the assignee, else the escalation person; of a breach the
// escalation person, else the queue's owner.
func slaRecipients(r *types.ProjectRequest, stage string, sla types.DeskSLASettings) []uint64 {
	var queues map[string]types.DeskQueueSettings
	if CurrentSettings != nil {
		queues = CurrentSettings.Desk.Queues
	}
	owner, _ := strconv.ParseUint(queues[r.Queue].OwnerID, 10, 64)
	escalate, _ := strconv.ParseUint(sla.EscalateTo, 10, 64)

	first, then := []uint64{escalate}, []uint64{owner}
	if stage == types.SLAWarned {
		first, then = []uint64{owner, r.AssigneeID}, []uint64{escalate}
	}
	for _, ids := range [][]uint64{first, then} {
		if ids = slices.DeleteFunc(uniqueIDs(ids), func(id uint64) bool { return id == 0 }); len(ids) > 0 {
			return ids
		}
	}
	return nil
}

// slaNotice says what a clock reached: "Reached 75% of its resolution target
// (8h)", "Breached its first response target (30m)", "Is past its due date".
func slaNotice(r *types.ProjectRequest, clock, stage string, sla types.DeskSLASettings) string {
	if r.Meta.SLAPolicy == types.SLADueDate {
		if stage == types.SLABreached {
			return "Is past its due date"
		}
		return fmt.Sprintf("Reached %d%% of the time to its due date", sla.WarnPercent())
	}
	name, mins := "resolution", r.Meta.ResolveMins
	if clock == types.SLAClockRespond {
		name, mins = "first response", r.Meta.RespondMins
	}
	if stage == types.SLABreached {
		return fmt.Sprintf("Breached its %s target (%s)", name, slaMinutes(mins))
	}
	return fmt.Sprintf("Reached %d%% of its %s target (%s)", sla.WarnPercent(), name, slaMinutes(mins))
}

// slaMinutes is a target as the desk writes it: 30m, 8h, 30d.
func slaMinutes(mins int) string {
	switch {
	case mins > 0 && mins%(24*60) == 0:
		return fmt.Sprintf("%dd", mins/(24*60))
	case mins > 0 && mins%60 == 0:
		return fmt.Sprintf("%dh", mins/60)
	}
	return fmt.Sprintf("%dm", mins)
}
