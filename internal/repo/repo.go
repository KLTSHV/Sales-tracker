package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"salestracker/internal/domain"
	"time"
)

type Repo struct {
	db *sql.DB
}

func New(db *sql.DB) *Repo { return &Repo{db: db} }

func (r *Repo) CreateItem(ctx context.Context, it domain.Item) (domain.Item, error) {
	var out domain.Item
	err := r.db.QueryRowContext(ctx, `
INSERT INTO items(type, amount_cents, date, category, note)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, type, amount_cents, date::text, category, note, created_at
`, it.Type, it.AmountCents, it.Date, it.Category, it.Note).Scan(
		&out.ID, &out.Type, &out.AmountCents, &out.Date, &out.Category, &out.Note, &out.CreatedAt,
	)
	return out, err
}

func (r *Repo) UpdateItem(ctx context.Context, id string, it domain.Item) (domain.Item, error) {
	var out domain.Item
	err := r.db.QueryRowContext(ctx, `
UPDATE items
SET type=$2, amount_cents=$3, date=$4, category=$5, note=$6
WHERE id=$1
RETURNING id, type, amount_cents, date::text, category, note, created_at
`, id, it.Type, it.AmountCents, it.Date, it.Category, it.Note).Scan(
		&out.ID, &out.Type, &out.AmountCents, &out.Date, &out.Category, &out.Note, &out.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Item{}, domain.ErrNotFound
	}
	return out, err
}

func (r *Repo) DeleteItem(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM items WHERE id=$1`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *Repo) ListItems(ctx context.Context, f domain.ListFilter) ([]domain.Item, error) {
	allowedSort := map[string]string{
		"date":     "date",
		"amount":   "amount_cents",
		"category": "category",
		"type":     "type",
	}
	sortCol := allowedSort[f.Sort]
	if sortCol == "" {
		sortCol = "date"
	}

	order := "ASC"
	if f.Order == "desc" {
		order = "DESC"
	} else if f.Order == "asc" || f.Order == "" {
		order = "ASC"
	} else {
		return nil, domain.ErrBadOrder
	}

	q := `
SELECT id, type, amount_cents, date::text, category, note, created_at
FROM items
WHERE 1=1
`
	args := []any{}
	i := 1

	if f.From != "" {
		q += fmt.Sprintf(" AND date >= $%d", i)
		args = append(args, f.From)
		i++
	}
	if f.To != "" {
		q += fmt.Sprintf(" AND date <= $%d", i)
		args = append(args, f.To)
		i++
	}
	if f.Type != "" {
		q += fmt.Sprintf(" AND type = $%d", i)
		args = append(args, f.Type)
		i++
	}
	if f.Category != "" {
		q += fmt.Sprintf(" AND category = $%d", i)
		args = append(args, f.Category)
		i++
	}

	limit := f.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	offset := f.Offset
	if offset < 0 {
		offset = 0
	}

	q += fmt.Sprintf(" ORDER BY %s %s LIMIT $%d OFFSET $%d", sortCol, order, i, i+1)
	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Item
	for rows.Next() {
		var it domain.Item
		if err := rows.Scan(&it.ID, &it.Type, &it.AmountCents, &it.Date, &it.Category, &it.Note, &it.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

type analyticsRow struct {
	Count       int64
	SumCents    sql.NullFloat64
	AvgCents    sql.NullFloat64
	MedianCents sql.NullFloat64
	P90Cents    sql.NullFloat64
}

func (r *Repo) Analytics(ctx context.Context, from, to, typ, category string) (domain.Analytics, error) {
	// percentile_cont работает с numeric
	q := `
SELECT
  COUNT(*) AS count,
  COALESCE(SUM(amount_cents),0)::numeric AS sum_cents,
  COALESCE(AVG(amount_cents),0)::numeric AS avg_cents,
  COALESCE(percentile_cont(0.5) WITHIN GROUP (ORDER BY amount_cents::numeric), 0)::numeric AS median_cents,
  COALESCE(percentile_cont(0.9) WITHIN GROUP (ORDER BY amount_cents::numeric), 0)::numeric AS p90_cents
FROM items
WHERE date >= $1 AND date <= $2
  AND ($3::text IS NULL OR type = $3)
  AND ($4::text IS NULL OR category = $4)
`
	var row analyticsRow
	err := r.db.QueryRowContext(ctx, q,
		from, to,
		nullText(typ),
		nullText(category),
	).Scan(&row.Count, &row.SumCents, &row.AvgCents, &row.MedianCents, &row.P90Cents)
	if err != nil {
		return domain.Analytics{}, err
	}

	toInt64 := func(n sql.NullFloat64) int64 {
		if !n.Valid {
			return 0
		}
		// cents numeric -> float64
		return int64(n.Float64 + 0.5)
	}

	return domain.Analytics{
		From:        from,
		To:          to,
		Type:        typ,
		Category:    category,
		Count:       row.Count,
		SumCents:    toInt64(row.SumCents),
		AvgCents:    toInt64(row.AvgCents),
		MedianCents: toInt64(row.MedianCents),
		P90Cents:    toInt64(row.P90Cents),
	}, nil
}

func nullText(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func (r *Repo) NowDate(ctx context.Context) (string, error) {
	var d string
	err := r.db.QueryRowContext(ctx, `SELECT now()::date::text`).Scan(&d)
	return d, err
}

func (r *Repo) MinMaxDate(ctx context.Context) (string, string, error) {
	var minD, maxD sql.NullString
	err := r.db.QueryRowContext(ctx, `
SELECT MIN(date)::text, MAX(date)::text FROM items
`).Scan(&minD, &maxD)
	if err != nil {
		return "", "", err
	}
	if !minD.Valid || !maxD.Valid {
		return "", "", nil
	}
	return minD.String, maxD.String, nil
}

func (r *Repo) Ping(ctx context.Context) error {
	ctx2, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return r.db.PingContext(ctx2)
}
