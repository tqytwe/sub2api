package repository

import (
	"context"
	"crypto/sha256"
	"fmt"
	"github.com/DATA-DOG/go-sqlmock"
	"testing"
	"testing/fstest"
)

func TestVerifyRolloutSchemaReadOnly(t *testing.T) {
	files := fstest.MapFS{"001.sql": {Data: []byte(" SELECT 1;\n")}}
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte("SELECT 1;")))
	for _, tc := range []struct {
		name, checksum string
		valid          bool
	}{{"ok", hash, true}, {"changed", "wrong", false}, {"pending", "", false}} {
		t.Run(tc.name, func(t *testing.T) {
			db, m, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = db.Close() }()
			rows := sqlmock.NewRows([]string{"filename", "checksum"})
			if tc.checksum != "" {
				rows.AddRow("001.sql", tc.checksum)
			}
			m.ExpectQuery("^SELECT filename, checksum FROM schema_migrations$").WillReturnRows(rows)
			err = verifyRolloutSchema(context.Background(), db, files)
			if (err == nil) != tc.valid {
				t.Fatalf("unexpected result %v", err)
			}
			if err = m.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
