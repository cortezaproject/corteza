package service

import "github.com/crusttech/human/server/automation/types"

func chatbotStepProperties() []types.ConstructTriggerProperty {
	return []types.ConstructTriggerProperty{
		{Name: "chatbotID", Type: "ID", Meta: types.ConstructTriggerPropertyMeta{Short: "Chatbot ID"}},
		{Name: "sessionID", Type: "ID", Meta: types.ConstructTriggerPropertyMeta{Short: "Session ID"}},
		{Name: "stepID", Type: "ID", Meta: types.ConstructTriggerPropertyMeta{Short: "Step ID"}},
		{Name: "agentID", Type: "ID", Meta: types.ConstructTriggerPropertyMeta{Short: "Agent ID"}},
		{Name: "steps", Type: "", Meta: types.ConstructTriggerPropertyMeta{
			Short:       "Steps",
			Description: "State of completed scenario steps keyed by scenarioID. Each entry: steps.<scenarioID>.form.{fields,submitted} or steps.<scenarioID>.conversation.{conversationID,handoff}",
		}},
	}
}

func recordConstraints() []types.ConstructTriggerConstraint {
	return []types.ConstructTriggerConstraint{
		{Name: "namespace", Types: []string{"ID", "Handle", "ComposeNamespace"}, Required: true},
		{Name: "module", Types: []string{"ID", "Handle", "ComposeModule"}, Required: true},
		{Name: "record", Types: []string{"ID", "ComposeRecord"}},
	}
}

func triggerProperty(name, typ, short, desc string) types.ConstructTriggerProperty {
	return types.ConstructTriggerProperty{
		Name: name,
		Type: typ,
		Meta: types.ConstructTriggerPropertyMeta{Short: short, Description: desc},
	}
}

// recordProperties are what a record event hands the run (compose/service/record.go):
// create sends the record, update the record and its values before the change,
// and delete and undelete send their record as oldRecord, with record empty.
// Value errors come only with create and update.
func recordProperties(action string, before bool) []types.ConstructTriggerProperty {
	var pp []types.ConstructTriggerProperty

	switch action {
	case "create":
		desc := "The record that was just created"
		if before {
			desc = "The record as it is about to be saved"
		}
		pp = append(pp, triggerProperty("record", "ComposeRecord", "Created record", desc))
	case "update":
		desc := "The record with the changes saved"
		if before {
			desc = "The record with the changes about to be saved"
		}
		pp = append(pp,
			triggerProperty("record", "ComposeRecord", "Updated record", desc),
			triggerProperty("oldRecord", "ComposeRecord", "Record before the update", "The record's values before the change"),
		)
	case "delete":
		desc := "The record that was deleted"
		if before {
			desc = "The record about to be deleted"
		}
		pp = append(pp, triggerProperty("oldRecord", "ComposeRecord", "Deleted record", desc))
	case "undelete":
		desc := "The record that was restored"
		if before {
			desc = "The record about to be restored"
		}
		pp = append(pp, triggerProperty("oldRecord", "ComposeRecord", "Restored record", desc))
	}

	pp = append(pp,
		triggerProperty("module", "ComposeModule", "Module", "The module the record belongs to"),
		triggerProperty("namespace", "ComposeNamespace", "Namespace", "The namespace the module is in"),
	)

	if action == "create" || action == "update" {
		pp = append(pp, triggerProperty("recordValueErrors", "ComposeRecordValueErrorSet", "Value errors", "The field values that failed validation"))
	}

	return pp
}

