package store

import (
	"context"
	"database/sql"
	"fmt"
)

// giftTables are the gift lists and what was bought from them (OpenSpec change
// gift-lists, D1-D2). Server state, never synced or exported: internal/gifts is
// their only reader. They are created here, not in a numbered migration, while
// the feature lives outside the official release: Migrate skips files numbered
// at or below the database's version, so a number of our own could hide a later
// official migration.
var giftTables = []string{
	`CREATE TABLE IF NOT EXISTS gift_lists (
		project_id   TEXT PRIMARY KEY,
		recipient_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		reveal_on    TEXT NOT NULL,
		active       INTEGER NOT NULL DEFAULT 1,
		created_at   INTEGER NOT NULL
	)`,
	`CREATE INDEX IF NOT EXISTS gift_lists_recipient ON gift_lists(recipient_id)`,
	`CREATE TABLE IF NOT EXISTS gift_purchases (
		project_id TEXT NOT NULL REFERENCES gift_lists(project_id) ON DELETE CASCADE,
		task_id    TEXT NOT NULL,
		title      TEXT NOT NULL,
		buyer_id   TEXT REFERENCES users(id) ON DELETE SET NULL,
		created_at INTEGER NOT NULL,
		PRIMARY KEY (project_id, task_id)
	)`,
	`CREATE INDEX IF NOT EXISTS gift_purchases_buyer ON gift_purchases(buyer_id)`,
}

func createGiftTables(ctx context.Context, db *sql.DB) error {
	for _, q := range giftTables {
		if _, err := db.ExecContext(ctx, q); err != nil {
			return fmt.Errorf("create gift tables: %w", err)
		}
	}
	return nil
}
