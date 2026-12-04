package policy

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEvaluate(t *testing.T) {
	ctx := context.Background()

	t.Run("denied when tool not in allow-list", func(t *testing.T) {
		agent := &types.Agent{}
		d := Evaluate(ctx, agent, "compose_record_lookup", MapValues(nil), nil)
		assert.False(t, d.Allowed)
		assert.Contains(t, d.Reason, "not in the agent's allow-list")
	})

	t.Run("allowed when tool is in allow-list with allow entry", func(t *testing.T) {
		agent := &types.Agent{
			Access: types.AgentAccess{
				Tools: []types.AgentAccessTool{
					{Name: "compose_record_lookup", Allow: []types.AgentAccessAllow{{NamespaceID: 1}}},
				},
			},
		}
		d := Evaluate(ctx, agent, "compose_record_lookup", MapValues{"namespaceID": "1", "recordID": "123"}, nil)
		assert.True(t, d.Allowed)
		assert.Equal(t, "123", d.SanitizedArgs["recordID"])
	})

	// A named tool with no allow entries is not narrowed, and the agent reaches
	// whatever the invoking user reaches — it runs as that user. This used to
	// deny, which is what made an agent unusable until every tool was scoped by
	// hand.
	t.Run("a tool with no allow entries is not narrowed", func(t *testing.T) {
		agent := &types.Agent{
			Access: types.AgentAccess{
				Tools: []types.AgentAccessTool{
					{Name: "compose_record_lookup"},
				},
			},
		}
		d := Evaluate(ctx, agent, "compose_record_lookup", MapValues{"namespaceID": "1", "recordID": "123"}, nil)
		assert.True(t, d.Allowed, d.Reason)
	})

	// The agent's own scope holds however its tools were granted — including
	// the ones it inherits, which carry no allow list of their own.
	t.Run("the agent scope narrows an unnarrowed tool", func(t *testing.T) {
		agent := &types.Agent{
			Access: types.AgentAccess{
				Allow: []types.AgentAccessAllow{{NamespaceID: 100}},
				Tools: []types.AgentAccessTool{{Name: "compose_record_lookup"}},
			},
		}

		in := Evaluate(ctx, agent, "compose_record_lookup", MapValues{"namespaceID": "100"}, nil)
		assert.True(t, in.Allowed, in.Reason)

		out := Evaluate(ctx, agent, "compose_record_lookup", MapValues{"namespaceID": "200"}, nil)
		assert.False(t, out.Allowed)
		assert.Equal(t, "resource not in allow-list: namespace 200 is outside the agent's scope", out.Reason)
	})

	// A refusal says which namespace or module fell outside which setting, so
	// the model can tell the person what kept it out.
	t.Run("a refusal names what fell outside the tool's scope", func(t *testing.T) {
		agent := &types.Agent{
			Access: types.AgentAccess{
				Tools: []types.AgentAccessTool{
					{Name: "compose_module_update", Allow: []types.AgentAccessAllow{{NamespaceID: 1, ModuleIDs: types.AgentAccessIDList{10}}}},
				},
			},
		}
		d := Evaluate(ctx, agent, "compose_module_update", MapValues{"namespaceID": "2", "moduleID": "20"}, nil)
		assert.Equal(t, "resource not in allow-list: namespace 2 is outside the scope of the agent's grant for compose_module_update", d.Reason)

		d = Evaluate(ctx, agent, "compose_module_update", MapValues{"namespaceID": "1", "moduleID": "20"}, nil)
		assert.Equal(t, "resource not in allow-list: module 20 of namespace 1 is outside the scope of the agent's grant for compose_module_update", d.Reason)
	})

	t.Run("a tool set to deny is refused whatever its scope says", func(t *testing.T) {
		agent := &types.Agent{
			Access: types.AgentAccess{
				Tools: []types.AgentAccessTool{{
					Name:       "compose_record_delete",
					Permission: PermissionDeny,
					Allow:      []types.AgentAccessAllow{{NamespaceID: 100}},
				}},
			},
		}
		d := Evaluate(ctx, agent, "compose_record_delete", MapValues{"namespaceID": "100"}, nil)
		assert.False(t, d.Allowed)
		assert.Contains(t, d.Reason, "deny")
	})

	t.Run("the permission mode travels with the decision", func(t *testing.T) {
		agent := &types.Agent{
			Access: types.AgentAccess{
				Tools: []types.AgentAccessTool{{Name: "compose_record_create", Permission: PermissionAsk}},
			},
		}
		d := Evaluate(ctx, agent, "compose_record_create", MapValues{"namespaceID": "100"}, nil)
		require.True(t, d.Allowed, d.Reason)
		assert.Equal(t, PermissionAsk, d.Permission)
	})

	t.Run("tool-level defaults fill missing args", func(t *testing.T) {
		agent := &types.Agent{
			Access: types.AgentAccess{
				Tools: []types.AgentAccessTool{
					{
						Name:  "compose_record_lookup",
						Allow: []types.AgentAccessAllow{{NamespaceID: 1}},
						Context: types.AgentAccessToolContext{
							Defaults: MapValues{"moduleID": "mod1"},
						},
					},
				},
			},
		}
		d := Evaluate(ctx, agent, "compose_record_lookup", MapValues{"namespaceID": "1"}, nil)
		assert.Equal(t, "mod1", d.SanitizedArgs["moduleID"])
	})

	t.Run("tool-level overrides always apply", func(t *testing.T) {
		agent := &types.Agent{
			Access: types.AgentAccess{
				Tools: []types.AgentAccessTool{
					{
						Name:  "compose_record_lookup",
						Allow: []types.AgentAccessAllow{{NamespaceID: 1}},
						Context: types.AgentAccessToolContext{
							Overrides: MapValues{"someField": "forced-value"},
						},
					},
				},
			},
		}
		d := Evaluate(ctx, agent, "compose_record_lookup", MapValues{"namespaceID": "1"}, nil)
		assert.True(t, d.Allowed)
		assert.Equal(t, "forced-value", d.SanitizedArgs["someField"])
	})

	t.Run("denied when namespaceID does not match allow entry", func(t *testing.T) {
		agent := &types.Agent{
			Access: types.AgentAccess{
				Tools: []types.AgentAccessTool{
					{
						Name:  "compose_record_create",
						Allow: []types.AgentAccessAllow{{NamespaceID: 100, ModuleIDs: types.AgentAccessIDList{200}}},
					},
				},
			},
		}
		d := Evaluate(ctx, agent, "compose_record_create", MapValues{"namespaceID": "999", "moduleID": "200"}, nil)
		assert.False(t, d.Allowed)
	})

	t.Run("allowed when namespace-level allow covers module tool", func(t *testing.T) {
		agent := &types.Agent{
			Access: types.AgentAccess{
				Tools: []types.AgentAccessTool{
					{
						Name:  "compose_module_lookup",
						Allow: []types.AgentAccessAllow{{NamespaceID: 100}},
					},
				},
			},
		}
		d := Evaluate(ctx, agent, "compose_module_lookup", MapValues{"namespaceID": "100", "moduleID": "999"}, nil)
		assert.True(t, d.Allowed)
	})

	t.Run("denied when namespace is wildcard with allow entries present", func(t *testing.T) {
		agent := &types.Agent{
			Access: types.AgentAccess{
				Tools: []types.AgentAccessTool{
					{
						Name:  "compose_namespace_lookup",
						Allow: []types.AgentAccessAllow{{NamespaceID: 100}},
					},
				},
			},
		}
		// No namespaceID resolved — wildcard is denied when allow entries are present
		d := Evaluate(ctx, agent, "compose_namespace_lookup", MapValues{}, nil)
		assert.False(t, d.Allowed)
	})

	t.Run("taq denied when id not in list", func(t *testing.T) {
		agent := &types.Agent{
			Access: types.AgentAccess{
				Tools: []types.AgentAccessTool{{Name: "taq_111"}},
			},
		}
		d := Evaluate(ctx, agent, "taq_999", MapValues{}, nil)
		assert.False(t, d.Allowed)
	})

	t.Run("taq allowed when id matches", func(t *testing.T) {
		agent := &types.Agent{
			Access: types.AgentAccess{
				Tools: []types.AgentAccessTool{{Name: "taq_111"}},
			},
		}
		d := Evaluate(ctx, agent, "taq_111", MapValues{}, nil)
		assert.True(t, d.Allowed)
	})

	t.Run("ownsTarget fallback overrides allow-list miss", func(t *testing.T) {
		agent := &types.Agent{
			Access: types.AgentAccess{
				Tools: []types.AgentAccessTool{
					{Name: "compose_module_lookup", Allow: []types.AgentAccessAllow{{NamespaceID: 100}}},
				},
			},
		}
		owns := func(_ context.Context, _ ValueGetter) bool { return true }
		d := Evaluate(ctx, agent, "compose_module_lookup", MapValues{"namespaceID": "999", "moduleID": "1"}, owns)
		assert.True(t, d.Allowed)
	})
}

