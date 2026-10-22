package actionlog

// This file is auto-generated from */service/*_actions.yaml.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.

// Catalogue lists every action the services log, in source order.
var Catalogue = []CatalogueEntry{
{{- range $d := . }}
{{- range $a := $d.Actions }}
	{Event: {{ printf "%q" (print $d.Resource "." $a.Action) }}, Component: {{ printf "%q" $d.Component }}, Resource: {{ printf "%q" $d.Resource }}, Action: {{ printf "%q" $a.Action }}, Title: {{ printf "%q" $a.Title }}, Category: {{ printf "%q" $d.Title }}, Log: {{ printf "%q" $a.Log }}, Severity: {{ printf "%q" $a.Severity }}},
{{- end }}
{{- end }}
}
