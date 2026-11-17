package envoyx

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//

import (
	"strings"
)

// SplitResourceIdentifier takes an identifier string and splices it into path
// identifiers as defined by the resource
func SplitResourceIdentifier(ref string) (out map[string]Ref) {
	out = make(map[string]Ref, 3)

	ref = strings.TrimRight(ref, "/")
	pp := strings.Split(ref, "/")
	rt := pp[0]
	pp = pp[1:]

	// @todo this is to support res. tr. resources also.
	//       Split it into a separate function and remove this.
	if !strings.HasPrefix(rt, "corteza::") {
		rt = "corteza::" + rt
	}

	gRef := func(pp []string, i int) string {
		if pp[i] == "*" {
			return ""
		}
		return pp[i]
	}

	switch rt {

	case "corteza::system:agent":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:agent",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:ai-conversation":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:ai-conversation",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:apigw-filter":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:apigw-filter",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:apigw-route":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:apigw-route",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:application":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:application",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:attachment":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:attachment",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:auth-client":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:auth-client",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:auth-confirmed-client":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:auth-confirmed-client",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:auth-oa2token":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:auth-oa2token",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:auth-session":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:auth-session",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:chat-member":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:chat-member",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:chat-message":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:chat-message",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:chat-reaction":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:chat-reaction",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:chat-room":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:chat-room",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:chatbot":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:chatbot",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:chatbot-session":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:chatbot-session",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:chatbot-session-handoff":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:chatbot-session-handoff",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:chatbot-session-step":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:chatbot-session-step",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:configured-connection":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:configured-connection",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:connection":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:connection",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:credential":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:credential",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:dal-connection":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:dal-connection",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:dal-schema-alteration":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:dal-schema-alteration",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:dml-connection":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:dml-connection",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:dml-import-run":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:dml-import-run",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:dml-mapping":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:dml-mapping",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:knowledge-base":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:knowledge-base",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:knowledge-passage":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:knowledge-passage",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:knowledge-source":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:knowledge-source",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:label-definition":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:label-definition",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:llm-provider":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:llm-provider",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:llm-usage":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:llm-usage",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:mcp-session":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:mcp-session",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:mcp-tool-call":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:mcp-tool-call",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:notification":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:notification",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:project":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:project",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:project-ai-system":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:project-ai-system",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:project-ai-system-entry":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:project-ai-system-entry",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:project-cdn":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:project-cdn",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:project-dpia":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:project-dpia",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:project-end-user":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:project-end-user",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:project-external-form":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:project-external-form",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:project-fria-scenario":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:project-fria-scenario",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:project-knowledge-register":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:project-knowledge-register",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:project-member":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:project-member",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:project-monitoring-rule":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:project-monitoring-rule",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:project-monitoring-rule-firing":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:project-monitoring-rule-firing",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:project-monitoring-rule-match":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:project-monitoring-rule-match",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:project-policy":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:project-policy",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:project-privacy-notice":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:project-privacy-notice",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:project-privacy-notice-version":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:project-privacy-notice-version",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:project-pwa":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:project-pwa",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:project-request":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:project-request",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:project-request-message":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:project-request-message",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:project-request-person":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:project-request-person",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:project-risk-framework":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:project-risk-framework",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:project-runtime-enforcement":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:project-runtime-enforcement",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:project-sensitive-data":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:project-sensitive-data",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:project-submission":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:project-submission",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:queue":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:queue",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:queue-message":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:queue-message",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:reminder":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:reminder",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:report":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:report",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:resource-translation":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:resource-translation",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:role":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:role",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:role-member":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:role-member",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:settings":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:settings",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:template":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:template",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:tenant":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:tenant",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:tenant-membership":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:tenant-membership",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:user":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:user",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::system:user-group":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::system:user-group",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::compose:attachment":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::compose:attachment",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::compose:chart":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		aux := gRef(pp, 0)
		if aux != "" {
			scope.ResourceType = "corteza::compose:namespace"
			scope.Identifiers = MakeIdentifiers(aux)
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::compose:namespace",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

		if gRef(pp, 1) == "" {
			return
		}

		out["Path.1"] = Ref{
			ResourceType: "corteza::compose:chart",
			Identifiers:  MakeIdentifiers(gRef(pp, 1)),
			Scope:        scope,
		}

	case "corteza::compose:module":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		aux := gRef(pp, 0)
		if aux != "" {
			scope.ResourceType = "corteza::compose:namespace"
			scope.Identifiers = MakeIdentifiers(aux)
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::compose:namespace",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

		if gRef(pp, 1) == "" {
			return
		}

		out["Path.1"] = Ref{
			ResourceType: "corteza::compose:module",
			Identifiers:  MakeIdentifiers(gRef(pp, 1)),
			Scope:        scope,
		}

	case "corteza::compose:module-field":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		aux := gRef(pp, 0)
		if aux != "" {
			scope.ResourceType = "corteza::compose:namespace"
			scope.Identifiers = MakeIdentifiers(aux)
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::compose:namespace",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

		if gRef(pp, 1) == "" {
			return
		}

		out["Path.1"] = Ref{
			ResourceType: "corteza::compose:module",
			Identifiers:  MakeIdentifiers(gRef(pp, 1)),
			Scope:        scope,
		}

		if gRef(pp, 2) == "" {
			return
		}

		out["Path.2"] = Ref{
			ResourceType: "corteza::compose:module-field",
			Identifiers:  MakeIdentifiers(gRef(pp, 2)),
			Scope:        scope,
		}

	case "corteza::compose:namespace":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		scope.ResourceType = "corteza::compose:namespace"
		scope.Identifiers = MakeIdentifiers(gRef(pp, 0))

		out["Path.0"] = Ref{
			ResourceType: "corteza::compose:namespace",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::compose:page":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		aux := gRef(pp, 0)
		if aux != "" {
			scope.ResourceType = "corteza::compose:namespace"
			scope.Identifiers = MakeIdentifiers(aux)
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::compose:namespace",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

		if gRef(pp, 1) == "" {
			return
		}

		out["Path.1"] = Ref{
			ResourceType: "corteza::compose:page",
			Identifiers:  MakeIdentifiers(gRef(pp, 1)),
			Scope:        scope,
		}

	case "corteza::compose:page-layout":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		aux := gRef(pp, 0)
		if aux != "" {
			scope.ResourceType = "corteza::compose:namespace"
			scope.Identifiers = MakeIdentifiers(aux)
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::compose:namespace",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

		if gRef(pp, 1) == "" {
			return
		}

		out["Path.1"] = Ref{
			ResourceType: "corteza::compose:page",
			Identifiers:  MakeIdentifiers(gRef(pp, 1)),
			Scope:        scope,
		}

		if gRef(pp, 2) == "" {
			return
		}

		out["Path.2"] = Ref{
			ResourceType: "corteza::compose:page-layout",
			Identifiers:  MakeIdentifiers(gRef(pp, 2)),
			Scope:        scope,
		}

	case "corteza::compose:record":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		aux := gRef(pp, 0)
		if aux != "" {
			scope.ResourceType = "corteza::compose:namespace"
			scope.Identifiers = MakeIdentifiers(aux)
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::compose:namespace",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

		if gRef(pp, 1) == "" {
			return
		}

		out["Path.1"] = Ref{
			ResourceType: "corteza::compose:module",
			Identifiers:  MakeIdentifiers(gRef(pp, 1)),
			Scope:        scope,
		}

		if gRef(pp, 2) == "" {
			return
		}

		out["Path.2"] = Ref{
			ResourceType: "corteza::compose:record",
			Identifiers:  MakeIdentifiers(gRef(pp, 2)),
			Scope:        scope,
		}

	case "corteza::compose:record-revision":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::compose:record-revision",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::automation:ng-automation":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::automation:ng-automation",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::automation:ng-execution":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::automation:ng-execution",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::automation:script-run":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::automation:script-run",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::automation:session":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::automation:session",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::automation:trigger":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::automation:trigger",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	case "corteza::automation:workflow":
		scope := Scope{}

		if gRef(pp, 0) == "" {
			return
		}

		out["Path.0"] = Ref{
			ResourceType: "corteza::automation:workflow",
			Identifiers:  MakeIdentifiers(gRef(pp, 0)),
			Scope:        scope,
		}

	}

	return
}