// TestStaticAutomationToolsAreNotReadAsTAQIDs pins that the static automation
// tools are never mistaken for a TAQ or workflow grant.
// Under an allow list, a compose call that names no namespace or module is a
// missing argument, which the caller fixes by sending it.
func TestCheckAllowMarksAMissingArgument(t *testing.T) {
	allow := []types.AgentAccessAllow{{NamespaceID: 7, ModuleIDs: []uint64{8}}}

	d := checkAllow(allow, "corteza::compose:record/*/*/*", "the agent's scope")
	assert.False(t, d.Allowed)
	assert.True(t, d.MissingArg)

	d = checkAllow(allow, "corteza::compose:record/7/*/*", "the agent's scope")
	assert.False(t, d.Allowed)
	assert.True(t, d.MissingArg)

	d = checkAllow(allow, "corteza::compose:record/9/8/*", "the agent's scope")
	assert.False(t, d.Allowed)
	assert.False(t, d.MissingArg, "a namespace outside the list is a refusal")
}

func TestStaticAutomationToolsAreNotReadAsTAQIDs(t *testing.T) {
	ctx := context.Background()

	cases := map[string]types.AgentAccess{
		"automation_taq_exec": {
			Tools: []types.AgentAccessTool{{Name: "automation_taq_exec"}, {Name: "taq_1"}},
		},
		"automation_taq_executions":      {Tools: []types.AgentAccessTool{{Name: "automation_taq_executions"}}},
		"automation_taq_execution_trace": {Tools: []types.AgentAccessTool{{Name: "automation_taq_execution_trace"}}},
	}

	for tool, access := range cases {
		t.Run(tool, func(t *testing.T) {
			d := Evaluate(ctx, &types.Agent{Access: access}, tool, MapValues{"taq": "1"}, nil)
			assert.True(t, d.Allowed, "reason: %s", d.Reason)
		})
	}
}

