CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS items(
    id uuid PRIMARY KEY DEFAULT uuis_generate_v4(),
    type text NOT NULL CHECK (type IN ('income', 'expense')),
    amount numeric(12,2) NOT NULL CHECK (amount>0),
    date date NOT NULL,
    category text NOT NULL,
    note text NOT NULL DEFAULT '',
    created_at timestampz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_items_date ON items(date);
CREATE INDEX IF NOT EXISTS idx_items_category on items(category);
CREATE INDEX IF NOT EXISTS idx_items_type_date ON items(type, date);