package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// repairPartialSchemaUpgrades advances the recorded schema version when an
// earlier HyperMeow upgrade committed its DDL but failed before updating
// whatsmeow_version. SQLite DDL is not rolled back with the version update, so
// rerunning the migration otherwise fails with "duplicate column".
//
// Each target version is advanced only when its complete marker is present:
// v19/v20/v21 add one column and v22 creates both Kyber tables.
func repairPartialSchemaUpgrades(ctx context.Context, db *sql.DB) error {
	exists, err := sqliteTableExists(ctx, db, "whatsmeow_version")
	if err != nil || !exists {
		return err
	}
	var version int
	if err := db.QueryRowContext(ctx, "SELECT version FROM whatsmeow_version LIMIT 1").Scan(&version); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	}
	original := version
	for version < 19 {
		present, err := sqliteColumnExists(ctx, db, "whatsmeow_chat_settings", "wasa_root_secret_id")
		if err != nil {
			return err
		}
		if !present {
			break
		}
		version = 19
	}
	for version < 20 {
		present, err := sqliteColumnExists(ctx, db, "whatsmeow_device", "is_hosted")
		if err != nil {
			return err
		}
		if !present {
			break
		}
		version = 20
	}
	for version < 21 {
		present, err := sqliteColumnExists(ctx, db, "whatsmeow_event_buffer", "group_status")
		if err != nil {
			return err
		}
		if !present {
			break
		}
		version = 21
	}
	for version < 22 {
		preKeys, err := sqliteTableExists(ctx, db, "whatsmeow_kyber_pre_keys")
		if err != nil {
			return err
		}
		if !preKeys {
			break
		}
		state, err := sqliteTableExists(ctx, db, "whatsmeow_kyber_state")
		if err != nil {
			return err
		}
		if !state {
			break
		}
		version = 22
	}
	if version == original {
		return nil
	}
	if _, err := db.ExecContext(ctx, "UPDATE whatsmeow_version SET version = ?", version); err != nil {
		return fmt.Errorf("memperbarui versi schema parsial ke v%d: %w", version, err)
	}
	return nil
}

func sqliteTableExists(ctx context.Context, db *sql.DB, table string) (bool, error) {
	var count int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?", table).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func sqliteColumnExists(ctx context.Context, db *sql.DB, table, column string) (bool, error) {
	exists, err := sqliteTableExists(ctx, db, table)
	if err != nil || !exists {
		return false, err
	}
	var count int
	query := fmt.Sprintf("SELECT COUNT(*) FROM pragma_table_info('%s') WHERE name = ?", table)
	if err := db.QueryRowContext(ctx, query, column).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}
