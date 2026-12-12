package rdbms_test

import (
	"os"
	"testing"

	"github.com/crusttech/human/server/tests/testdb"
)

func TestMain(m *testing.M) {
	code := m.Run()
	testdb.Drop()
	os.Exit(code)
}