// manualProperties are what a page's automation button puts in scope: the
// namespace and page it was pressed on, the record it sits beside, and — from a
// record list's selection buttons — the module, the ticked records and the
// filter the list was showing. The record CRUD triggers advertise none of these
// page-side values, and this one advertises none of theirs: a manual run has no
// old record and no value errors to report.
func manualProperties() []types.ConstructTriggerProperty {
	return []types.ConstructTriggerProperty{
		{Name: "record", Type: "ComposeRecord"},
		{Name: "module", Type: "ComposeModule"},
		{Name: "namespace", Type: "ComposeNamespace"},
		{
			Name: "page",
			Type: "ComposePage",
			Meta: types.ConstructTriggerPropertyMeta{
				Short:       "Page",
				Description: "The compose page the automation was started from",
			},
		},
		{
			Name: "selected",
			Type: "Array",
			Meta: types.ConstructTriggerPropertyMeta{
				Short:       "Selected records",
				Description: "The records ticked in the record list the button was pressed in",
			},
		},
		{
			Name: "filter",
			Type: "String",
			Meta: types.ConstructTriggerPropertyMeta{
				Short:       "Filter",
				Description: "The query the record list was showing when the button was pressed",
			},
		},
	}
}

// manualConstraints narrow the record pickers the builder offers while the
// automation is being written. None of them is required: a manual automation is
// started by its ID from a page button rather than routed off the event bus, so
// a constraint decides nothing at run time.
func manualConstraints() []types.ConstructTriggerConstraint {
	return []types.ConstructTriggerConstraint{
		{Name: "namespace", Types: []string{"ID", "Handle", "ComposeNamespace"}},
		{Name: "module", Types: []string{"ID", "Handle", "ComposeModule"}},
		{Name: "record", Types: []string{"ID", "ComposeRecord"}},
	}
}

func manualSegments() []types.ConstructSegment {
	return []types.ConstructSegment{{
		Sections: []types.ConstructSection{{
			Elements: []types.SectionElement{{
				Input: types.SectionElementInput{
					Type:     "NamespaceSelector",
					Label:    "Namespace",
					Argument: "namespace",
				},
			}, {
				Input: types.SectionElementInput{
					Type:     "ModuleSelector",
					Label:    "Module",
					Argument: "module",
					Context: types.SectionElementInputContext{
						DependsOn: map[string]string{
							"namespaceID": "namespace",
						},
					},
				},
			}},
		}},
	}}
}

func recordSegments() []types.ConstructSegment {
	return []types.ConstructSegment{{
		Sections: []types.ConstructSection{{
			Elements: []types.SectionElement{{
				Input: types.SectionElementInput{
					Type:     "NamespaceSelector",
					Label:    "Namespace",
					Argument: "namespace",
					Required: true,
				},
			}, {
				Input: types.SectionElementInput{
					Type:     "ModuleSelector",
					Label:    "Module",
					Argument: "module",
					Required: true,
					Context: types.SectionElementInputContext{
						DependsOn: map[string]string{
							"namespaceID": "namespace",
						},
					},
				},
			}},
		}},
	}}
}

func userConstraints() []types.ConstructTriggerConstraint {
	return []types.ConstructTriggerConstraint{
		// {Name: "user", Types: []string{"ID", "Handle", "SystemUser"}},
	}
}

// userProperties are what a user event hands the run (system/service/user.go):
// create sends the user, update and suspend the user and its values before the
// change, and delete sends its user as oldUser, with user empty.
func userProperties(action string) []types.ConstructTriggerProperty {
	switch action {
	case "create":
		return []types.ConstructTriggerProperty{
			triggerProperty("user", "User", "Created user", "The user account that was created"),
		}
	case "update":
		return []types.ConstructTriggerProperty{
			triggerProperty("user", "User", "Updated user", "The user account with the changes saved"),
			triggerProperty("oldUser", "User", "User before the update", "The user account's values before the change"),
		}
	case "suspend":
		return []types.ConstructTriggerProperty{
			triggerProperty("user", "User", "Suspended user", "The user account that is suspended"),
			triggerProperty("oldUser", "User", "User before the suspension", "The user account's values before it was suspended"),
		}
	case "delete":
		return []types.ConstructTriggerProperty{
			triggerProperty("oldUser", "User", "Deleted user", "The user account that was deleted"),
		}
	}
	return nil
}

func userSegments() []types.ConstructSegment {
	return []types.ConstructSegment{{
		// Sections: []types.ConstructSection{{
		// 	Elements: []types.SectionElement{{
		// 		Input: types.SectionElementInput{
		// 			Type:     "UserSelector",
		// 			Label:    "User",
		// 			Argument: "user",
		// 		},
		// 	}},
		// }},
	}}
}

