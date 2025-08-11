package db_test

import (
	"context"
	"os"
	"testing"

	"github.com/testcontainers/testcontainers-go"

	_ "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	dummydb "github.com/goropikari/go_db_parallel_test/testing/db"
)

var (
	mysqlContainer testcontainers.Container
	dsn            string
)

func TestMain(m *testing.M) {
	ctx := context.Background()
	mysqlContainer, dsn = dummydb.NewTestContainerDB(ctx)

	code := m.Run()

	if err := mysqlContainer.Terminate(ctx); err != nil {
		panic(err)
	}
	os.Exit(code)
}