// TestTaqExecNeedsTheTAQGranted pins what the generic automation_taq_exec can
// run: only a TAQ the agent holds as a "taq_<id>" entry. Neither a namespace
// allow entry nor the tool's own grant stands in for one, or a "usage" group
// grant at write risk would run every TAQ on the instance.
func TestTaqExecNeedsTheTAQGranted(t *testing.T) {
	ctx := context.Background()
	exec := types.AgentAccessTool{Name: "automation_taq_exec", Permission: PermissionAlways}

	t.Run("a namespace allow entry does not cover a TAQ", func(t *testing.T) {
		agent := &types.Agent{
			Access: types.AgentAccess{
				Tools: []types.AgentAccessTool{{
					Name:  "automation_taq_exec",
					Allow: []types.AgentAccessAllow{{NamespaceID: 100}},
				}},
			},
		}
		d := Evaluate(ctx, agent, "automation_taq_exec", MapValues{"taq": "999"}, nil)
		assert.False(t, d.Allowed)
		assert.Contains(t, d.Reason, `"taq_999"`)
	})

	t.Run("a granted TAQ runs", func(t *testing.T) {
		agent := &types.Agent{Access: types.AgentAccess{Tools: []types.AgentAccessTool{
			exec, {Name: "taq_999", Permission: PermissionAlways},
		}}}
		d := Evaluate(ctx, agent, "automation_taq_exec", MapValues{"taq": "999"}, nil)
		require.True(t, d.Allowed, d.Reason)
		assert.Equal(t, PermissionAlways, d.Permission)
	})

	t.Run("another TAQ does not", func(t *testing.T) {
		agent := &types.Agent{Access: types.AgentAccess{Tools: []types.AgentAccessTool{
			exec, {Name: "taq_999"},
		}}}
		d := Evaluate(ctx, agent, "automation_taq_exec", MapValues{"taq": "1000"}, nil)
		assert.False(t, d.Allowed)
	})

	t.Run("the TAQ grant alone does not grant the generic tool", func(t *testing.T) {
		agent := &types.Agent{Access: types.AgentAccess{Tools: []types.AgentAccessTool{{Name: "taq_999"}}}}
		d := Evaluate(ctx, agent, "automation_taq_exec", MapValues{"taq": "999"}, nil)
		assert.False(t, d.Allowed)
	})

	t.Run("the TAQ grant's pinned inputs hold on the generic tool", func(t *testing.T) {
		agent := &types.Agent{Access: types.AgentAccess{Tools: []types.AgentAccessTool{
			exec, {Name: "taq_999", Context: types.AgentAccessToolContext{Overrides: map[string]any{"queue": "urgent"}}},
		}}}
		d := Evaluate(ctx, agent, "automation_taq_exec", MapValues{"taq": "999", "input": `{"queue":"bulk","note":"hi"}`}, nil)
		require.True(t, d.Allowed, d.Reason)
		assert.Equal(t, map[string]any{"queue": "urgent", "note": "hi"}, d.SanitizedArgs["input"])
	})

	t.Run("the stricter permission wins", func(t *testing.T) {
		agent := &types.Agent{Access: types.AgentAccess{Tools: []types.AgentAccessTool{
			{Name: "automation_taq_exec", Permission: PermissionAsk}, {Name: "taq_999", Permission: PermissionAlways},
		}}}
		d := Evaluate(ctx, agent, "automation_taq_exec", MapValues{"taq": "999"}, nil)
		require.True(t, d.Allowed, d.Reason)
		assert.Equal(t, PermissionAsk, d.Permission)
	})
}