func init() {
	ConstructLibrary().AddTriggers(
		types.ConstructTrigger{
			ResourceType: "automation:trigger:agentic",
			EventType:    "onAgentic",
			Groups:       []string{"Agents"},
			Meta: &types.ConstructTriggerMeta{
				Short:       "Agent Invoked",
				Description: "Triggered by an Agent providing a variable payload",
				Icon:        &types.NgAutomationIcon{Type: "name", Value: "sparkles"},
			},
		},
		types.ConstructTrigger{
			ResourceType: "corteza::system:chatbot",
			EventType:    "onBeforeStep",
			Groups:       []string{"Chatbot"},
			Meta: &types.ConstructTriggerMeta{
				Short:       "Before Chatbot Step",
				Description: "Triggered before a chatbot scenario step executes. steps contains state from all previously completed steps.",
				Icon:        &types.NgAutomationIcon{Type: "name", Value: "comments"},
			},
			Properties: chatbotStepProperties(),
		},
		types.ConstructTrigger{
			ResourceType: "corteza::system:chatbot",
			EventType:    "onAfterStep",
			Groups:       []string{"Chatbot"},
			Meta: &types.ConstructTriggerMeta{
				Short:       "After Chatbot Step",
				Description: "Triggered after a chatbot scenario step completes. steps contains state from all steps including the current one.",
				Icon:        &types.NgAutomationIcon{Type: "name", Value: "reply"},
			},
			Properties: chatbotStepProperties(),
		},
		types.ConstructTrigger{
			ResourceType: "compose:record",
			EventType:    "onManual",
			Groups:       []string{"System"},
			Meta: &types.ConstructTriggerMeta{
				Short:       "Manual",
				Description: "Triggered manually",
				Icon:        &types.NgAutomationIcon{Type: "name", Value: "play"},
			},
			Properties:  manualProperties(),
			Segments:    manualSegments(),
			Constraints: manualConstraints(),
		},
		types.ConstructTrigger{
			ResourceType: "system",
			EventType:    "onInterval",
			Groups:       []string{"System"},
			Meta: &types.ConstructTriggerMeta{
				Short:       "Interval",
				Description: "Triggered on interval",
				Icon:        &types.NgAutomationIcon{Type: "name", Value: "calendar-clock"},
			},
			Segments: []types.ConstructSegment{{
				Sections: []types.ConstructSection{{
					Elements: []types.SectionElement{{
						Input: types.SectionElementInput{
							Type:        "Interval",
							Label:       "Interval",
							Argument:    "interval",
							Placeholder: "Select or type cron expression",
							Options: []types.SelectItem{
								{Label: "Every 30 minutes", Value: "*/30 * * * *"},
								{Label: "Every hour", Value: "0 * * * *"},
								{Label: "Every 2 hours", Value: "0 */2 * * *"},
								{Label: "Every 6 hours", Value: "0 */6 * * *"},
								{Label: "Every 12 hours", Value: "0 */12 * * *"},
								{Label: "Every 24 hours", Value: "0 0 * * *"},
								{Label: "Every 2 days", Value: "0 0 */2 * *"},
								{Label: "Weekly", Value: "0 0 * * 1"},
								{Label: "Monthly", Value: "0 0 1 * *"},
								{Label: "Yearly", Value: "0 0 1 1 *"},
							},
						},
					}},
				}},
			}},
			Constraints: []types.ConstructTriggerConstraint{
				{Name: "interval", Types: []string{"String"}},
			},
		},
		types.ConstructTrigger{
			ResourceType: "system",
			EventType:    "onTimestamp",
			Groups:       []string{"System"},
			Meta: &types.ConstructTriggerMeta{
				Short:       "Timestamp",
				Description: "Triggered at timestamp",
				Icon:        &types.NgAutomationIcon{Type: "name", Value: "calendar"},
			},
			Segments: []types.ConstructSegment{{
				Sections: []types.ConstructSection{{
					Elements: []types.SectionElement{{
						Input: types.SectionElementInput{
							Type:     "DateTime",
							Label:    "Timestamp",
							Argument: "timestamp",
						},
					}},
				}},
			}},
			Constraints: []types.ConstructTriggerConstraint{
				{Name: "timestamp", Types: []string{"String"}},
			},
		},
		types.ConstructTrigger{
			ResourceType: "compose:record",
			EventType:    "beforeCreate",
			Groups:       []string{"Records"},
			Meta: &types.ConstructTriggerMeta{
				Short:       "Before Record Create",
				Description: "Triggered before record is created",
				Icon:        &types.NgAutomationIcon{Type: "name", Value: "plus"},
			},
			Properties:  recordProperties("create", true),
			Segments:    recordSegments(),
			Constraints: recordConstraints(),
		},
		types.ConstructTrigger{
			ResourceType: "compose:record",
			EventType:    "afterCreate",
			Groups:       []string{"Records"},
			Meta: &types.ConstructTriggerMeta{
				Short:       "After Record Create",
				Description: "Triggered after record is created",
				Icon:        &types.NgAutomationIcon{Type: "name", Value: "plus"},
			},
			Properties:  recordProperties("create", false),
			Segments:    recordSegments(),
			Constraints: recordConstraints(),
		},
		types.ConstructTrigger{
			ResourceType: "compose:record",
			EventType:    "beforeUpdate",
			Groups:       []string{"Records"},
			Meta: &types.ConstructTriggerMeta{
				Short:       "Before Record Update",
				Description: "Triggered before record is updated",
				Icon:        &types.NgAutomationIcon{Type: "name", Value: "pencil"},
			},
			Properties:  recordProperties("update", true),
			Segments:    recordSegments(),
			Constraints: recordConstraints(),
		},
		types.ConstructTrigger{
			ResourceType: "compose:record",
			EventType:    "afterUpdate",
			Groups:       []string{"Records"},
			Meta: &types.ConstructTriggerMeta{
				Short:       "After Record Update",
				Description: "Triggered after record is updated",
				Icon:        &types.NgAutomationIcon{Type: "name", Value: "pencil"},
			},
			Properties:  recordProperties("update", false),
			Segments:    recordSegments(),
			Constraints: recordConstraints(),
		},
		types.ConstructTrigger{
			ResourceType: "compose:record",
			EventType:    "beforeDelete",
			Groups:       []string{"Records"},
			Meta: &types.ConstructTriggerMeta{
				Short:       "Before Record Delete",
				Description: "Triggered before record is deleted",
				Icon:        &types.NgAutomationIcon{Type: "name", Value: "trash"},
			},
			Properties:  recordProperties("delete", true),
			Segments:    recordSegments(),
			Constraints: recordConstraints(),
		},
		types.ConstructTrigger{
			ResourceType: "compose:record",
			EventType:    "afterDelete",
			Groups:       []string{"Records"},
			Meta: &types.ConstructTriggerMeta{
				Short:       "After Record Delete",
				Description: "Triggered after record is deleted",
				Icon:        &types.NgAutomationIcon{Type: "name", Value: "trash"},
			},
			Properties:  recordProperties("delete", false),
			Segments:    recordSegments(),
			Constraints: recordConstraints(),
		},
		types.ConstructTrigger{
			ResourceType: "compose:record",
			EventType:    "beforeUndelete",
			Groups:       []string{"Records"},
			Meta: &types.ConstructTriggerMeta{
				Short:       "Before Record Undelete",
				Description: "Triggered before record is undeleted",
				Icon:        &types.NgAutomationIcon{Type: "name", Value: "undo"},
			},
			Properties:  recordProperties("undelete", true),
			Segments:    recordSegments(),
			Constraints: recordConstraints(),
		},
		types.ConstructTrigger{
			ResourceType: "compose:record",
			EventType:    "afterUndelete",
			Groups:       []string{"Records"},
			Meta: &types.ConstructTriggerMeta{
				Short:       "After Record Undelete",
				Description: "Triggered after record is undeleted",
				Icon:        &types.NgAutomationIcon{Type: "name", Value: "undo"},
			},
			Properties:  recordProperties("undelete", false),
			Segments:    recordSegments(),
			Constraints: recordConstraints(),
		},
		types.ConstructTrigger{
			ResourceType: "system:user",
			EventType:    "beforeCreate",
			Groups:       []string{"Users"},
			Meta: &types.ConstructTriggerMeta{
				Short:       "Before User Create",
				Description: "Triggered before user is created",
				Icon:        &types.NgAutomationIcon{Type: "name", Value: "user-plus"},
			},
			Properties:  userProperties("create"),
			Segments:    userSegments(),
			Constraints: userConstraints(),
		},
		types.ConstructTrigger{
			ResourceType: "system:user",
			EventType:    "afterCreate",
			Groups:       []string{"Users"},
			Meta: &types.ConstructTriggerMeta{
				Short:       "After User Create",
				Description: "Triggered after user is created",
				Icon:        &types.NgAutomationIcon{Type: "name", Value: "user-plus"},
			},
			Properties:  userProperties("create"),
			Segments:    userSegments(),
			Constraints: userConstraints(),
		},
		types.ConstructTrigger{
			ResourceType: "system:user",
			EventType:    "beforeUpdate",
			Groups:       []string{"Users"},
			Meta: &types.ConstructTriggerMeta{
				Short:       "Before User Update",
				Description: "Triggered before user is updated",
				Icon:        &types.NgAutomationIcon{Type: "name", Value: "user-edit"},
			},
			Properties:  userProperties("update"),
			Segments:    userSegments(),
			Constraints: userConstraints(),
		},
		types.ConstructTrigger{
			ResourceType: "system:user",
			EventType:    "afterUpdate",
			Groups:       []string{"Users"},
			Meta: &types.ConstructTriggerMeta{
				Short:       "After User Update",
				Description: "Triggered after user is updated",
				Icon:        &types.NgAutomationIcon{Type: "name", Value: "user-edit"},
			},
			Properties:  userProperties("update"),
			Segments:    userSegments(),
			Constraints: userConstraints(),
		},
		types.ConstructTrigger{
			ResourceType: "system:user",
			EventType:    "beforeDelete",
			Groups:       []string{"Users"},
			Meta: &types.ConstructTriggerMeta{
				Short:       "Before User Delete",
				Description: "Triggered before user is deleted",
				Icon:        &types.NgAutomationIcon{Type: "name", Value: "user-minus"},
			},
			Properties:  userProperties("delete"),
			Segments:    userSegments(),
			Constraints: userConstraints(),
		},
		types.ConstructTrigger{
			ResourceType: "system:user",
			EventType:    "afterDelete",
			Groups:       []string{"Users"},
			Meta: &types.ConstructTriggerMeta{
				Short:       "After User Delete",
				Description: "Triggered after user is deleted",
				Icon:        &types.NgAutomationIcon{Type: "name", Value: "user-minus"},
			},
			Properties:  userProperties("delete"),
			Segments:    userSegments(),
			Constraints: userConstraints(),
		},
		types.ConstructTrigger{
			ResourceType: "system:user",
			EventType:    "beforeSuspend",
			Groups:       []string{"Users"},
			Meta: &types.ConstructTriggerMeta{
				Short:       "Before User Suspend",
				Description: "Triggered before user is suspended",
				Icon:        &types.NgAutomationIcon{Type: "name", Value: "ban"},
			},
			Properties:  userProperties("suspend"),
			Segments:    userSegments(),
			Constraints: userConstraints(),
		},
		types.ConstructTrigger{
			ResourceType: "system:user",
			EventType:    "afterSuspend",
			Groups:       []string{"Users"},
			Meta: &types.ConstructTriggerMeta{
				Short:       "After User Suspend",
				Description: "Triggered after user is suspended",
				Icon:        &types.NgAutomationIcon{Type: "name", Value: "ban"},
			},
			Properties:  userProperties("suspend"),
			Segments:    userSegments(),
			Constraints: userConstraints(),
		},
	)
}
