package compose

import (
	"context"
	"fmt"
	"strconv"
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/system/reporting"
	systemService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

type reportAccessFixture struct {
	h       helper
	module  *types.Module
	report  *sysTypes.Report
	secret  string
	ownerID uint64
}

func newReportAccessFixture(t *testing.T) reportAccessFixture {
	h := newHelper(t)
	h.clearRecords()

	secret := fmt.Sprintf("salary-%d", id.Next())
	m := h.repoMakeRecordModuleWithFields("report access module",
		&types.ModuleField{Name: "name", Kind: "String"},
		&types.ModuleField{Name: "secret", Kind: "String"},
		&types.ModuleField{Name: "owner", Kind: "User"},
	)
	h.makeRecord(m,
		&types.RecordValue{Name: "name", Value: "Ana"},
		&types.RecordValue{Name: "secret", Value: secret},
		&types.RecordValue{Name: "owner", Value: strconv.FormatUint(h.cUser.ID, 10)},
	)

	report := &sysTypes.Report{
		ID:      id.Next(),
		Handle:  fmt.Sprintf("report_access_%d", id.Next()),
		Sources: sysTypes.ReportDataSourceSet{{Step: reportLoadStep(m)}},
	}
	h.noError(systemService.DefaultStore.CreateReport(context.Background(), report))
	helpers.AllowMe(h, sysTypes.ReportRbacResource(report.ID), "run")
	helpers.AllowMe(h, sysTypes.ComponentRbacResource(), "report.create")
	helpers.AllowMe(h, m.RbacResource(), "records.search")
	helpers.AllowMe(h, sysTypes.ComponentRbacResource(), "users.search")
	helpers.AllowMe(h, sysTypes.UserRbacResource(0), "read")

	return reportAccessFixture{h: h, module: m, report: report, secret: secret, ownerID: h.cUser.ID}
}

func reportLoadStep(m *types.Module) *sysTypes.ReportStep {
	return &sysTypes.ReportStep{Load: &sysTypes.ReportStepLoad{
		Name:   "Load",
		Source: "composeRecords",
		Definition: map[string]any{
			"moduleID":    strconv.FormatUint(m.ID, 10),
			"namespaceID": strconv.FormatUint(m.NamespaceID, 10),
		},
	}}
}

func (f reportAccessFixture) ctx() context.Context {
	return auth.SetIdentityToContext(context.Background(), f.h.cUser)
}

func (f reportAccessFixture) run() (string, error) {
	ff, err := systemService.DefaultReport.Run(f.ctx(), f.report.ID, reporting.FrameDefinitionSet{{Name: "Load", Source: "Load"}})
	return fmt.Sprint(ff), err
}

func (f reportAccessFixture) describe() error {
	_, err := systemService.DefaultReport.Describe(f.ctx(), nil, sysTypes.ReportStepSet{reportLoadStep(f.module)}, "Load")
	return err
}

// TL;DR: a report runs, or describes its columns, only for someone who may
// search the records of every module it loads and read each of their fields
func TestReportRunReadsOnlyWhatTheRunnerMay(t *testing.T) {
	refused := systemService.ReportErrNotAllowedToReadSource()

	t.Run("a full reader runs it", func(t *testing.T) {
		f := newReportAccessFixture(t)
		out, err := f.run()
		f.h.noError(err)
		f.h.a.Contains(out, f.secret)
		f.h.noError(f.describe())
	})

	for name, deny := range map[string]func(h helper, m *types.Module){
		"module records not searchable": func(h helper, m *types.Module) {
			helpers.DenyMe(h, m.RbacResource(), "records.search")
		},
		"field value not readable": func(h helper, m *types.Module) {
			helpers.DenyMe(h, types.ModuleFieldRbacResource(m.NamespaceID, m.ID, m.Fields.FindByName("secret").ID), "record.value.read")
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newReportAccessFixture(t)
			deny(f.h, f.module)

			out, err := f.run()
			f.h.a.NotContains(out, f.secret, "a value the runner may not read stays out of the report")
			f.h.a.True(errors.Is(err, refused), "the run is refused: %v", err)
			f.h.a.True(errors.Is(f.describe(), refused), "and so is describing it")
		})
	}

	t.Run("a module that does not exist is refused", func(t *testing.T) {
		f := newReportAccessFixture(t)
		f.report.Sources[0].Step.Load.Definition["moduleID"] = strconv.FormatUint(id.Next(), 10)
		f.h.noError(systemService.DefaultStore.UpdateReport(context.Background(), f.report))

		_, err := f.run()
		f.h.a.True(errors.Is(err, refused), "the run is refused: %v", err)
	})

	t.Run("without users.search, user columns keep their IDs", func(t *testing.T) {
		f := newReportAccessFixture(t)
		helpers.DenyMe(f.h, sysTypes.ComponentRbacResource(), "users.search")

		out, err := f.run()
		f.h.noError(err)
		f.h.a.Contains(out, f.secret)
		f.h.a.Contains(out, strconv.FormatUint(f.ownerID, 10))
	})
}