// A TAQ or workflow tool is granted only by an entry naming it: no family,
// group or other entry covers one.
func TestMintedToolsNeedANamedEntry(t *testing.T) {
	ctx := context.Background()

	t.Run("an ungranted workflow is refused", func(t *testing.T) {
		agent := &types.Agent{Access: types.AgentAccess{Tools: []types.AgentAccessTool{
			{Name: "workflow_1"}, {Name: "taq_2"}, {Name: "automation_workflow_exec"},
		}}}
		d := Evaluate(ctx, agent, "workflow_2", MapValues{}, nil)
		assert.False(t, d.Allowed)
		assert.Contains(t, d.Reason, "workflow_2")
	})

	t.Run("a group grant does not cover a minted name", func(t *testing.T) {
		agent := &types.Agent{Access: types.AgentAccess{Tools: []types.AgentAccessTool{
			{Group: "usage", MaxRisk: "destructive", Permission: PermissionAlways},
		}}}
		for _, tool := range []string{"taq_1", "workflow_1"} {
			d := Evaluate(ctx, agent, tool, MapValues{}, nil)
			assert.False(t, d.Allowed, tool)
		}
	})

	t.Run("a name without an ID is refused", func(t *testing.T) {
		agent := &types.Agent{Access: types.AgentAccess{Tools: []types.AgentAccessTool{{Name: "taq_abc"}}}}
		d := Evaluate(ctx, agent, "taq_abc", MapValues{}, nil)
		assert.False(t, d.Allowed)
	})

	t.Run("overrides replace what the model sent", func(t *testing.T) {
		agent := &types.Agent{Access: types.AgentAccess{Tools: []types.AgentAccessTool{{
			Name:    "taq_1",
			Context: types.AgentAccessToolContext{Overrides: map[string]any{"queue": "urgent"}},
		}}}}
		d := Evaluate(ctx, agent, "taq_1", MapValues{"queue": "bulk", "note": "hi"}, nil)
		require.True(t, d.Allowed, d.Reason)
		assert.Equal(t, map[string]any{"queue": "urgent", "note": "hi"}, d.SanitizedArgs)
	})
}

