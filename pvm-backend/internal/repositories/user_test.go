package repositories

import (
	"database/sql"
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// TestListSupportersQuery checks the SQL without a database: the endpoint is
// public, so it must select nothing but the id and name of supporters.
func TestListSupportersQuery(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: &sql.DB{}}),
		&gorm.Config{DryRun: true, DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}

	var query string
	err = db.Callback().Query().After("gorm:query").Register("capture", func(tx *gorm.DB) {
		query = tx.Statement.SQL.String()
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := NewUserRepository(db).ListSupporters(); err != nil {
		t.Fatal(err)
	}

	want := `SELECT "users"."id","users"."name" FROM "users" WHERE patreon_supporter OR is_supporter ORDER BY LOWER(name), id`
	if got := strings.TrimSpace(query); got != want {
		t.Errorf("query = %s\nwant    %s", got, want)
	}
}
