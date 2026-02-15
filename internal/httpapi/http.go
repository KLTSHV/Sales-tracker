package httpapi

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"salestracker/internal/domain"
	"salestracker/internal/service"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

type App struct {
	svc   *service.Service
	debug bool
}

func New(svc *service.Service, debug bool) *App {
	return &App{svc: svc, debug: debug}
}

func (a *App) Router() http.Handler {
	r := chi.NewRouter()

	r.Get("/", a.handleUI)

	r.Route("/items", func(r chi.Router) {
		r.Post("/", a.handleCreateItem)
		r.Get("/", a.handleListItems)
		r.Get("/csv", a.handleItemsCSV)
	})
	r.Route("/items/{id}", func(r chi.Router) {
		r.Put("/", a.handleUpdateItem)
		r.Delete("/", a.handleDeleteItem)
	})

	r.Get("/analytics", a.handleAnalytics)
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })

	return withLog(r)
}

func withLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
	})
}

func (a *App) handleUI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(uiHTML))
}

func (a *App) handleCreateItem(w http.ResponseWriter, r *http.Request) {
	var it domain.Item

	ct := r.Header.Get("Content-Type")
	if strings.Contains(ct, "application/json") {
		if err := json.NewDecoder(r.Body).Decode(&it); err != nil {
			writeJSONErr(w, http.StatusBadRequest, "bad json")
			return
		}
	} else {
		_ = r.ParseForm()
		it.Type = r.FormValue("type")
		it.Amount = r.FormValue("amount")
		it.Date = r.FormValue("date")
		it.Category = r.FormValue("category")
		it.Note = r.FormValue("note")
	}

	out, err := a.svc.CreateItem(r.Context(), it)
	if err != nil {
		a.fail(w, r, err)
		return
	}

	if isBrowserForm(r) {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

func (a *App) handleListItems(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := domain.ListFilter{
		From:     q.Get("from"),
		To:       q.Get("to"),
		Type:     q.Get("type"),
		Category: q.Get("category"),
		Sort:     q.Get("sort"),
		Order:    q.Get("order"),
		Limit:    atoiDef(q.Get("limit"), 50),
		Offset:   atoiDef(q.Get("offset"), 0),
	}

	items, err := a.svc.ListItems(r.Context(), f)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (a *App) handleUpdateItem(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var it domain.Item
	if err := json.NewDecoder(r.Body).Decode(&it); err != nil {
		writeJSONErr(w, http.StatusBadRequest, "bad json")
		return
	}
	out, err := a.svc.UpdateItem(r.Context(), id, it)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *App) handleDeleteItem(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	err := a.svc.DeleteItem(r.Context(), id)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) handleAnalytics(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	from := q.Get("from")
	to := q.Get("to")
	typ := q.Get("type")
	category := q.Get("category")

	out, err := a.svc.Analytics(r.Context(), from, to, typ, category)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *App) handleItemsCSV(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := domain.ListFilter{
		From:     q.Get("from"),
		To:       q.Get("to"),
		Type:     q.Get("type"),
		Category: q.Get("category"),
		Sort:     q.Get("sort"),
		Order:    q.Get("order"),
		Limit:    2000,
		Offset:   0,
	}

	items, err := a.svc.ListItems(r.Context(), f)
	if err != nil {
		a.fail(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="items.csv"`)
	w.WriteHeader(http.StatusOK)

	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"id", "type", "amount", "date", "category", "note", "created_at"})
	for _, it := range items {
		_ = cw.Write([]string{
			it.ID, it.Type, it.Amount, it.Date, it.Category, it.Note, it.CreatedAt.Format(timeRFC3339(it.CreatedAt)),
		})
	}
	cw.Flush()
}

func timeRFC3339(t any) string {
	// избежать лишних импортов time здесь: формат уже в created_at можно не писать строго.
	// но пусть будет ISO-ish:
	return "2006-01-02T15:04:05Z07:00"
}

func (a *App) fail(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("request error: %v", err)

	// маппинг ошибок на HTTP коды
	code := http.StatusInternalServerError
	msg := "internal error"

	switch {
	case errors.Is(err, domain.ErrBadInput):
		code = http.StatusBadRequest
		msg = "bad input"
	case errors.Is(err, domain.ErrBadSort) || errors.Is(err, domain.ErrBadOrder):
		code = http.StatusBadRequest
		msg = err.Error()
	case errors.Is(err, domain.ErrNotFound):
		code = http.StatusNotFound
		msg = "not found"
	}

	if a.debug {
		msg = msg + ": " + err.Error()
	}
	writeJSONErr(w, code, msg)
}

func isBrowserForm(r *http.Request) bool {
	ct := r.Header.Get("Content-Type")
	if strings.Contains(ct, "application/x-www-form-urlencoded") || strings.Contains(ct, "multipart/form-data") {
		return true
	}
	accept := r.Header.Get("Accept")
	return strings.Contains(accept, "text/html") || accept == ""
}

func atoiDef(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeJSONErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]any{"error": msg})
}
