package dummydb

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	"github.com/DATA-DOG/go-txdb"
	_ "github.com/go-sql-driver/mysql"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

type realContainer struct {
	testcontainers.Container
}

func (c realContainer) Terminate(ctx context.Context, opts ...testcontainers.TerminateOption) error {
	return nil
}

func NewContainer(ctx context.Context) (testcontainers.Container, string) {
	if os.Getenv("DISABLE_TEST_CONTAINERS") == "true" {
		host := os.Getenv("MYSQL_HOST")
		password := os.Getenv("MYSQL_ROOT_PASSWORD")
		dbName := "go_db_parallel_test"
		dsn := fmt.Sprintf("root:%s@tcp(%s:3306)/%s?parseTime=true", password, host, dbName)
		return realContainer{}, dsn
	}
	return NewTestContainerDB(ctx)
}

func NewTestContainerDB(ctx context.Context) (testcontainers.Container, string) {
	req := testcontainers.ContainerRequest{
		Image:        "public.ecr.aws/docker/library/mysql:9.4.0",
		Env:          map[string]string{"MYSQL_ROOT_PASSWORD": "password", "MYSQL_DATABASE": "testdb"},
		ExposedPorts: []string{"3306/tcp"},
		WaitingFor:   wait.ForLog("port: 3306  MySQL"),
	}
	var err error
	mysqlContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		panic(err)
	}

	host, _ := mysqlContainer.Host(ctx)
	port, _ := mysqlContainer.MappedPort(ctx, "3306")
	dsn := fmt.Sprintf("root:password@tcp(%s:%s)/testdb", host, port.Port())

	// https://github.com/golang-migrate/migrate/tree/v4.18.3/database/mysql
	// mysql://user:password@tcp(host:port)/dbname?query
	mig, err := migrate.New("file://"+filepath.Join(findGoModDir(), "migrations"), "mysql://"+dsn)
	if err != nil {
		panic(err)
	}
	if err := mig.Up(); err != nil {
		panic(err)
	}

	return mysqlContainer, dsn
}

func findGoModDir() string {
	cmd := exec.Command("go", "env", "GOMOD")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		panic(err)
	}
	goModPath := strings.TrimSpace(out.String())
	if goModPath == "" {
		panic(errors.New("go.mod not found"))
	}
	return filepath.Dir(goModPath)
}

func NewDB(t *testing.T, dsn string) *sql.DB {
	var db *sql.DB
	if os.Getenv("DISABLE_GO_TXDB") == "true" {
		rawdb, err := sql.Open("mysql", dsn)
		if err != nil {
			panic(err)
		}
		db = rawdb
	} else {
		rawdb := sql.OpenDB(txdb.New("mysql", dsn))
		db = rawdb
	}
	t.Cleanup(func() {
		db.Close()
	})
	return db
}
