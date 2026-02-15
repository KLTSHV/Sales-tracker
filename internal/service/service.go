package service

import (
	"context"
	"fmt"
	"salestracker/internal/domain"
	"salestracker/internal/repo"
	"strconv"
	"strings"
	"time"
)

type Service struct {
	repo *repo.Repo
}

func New(r *repo.Repo) *Service { return &Service{repo: r} }

func (s *Service) CreateItem(ctx context.Context, it domain.Item) (domain.Item, error) {
	it2, err := validateAndNormalizeItem(it)
	if err != nil {
		return domain.Item{}, err
	}
	out, err := s.repo.CreateItem(ctx, it2)
	if err != nil {
		return domain.Item{}, err
	}
	out.Amount = centsToMoney(out.AmountCents)
	return out, nil
}

func (s *Service) UpdateItem(ctx context.Context, id string, it domain.Item) (domain.Item, error) {
	it2, err := validateAndNormalizeItem(it)
	if err != nil {
		return domain.Item{}, err
	}
	out, err := s.repo.UpdateItem(ctx, id, it2)
	if err != nil {
		return domain.Item{}, err
	}
	out.Amount = centsToMoney(out.AmountCents)
	return out, nil
}

func (s *Service) DeleteItem(ctx context.Context, id string) error {
	return s.repo.DeleteItem(ctx, id)
}

func (s *Service) ListItems(ctx context.Context, f domain.ListFilter) ([]domain.Item, error) {
	if f.Sort != "" && f.Sort != "date" && f.Sort != "amount" && f.Sort != "category" && f.Sort != "type" {
		return nil, domain.ErrBadSort
	}
	if f.Type != "" && f.Type != "income" && f.Type != "expense" {
		return nil, domain.ErrBadInput
	}
	items, err := s.repo.ListItems(ctx, f)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i].Amount = centsToMoney(items[i].AmountCents)
	}
	return items, nil
}

func (s *Service) Analytics(ctx context.Context, from, to, typ, category string) (domain.Analytics, error) {
	if from == "" || to == "" {
		// если не задано — попробуем взять min/max из базы, если пусто — today
		minD, maxD, err := s.repo.MinMaxDate(ctx)
		if err != nil {
			return domain.Analytics{}, err
		}
		if minD == "" || maxD == "" {
			today, err := s.repo.NowDate(ctx)
			if err != nil {
				return domain.Analytics{}, err
			}
			minD, maxD = today, today
		}
		if from == "" {
			from = minD
		}
		if to == "" {
			to = maxD
		}
	}

	if !isDate(from) || !isDate(to) {
		return domain.Analytics{}, domain.ErrBadInput
	}
	if typ != "" && typ != "income" && typ != "expense" {
		return domain.Analytics{}, domain.ErrBadInput
	}
	a, err := s.repo.Analytics(ctx, from, to, typ, category)
	if err != nil {
		return domain.Analytics{}, err
	}
	a.Sum = centsToMoney(a.SumCents)
	a.Avg = centsToMoney(a.AvgCents)
	a.Median = centsToMoney(a.MedianCents)
	a.P90 = centsToMoney(a.P90Cents)
	return a, nil
}

func validateAndNormalizeItem(it domain.Item) (domain.Item, error) {
	typ := strings.TrimSpace(it.Type)
	if typ != "income" && typ != "expense" {
		return domain.Item{}, domain.ErrBadInput
	}

	date := strings.TrimSpace(it.Date)
	if !isDate(date) {
		return domain.Item{}, domain.ErrBadInput
	}

	category := strings.TrimSpace(it.Category)
	if category == "" {
		return domain.Item{}, domain.ErrBadInput
	}

	note := strings.TrimSpace(it.Note)

	var cents int64
	var err error

	// Принимаем либо AmountCents, либо Amount строкой
	if it.AmountCents > 0 {
		cents = it.AmountCents
	} else if strings.TrimSpace(it.Amount) != "" {
		cents, err = moneyToCents(it.Amount)
		if err != nil {
			return domain.Item{}, domain.ErrBadInput
		}
	} else {
		return domain.Item{}, domain.ErrBadInput
	}

	if cents <= 0 {
		return domain.Item{}, domain.ErrBadInput
	}

	return domain.Item{
		Type:        typ,
		AmountCents: cents,
		Date:        date,
		Category:    category,
		Note:        note,
	}, nil
}

func isDate(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

// moneyToCents парсит "120.50" -> 12050.
// Допускает "120", "120.5", "120.50".
func moneyToCents(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty")
	}
	neg := false
	if strings.HasPrefix(s, "-") {
		neg = true
		s = strings.TrimPrefix(s, "-")
	}
	parts := strings.Split(s, ".")
	if len(parts) > 2 {
		return 0, fmt.Errorf("bad")
	}
	whole := parts[0]
	if whole == "" {
		whole = "0"
	}
	w, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return 0, err
	}
	var frac int64
	if len(parts) == 2 {
		f := parts[1]
		if len(f) > 2 {
			f = f[:2]
		}
		if len(f) == 1 {
			f = f + "0"
		}
		if len(f) == 0 {
			f = "00"
		}
		frac, err = strconv.ParseInt(f, 10, 64)
		if err != nil {
			return 0, err
		}
	}
	c := w*100 + frac
	if neg {
		c = -c
	}
	return c, nil
}

func centsToMoney(cents int64) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	return fmt.Sprintf("%s%d.%02d", sign, cents/100, cents%100)
}
