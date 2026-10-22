package tests

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func testProjectMonitoringRules(t *testing.T, s store.ProjectMonitoringRules) {
	var (
		ctx = context.Background()
		req = require.New(t)

		makeNew = func(projectID uint64) *types.ProjectMonitoringRule {
			return &types.ProjectMonitoringRule{
				ID:             id.Next(),
				ProjectID:      projectID,
				Name:           "Repeated blocked replies",
				Status:         "active",
				Pattern:        "count",
				RiskScenarioID: id.Next(),
				OwnerID:        id.Next(),
				Meta: types.ProjectMonitoringRuleMeta{
					WindowN:    10,
					WindowUnit: "minutes",
					Count:      3,
					Steps: []types.ProjectMonitoringRuleStep{
						{Event: "system:project-runtime-enforcement.trigger", Target: "corteza::system:project-runtime-enforcement/42", Scope: "blocked replies"},
					},
				},
				CreatedAt: time.Now(),
			}
		}

		truncAndCreate = func(t *testing.T) (*require.Assertions, *types.ProjectMonitoringRule) {
			req := require.New(t)
			req.NoError(s.TruncateProjectMonitoringRules(ctx))
			res := makeNew(id.Next())
			req.NoError(s.CreateProjectMonitoringRule(ctx, res))
			return req, res
		}
	)

	t.Run("create", func(t *testing.T) {
		req.NoError(s.TruncateProjectMonitoringRules(ctx))
		req.NoError(s.CreateProjectMonitoringRule(ctx, makeNew(id.Next())))
	})

	t.Run("lookup by ID", func(t *testing.T) {
		req, res := truncAndCreate(t)
		fetched, err := s.LookupProjectMonitoringRuleByID(ctx, res.ID)
		req.NoError(err)
		req.Equal(res.ID, fetched.ID)
		req.Equal(res.Meta, fetched.Meta)
	})

	t.Run("search by state, pattern and scenario", func(t *testing.T) {
		req, res := truncAndCreate(t)
		set, _, err := s.SearchProjectMonitoringRules(ctx, types.ProjectMonitoringRuleFilter{ProjectID: res.ProjectID, Status: "active", Pattern: "count"})
		req.NoError(err)
		req.Len(set, 1)
		set, _, err = s.SearchProjectMonitoringRules(ctx, types.ProjectMonitoringRuleFilter{RiskScenarioID: res.RiskScenarioID})
		req.NoError(err)
		req.Len(set, 1)
		set, _, err = s.SearchProjectMonitoringRules(ctx, types.ProjectMonitoringRuleFilter{ProjectID: res.ProjectID, Status: "paused"})
		req.NoError(err)
		req.Empty(set)
	})

	t.Run("update", func(t *testing.T) {
		req, res := truncAndCreate(t)
		res.Name = "updated"
		req.NoError(s.UpdateProjectMonitoringRule(ctx, res))
		fetched, err := s.LookupProjectMonitoringRuleByID(ctx, res.ID)
		req.NoError(err)
		req.Equal("updated", fetched.Name)
	})

	t.Run("delete", func(t *testing.T) {
		req, res := truncAndCreate(t)
		req.NoError(s.DeleteProjectMonitoringRuleByID(ctx, res.ID))
	})
}

func testProjectMonitoringRuleMatches(t *testing.T, s store.ProjectMonitoringRuleMatches) {
	var (
		ctx  = context.Background()
		req  = require.New(t)
		rule = id.Next()
	)

	req.NoError(s.TruncateProjectMonitoringRuleMatches(ctx))
	m := &types.ProjectMonitoringRuleMatch{
		ID: id.Next(), RuleID: rule, Step: 2, ActionID: id.Next(), OccurredAt: time.Now().Truncate(time.Second),
		Snapshot: types.ProjectMonitoringRuleFiringMatch{Event: "compose:record.delete", Description: "deleted record"},
	}
	req.NoError(s.CreateProjectMonitoringRuleMatch(ctx, m, &types.ProjectMonitoringRuleMatch{ID: id.Next(), RuleID: id.Next(), OccurredAt: time.Now()}))

	set, _, err := s.SearchProjectMonitoringRuleMatches(ctx, types.ProjectMonitoringRuleMatchFilter{RuleID: rule})
	req.NoError(err)
	req.Len(set, 1)
	req.Equal(2, set[0].Step)
	req.Equal(m.ActionID, set[0].ActionID)
	req.True(m.OccurredAt.Equal(set[0].OccurredAt))
	req.Equal("deleted record", set[0].Snapshot.Description)

	req.NoError(s.DeleteProjectMonitoringRuleMatchByID(ctx, m.ID))
	set, _, err = s.SearchProjectMonitoringRuleMatches(ctx, types.ProjectMonitoringRuleMatchFilter{RuleID: rule})
	req.NoError(err)
	req.Empty(set)
}

func testProjectMonitoringRuleFirings(t *testing.T, s store.ProjectMonitoringRuleFirings) {
	var (
		ctx  = context.Background()
		req  = require.New(t)
		rule = id.Next()
		t0   = time.Now().Truncate(time.Second)
	)

	req.NoError(s.TruncateProjectMonitoringRuleFirings(ctx))
	older := &types.ProjectMonitoringRuleFiring{ID: id.Next(), RuleID: rule, FiredAt: t0.Add(-time.Hour), Events: 3,
		Meta: types.ProjectMonitoringRuleFiringMeta{Matches: []types.ProjectMonitoringRuleFiringMatch{{Step: 0, ActionID: id.Next(), Event: "compose:record.delete"}}}}
	newer := &types.ProjectMonitoringRuleFiring{ID: id.Next(), RuleID: rule, FiredAt: t0, Events: 2}
	req.NoError(s.CreateProjectMonitoringRuleFiring(ctx, older, newer, &types.ProjectMonitoringRuleFiring{ID: id.Next(), RuleID: id.Next(), FiredAt: t0}))

	f := types.ProjectMonitoringRuleFiringFilter{RuleID: rule}
	f.Sort = filter.SortExprSet{{Column: "firedAt", Descending: true}}
	set, _, err := s.SearchProjectMonitoringRuleFirings(ctx, f)
	req.NoError(err)
	req.Len(set, 2)
	req.Equal(newer.ID, set[0].ID, "newest first")

	f.Limit = 1
	set, _, err = s.SearchProjectMonitoringRuleFirings(ctx, f)
	req.NoError(err)
	req.Len(set, 1)

	got, err := s.LookupProjectMonitoringRuleFiringByID(ctx, older.ID)
	req.NoError(err)
	req.Equal(3, got.Events)
	req.Len(got.Meta.Matches, 1)
	req.Equal("compose:record.delete", got.Meta.Matches[0].Event)
}