// TestIsClassified covers the CI-time half. An unmapped tool is deliberately
// still allowed at runtime — denying would break every newly added tool until
// policy.go caught up — but IsClassified reports it so a test can fail instead.
func TestIsClassified(t *testing.T) {
	classified := []string{
		"compose_record_lookup",          // mapped by buildResource
		"compose_module_update",          // mapped by buildResource
		"automation_taq_exec",            // mapped by buildResource
		"compose_chart_lookup",           // scope-exempt
		"automation_taq_execution_trace", // scope-exempt
		"discovery_search",               // scope-exempt
		"taq_907",                        // TAQ tool
		"workflow_907",                   // workflow tool
	}
	for _, tool := range classified {
		assert.True(t, IsClassified(tool), "expected %q to be classified", tool)
	}

	// Whole system_* families are exempt by prefix — a user or a role has no
	// compose/automation dimension by construction, so per-name entries would
	// be forty lines of noise that bury the one-offs that carry meaning.
	byPrefix := []string{
		"system_user_lookup",
		"system_role_lookup",
		"system_user_group_member_add",
		"system_auth_client_delete",
		"system_application_flag",
	}
	for _, tool := range byPrefix {
		assert.True(t, IsClassified(tool), "expected %q to be classified by prefix", tool)
		assert.True(t, IsScopeExempt(tool), "expected %q to be scope-exempt", tool)
	}

	unclassified := []string{
		"system_settings_lookup", // no prefix entry: a real new family must be ruled on
		"totally_made_up",
		"taq_abc",
	}
	for _, tool := range unclassified {
		assert.False(t, IsClassified(tool), "expected %q to be unclassified", tool)
	}
}

// TestUnmappedToolStillRuns pins the runtime behaviour: unclassified is not the
// same as denied.
func TestUnmappedToolStillRuns(t *testing.T) {
	ctx := context.Background()
	agent := &types.Agent{
		Access: types.AgentAccess{
			Tools: []types.AgentAccessTool{{Name: "system_user_lookup"}},
		},
	}
	d := Evaluate(ctx, agent, "system_user_lookup", MapValues{}, nil)
	assert.True(t, d.Allowed, "reason: %s", d.Reason)
}

func TestScopeExemptToolIsAllowed(t *testing.T) {
	ctx := context.Background()
	agent := &types.Agent{
		Access: types.AgentAccess{
			Tools: []types.AgentAccessTool{{Name: "compose_chart_lookup"}},
		},
	}
	d := Evaluate(ctx, agent, "compose_chart_lookup", MapValues{}, nil)
	assert.True(t, d.Allowed, "reason: %s", d.Reason)
}

// An automation does whatever its steps do and has no dry run. Granting one
// says the agent MAY run it, not that it may run it unannounced.
func TestAutomationRunsAskByDefault(t *testing.T) {
	ctx := context.Background()
	agent := &types.Agent{Access: types.AgentAccess{Tools: []types.AgentAccessTool{
		{Name: "automation_taq_exec", Permission: PermissionAlways},
		{Name: "automation_workflow_exec", Permission: PermissionAlways},
		{Name: "taq_1"},
		{Name: "taq_2", Permission: PermissionAlways},
		{Name: "taq_3", Permission: PermissionDeny},
		{Name: "workflow_9"},
	}}}

	t.Run("an unstated mode asks", func(t *testing.T) {
		d := Evaluate(ctx, agent, "automation_taq_exec", MapValues{"taq": "1"}, nil)
		require.True(t, d.Allowed, d.Reason)
		assert.Equal(t, PermissionAsk, d.Permission)
	})

	t.Run("the TAQ tool asks the same way", func(t *testing.T) {
		d := Evaluate(ctx, agent, "taq_1", MapValues{}, nil)
		require.True(t, d.Allowed, d.Reason)
		assert.Equal(t, PermissionAsk, d.Permission)
	})

	t.Run("a stated mode is kept", func(t *testing.T) {
		d := Evaluate(ctx, agent, "automation_taq_exec", MapValues{"taq": "2"}, nil)
		require.True(t, d.Allowed, d.Reason)
		assert.Equal(t, PermissionAlways, d.Permission)
	})

	t.Run("deny refuses the run", func(t *testing.T) {
		d := Evaluate(ctx, agent, "automation_taq_exec", MapValues{"taq": "3"}, nil)
		assert.False(t, d.Allowed)
		d = Evaluate(ctx, agent, "taq_3", MapValues{}, nil)
		assert.False(t, d.Allowed)
	})

	t.Run("a workflow follows the same rule", func(t *testing.T) {
		d := Evaluate(ctx, agent, "automation_workflow_exec", MapValues{"workflow": "9"}, nil)
		require.True(t, d.Allowed, d.Reason)
		assert.Equal(t, PermissionAsk, d.Permission)
		d = Evaluate(ctx, agent, "workflow_9", MapValues{}, nil)
		require.True(t, d.Allowed, d.Reason)
		assert.Equal(t, PermissionAsk, d.Permission)
	})
}

