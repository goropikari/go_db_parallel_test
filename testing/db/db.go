package dummydb

import (
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-txdb"
	_ "github.com/go-sql-driver/mysql"
)

func NewTXDB(t *testing.T, dsn string) *sql.DB {
	db := sql.OpenDB(txdb.New("mysql", dsn))
	t.Cleanup(func() {
		db.Close()
	})
	return db
}
