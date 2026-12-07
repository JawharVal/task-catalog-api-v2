package migrations

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
)

//go:embed init.sql
var initial string

func Apply(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(726441)"); err != nil {
		return err
	}
	for i, s := range []string{initial} {
		if _, err = tx.ExecContext(ctx, s); err != nil {
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
	}
	return tx.Commit()
}