// TestProjectVariantPassesItsSourceGates pins that a project-scoped build tool
// is gated like the tool it wraps: granting the variant by name does not let an
// agent run a TAQ it was never granted.
func TestProjectVariantPassesItsSourceGates(t *testing.T) {
	ctx := context.Background()
	RegisterProjectVariant("system_project_taq_exec", "automation_taq_exec")
	t.Cleanup(func() { delete(projectVariants, "system_project_taq_exec") })

	grant := types.AgentAccessTool{Name: "system_project_taq_exec"}

	d := Evaluate(ctx, &types.Agent{Access: types.AgentAccess{Tools: []types.AgentAccessTool{grant}}},
		"system_project_taq_exec", MapValues{"taq": "1", "projectID": "5"}, nil)
	assert.False(t, d.Allowed, "a variant ran a TAQ the agent does not hold")
	assert.Contains(t, d.Reason, `"taq_1"`)

	d = Evaluate(ctx, &types.Agent{Access: types.AgentAccess{
		Tools: []types.AgentAccessTool{grant, {Name: "taq_1"}},
	}}, "system_project_taq_exec", MapValues{"taq": "1", "projectID": "5"}, nil)
	assert.True(t, d.Allowed, "reason: %s", d.Reason)
}

// A denial a run's model reads carries a wording for the person, in the
// console's words with no tool, entry or ID, while the reason keeps the names
// whoever configures the agent needs.
func TestDenialsHaveAPlainWording(t *testing.T) {
	ctx := context.Background()
	exec := types.AgentAccessTool{Name: "automation_taq_exec", Permission: PermissionAlways}
	scoped := types.AgentAccessTool{Name: "compose_record_lookup", Allow: []types.AgentAccessAllow{{NamespaceID: 100, ModuleIDs: []uint64{7}}}}
	for _, tc := range []struct {
		name   string
		tools  []types.AgentAccessTool
		tool   string
		args   MapValues
		reason string
		plain  string
	}{
		{"a TAQ not granted, run by exec", []types.AgentAccessTool{exec}, "automation_taq_exec", MapValues{"taq": "999"}, `"taq_999"`, "may not run that TAQ"},
		{"a TAQ not granted, called as its tool", nil, "taq_999", MapValues{}, `"taq_999"`, "may not run that TAQ"},
		{"a workflow not granted", []types.AgentAccessTool{{Name: "automation_workflow_exec"}}, "automation_workflow_exec", MapValues{"workflow": "5"}, `"workflow_5"`, "may not run that workflow"},
		{"a tool not granted", nil, "compose_record_lookup", MapValues{}, `"compose_record_lookup"`, "has not been given this"},
		{"a tool set to deny", []types.AgentAccessTool{{Name: "compose_record_lookup", Permission: PermissionDeny}}, "compose_record_lookup", MapValues{}, `"compose_record_lookup"`, "turned this off"},
		{"a namespace outside the scope", []types.AgentAccessTool{scoped}, "compose_record_lookup", MapValues{"namespaceID": "200"}, "namespace 200", "outside the namespaces"},
		{"a module outside the scope", []types.AgentAccessTool{scoped}, "compose_record_lookup", MapValues{"namespaceID": "100", "moduleID": "8"}, "module 8", "outside the namespaces"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := Evaluate(ctx, &types.Agent{Access: types.AgentAccess{Tools: tc.tools}}, tc.tool, tc.args, nil)
			require.False(t, d.Allowed)
			assert.Contains(t, d.Reason, tc.reason)
			assert.Contains(t, d.Plain, tc.plain)
			assert.Contains(t, d.Plain, "Tools & access")
			assert.NotRegexp(t, `[a-z]_[a-z0-9]|\d`, d.Plain, "no tool, entry or ID")
		})
	}
}
