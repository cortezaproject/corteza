package rdbms_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store/adapters/rdbms"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/mysql"
	systemModel "github.com/crusttech/human/server/system/model"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/testdb"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// applications.source is created as TEXT on MySQL and widened to LONGTEXT;
// runs only when the test database (testdb) is MySQL.
func TestFixWidenSourceOnApplicationsForMysql(t *testing.T) {
	dsn := testdb.DSN()
	if !strings.HasPrefix(dsn, mysql.SCHEMA) {
		t.Skip("MySQL only, and INTEGRATION_DSN names none")
	}

	var (
		ctx = context.Background()
		req = require.New(t)
	)

	id.Init(ctx)

	storer, err := mysql.Connect(ctx, dsn)
	req.NoError(err)
	s := storer.(*rdbms.Store)

	columnType := func() string {
		var ct string
		req.NoError(s.DB.QueryRowxContext(ctx,
			"SELECT column_type FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'applications' AND column_name = 'source'").Scan(&ct))
		return strings.ToLower(ct)
	}

	_, err = s.DB.ExecContext(ctx, "DROP TABLE IF EXISTS applications")
	req.NoError(err)
	req.NoError(rdbms.CreateTablesFromModels(ctx, zap.NewNop(), s.DataDefiner, dal.ModelSet{systemModel.Application}))
	req.Equal("text", columnType())

	req.NoError(rdbms.Fix_2026_10_12_widenSourceOnApplicationsForMysql(ctx, s))
	req.Equal("longtext", columnType())
	req.NoError(rdbms.Fix_2026_10_12_widenSourceOnApplicationsForMysql(ctx, s))

	src := "<html>" + strings.Repeat("x", 100*1024) + "</html>"
	app := &types.Application{ID: id.Next(), Name: "wide", Source: src, CreatedAt: time.Now()}
	req.NoError(s.CreateApplication(ctx, app))

	got, err := s.LookupApplicationByID(ctx, app.ID)
	req.NoError(err)
	req.Equal(len(src), len(got.Source))
}
