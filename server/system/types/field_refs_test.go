package types

import (
	"sort"
	"strconv"
	"testing"

	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/stretchr/testify/require"
)

func fieldRefLines(rr []resourceref.FieldRef) []string {
	out := make([]string, len(rr))
	for i, r := range rr {
		mod := r.ModuleHandle
		if r.ModuleID != 0 {
			mod = strconv.FormatUint(r.ModuleID, 10)
		}
		out[i] = r.Path + " " + mod + "/" + r.Field + " " + r.Form
	}
	sort.Strings(out)
	return out
}

func TestProjectMonitoringRuleFieldRefs(t *testing.T) {
	r := ProjectMonitoringRule{Meta: ProjectMonitoringRuleMeta{Steps: []ProjectMonitoringRuleStep{
		{Event: "update", Target: "corteza::compose:module/5", Field: "status"},
		{Event: "update", Target: "corteza::compose:module/5"},
		{Event: "login"},
	}}}

	require.Equal(t, []string{
		"Meta.Steps.0.Field 5/status setting",
	}, fieldRefLines(r.FieldRefs()))
}

func TestProjectSensitiveDataFieldRefs(t *testing.T) {
	d := ProjectSensitiveData{Meta: ProjectSensitiveDataMeta{Locations: []ProjectSensitiveDataLocation{
		{Kind: "Database field", ModuleID: "5", Field: "iban"},
		{Kind: "databaseField", ModuleID: "5", Field: "contact.email / contact.phone"},
		{Kind: "Database field", Place: "Customer module", Field: "Date of birth"},
		{Kind: "File storage", Place: "S3", Field: "scans"},
	}}}

	require.Equal(t, []string{
		"Meta.Locations.0.Field 5/iban setting",
		"Meta.Locations.1.Field 5/email setting",
		"Meta.Locations.1.Field 5/phone setting",
		"Meta.Locations.2.Field Customer/Date of birth expression",
	}, fieldRefLines(d.FieldRefs()))
}
