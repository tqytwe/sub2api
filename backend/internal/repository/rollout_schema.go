package repository

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"io/fs"
	"strings"
)

// Verify the embedded migrations against one read-only snapshot. Older
// deployments may retain retired migration names. No DDL or baseline writes.
func verifyRolloutSchema(ctx context.Context, db *sql.DB, files fs.FS) error {
	rows, err := db.QueryContext(ctx, "SELECT filename, checksum FROM schema_migrations")
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	applied := map[string]string{}
	for rows.Next() {
		var name, sum string
		if err := rows.Scan(&name, &sum); err != nil {
			return err
		}
		applied[name] = sum
	}
	if err := rows.Err(); err != nil {
		return err
	}
	names, err := fs.Glob(files, "*.sql")
	if err != nil {
		return err
	}
	if len(names) == 0 {
		return fmt.Errorf("no embedded migrations")
	}
	for _, name := range names {
		data, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		text := strings.TrimSpace(string(data))
		if text == "" {
			continue
		}
		sum := fmt.Sprintf("%x", sha256.Sum256([]byte(text)))
		existing, ok := applied[name]
		if !ok || (existing != sum && !isMigrationChecksumCompatible(name, existing, sum)) {
			return fmt.Errorf("rollout requires schema review: %s", name)
		}
	}
	return nil
}
