package db

import (
	"context"
	"database/sql"
	"log"
)

func MustEnsureSchema(ctx context.Context, db *sql.DB) {
	_, _ = db.ExecContext(ctx, `CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`)

	const ddl = `
CREATE TABLE IF NOT EXISTS items (
  id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
  type text NOT NULL CHECK (type IN ('income','expense')),
  amount_cents bigint NOT NULL CHECK (amount_cents > 0),
  date date NOT NULL,
  category text NOT NULL,
  note text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_items_date ON items(date);
CREATE INDEX IF NOT EXISTS idx_items_type_date ON items(type, date);
CREATE INDEX IF NOT EXISTS idx_items_category ON items(category);
`
	if _, err := db.ExecContext(ctx, ddl); err != nil {
		log.Fatalf("ensure schema: %v", err)
	}
}
