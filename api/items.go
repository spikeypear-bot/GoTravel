package handler

import (
	"context"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type item struct {
	ID   int
	Text string
	Done bool
}

// html/template escapes item text, so nobody can inject HTML into the page.
var listTmpl = template.Must(template.New("list").Parse(`{{range .}}<li>
  <label><input type="checkbox" {{if .Done}}checked{{end}} hx-patch="/api/items?id={{.ID}}" hx-target="#items"> <span>{{.Text}}</span></label>
  <button hx-delete="/api/items?id={{.ID}}" hx-target="#items" aria-label="Delete {{.Text}}">✕</button>
</li>{{end}}`))

var (
	pool    *pgxpool.Pool
	poolErr error
	once    sync.Once
)

// Opened once per warm serverless instance, not per request.
func db() (*pgxpool.Pool, error) {
	once.Do(func() {
		pool, poolErr = pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
		if poolErr == nil {
			_, poolErr = pool.Exec(context.Background(), `CREATE TABLE IF NOT EXISTS items (
				id   SERIAL PRIMARY KEY,
				text TEXT NOT NULL,
				done BOOLEAN NOT NULL DEFAULT false
			)`)
		}
	})
	return pool, poolErr
}

// Handler serves /api/items. Every method responds with the full list as HTML for HTMX to swap in.
func Handler(w http.ResponseWriter, r *http.Request) {
	p, err := db()
	if err != nil {
		log.Println("db:", err)
		http.Error(w, "database unavailable", http.StatusInternalServerError)
		return
	}
	ctx := r.Context()

	switch r.Method {
	case http.MethodGet:
	case http.MethodPost:
		text := strings.TrimSpace(r.FormValue("text"))
		if text == "" || len(text) > 200 {
			http.Error(w, "text must be 1-200 characters", http.StatusBadRequest)
			return
		}
		_, err = p.Exec(ctx, `INSERT INTO items (text) VALUES ($1)`, text)
	case http.MethodPatch, http.MethodDelete:
		id, convErr := strconv.Atoi(r.URL.Query().Get("id"))
		if convErr != nil {
			http.Error(w, "bad id", http.StatusBadRequest)
			return
		}
		if r.Method == http.MethodPatch {
			_, err = p.Exec(ctx, `UPDATE items SET done = NOT done WHERE id = $1`, id)
		} else {
			_, err = p.Exec(ctx, `DELETE FROM items WHERE id = $1`, id)
		}
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err != nil {
		log.Println("write:", err)
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}

	rows, _ := p.Query(ctx, `SELECT id, text, done FROM items ORDER BY id`)
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[item])
	if err != nil {
		log.Println("read:", err)
		http.Error(w, "could not load", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	listTmpl.Execute(w, items)
}
