package event

import (
	"fmt"
	"strings"

	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/expr"
)

// ConnectionWebhookResourceTypePrefix starts the resource type of every
// connector event; the connection's ID follows it
const ConnectionWebhookResourceTypePrefix = "corteza::system:connection-webhook/"

type (
	connectionWebhookEvent struct {
		resourceType           string
		connectionID           uint64
		configuredConnectionID uint64
		eventType              string
		vars                   map[string]any
	}
)

// ConnectionWebhookEvent constructs a new webhook event.
// resourceType is scoped to the parent Connection so one trigger covers all configured instances;
// configuredConnectionID identifies which instance fired and is passed as a var.
func ConnectionWebhookEvent(connectionID, configuredConnectionID uint64, eventType string, vars map[string]any) *connectionWebhookEvent {
	return &connectionWebhookEvent{
		resourceType:           fmt.Sprintf("%s%d", ConnectionWebhookResourceTypePrefix, connectionID),
		connectionID:           connectionID,
		configuredConnectionID: configuredConnectionID,
		eventType:              eventType,
		vars:                   vars,
	}
}

// ResourceType is scoped to the parent Connection, not the ConfiguredConnection.
// This means one trigger registration covers all configured instances.
func (e *connectionWebhookEvent) ResourceType() string {
	return e.resourceType
}

func (e *connectionWebhookEvent) EventType() string {
	return e.eventType
}

// Match supports constraints on "connectionID", "configurationID" (the
// configured connection that fired, also as "configuredConnectionID"),
// "eventType" and any payload field. A TAQ trigger registers a constraint under
// its name plus the property its values are matched against ("spreadsheetId.name",
// "configurationID.id"); the property is dropped here. A constraint on a field
// the event does not carry matches.
func (e *connectionWebhookEvent) Match(c eventbus.ConstraintMatcher) bool {
	name := c.Name()
	if v, ok := e.vars[name]; ok {
		return c.Match(fmt.Sprintf("%v", v))
	}
	for _, property := range []string{".id", ".name", ".handle"} {
		if base, ok := strings.CutSuffix(name, property); ok {
			name = base
			break
		}
	}

	switch name {
	case "connectionID":
		return c.Match(fmt.Sprintf("%d", e.connectionID))
	case "configurationID", "configuredConnectionID":
		return c.Match(fmt.Sprintf("%d", e.configuredConnectionID))
	case "eventType":
		return c.Match(e.eventType)
	}

	if v, ok := e.vars[name]; ok {
		return c.Match(fmt.Sprintf("%v", v))
	}

	return true
}

// Vars returns the payload variables carried by this event.
func (e *connectionWebhookEvent) Vars() map[string]any {
	return e.vars
}

// EncodeVars encodes the event payload into expr.Vars so ng-automation
// can access webhook variables in the execution scope.
func (e *connectionWebhookEvent) EncodeVars() (out *expr.Vars, err error) {
	out = &expr.Vars{}
	for k, v := range e.vars {
		if err = out.Set(k, v); err != nil {
			return
		}
	}
	return
}
