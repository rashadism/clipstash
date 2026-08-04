package main

import (
	"database/sql"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

//go:embed static
var staticFS embed.FS

type Clipstash struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
	FileCount   int       `json:"fileCount,omitempty"`
	Files       []File    `json:"files,omitempty"`
}

type File struct {
	ID       int    `json:"id"`
	Filename string `json:"filename"`
	Content  string `json:"content"`
}

func main() {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"), os.Getenv("DB_PORT"), os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"))

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/clips", func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query(`SELECT g.id, g.title, g.description, g.created_at, count(f.id)
			FROM clips g LEFT JOIN files f ON f.clip_id = g.id
			GROUP BY g.id ORDER BY g.created_at DESC`)
		if err != nil {
			httpError(w, err)
			return
		}
		defer rows.Close()
		clips := []Clipstash{}
		for rows.Next() {
			var g Clipstash
			if err := rows.Scan(&g.ID, &g.Title, &g.Description, &g.CreatedAt, &g.FileCount); err != nil {
				httpError(w, err)
				return
			}
			clips = append(clips, g)
		}
		writeJSON(w, clips)
	})

	mux.HandleFunc("GET /api/clips/{id}", func(w http.ResponseWriter, r *http.Request) {
		var g Clipstash
		err := db.QueryRow(`SELECT id, title, description, created_at FROM clips WHERE id = $1`,
			r.PathValue("id")).Scan(&g.ID, &g.Title, &g.Description, &g.CreatedAt)
		if err == sql.ErrNoRows {
			http.Error(w, "not found", http.StatusNotFound)
			return
		} else if err != nil {
			httpError(w, err)
			return
		}
		rows, err := db.Query(`SELECT id, filename, content FROM files WHERE clip_id = $1 ORDER BY filename`, g.ID)
		if err != nil {
			httpError(w, err)
			return
		}
		defer rows.Close()
		g.Files = []File{}
		for rows.Next() {
			var f File
			if err := rows.Scan(&f.ID, &f.Filename, &f.Content); err != nil {
				httpError(w, err)
				return
			}
			g.Files = append(g.Files, f)
		}
		writeJSON(w, g)
	})

	mux.HandleFunc("POST /api/clips", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Title       string `json:"title"`
			Description string `json:"description"`
			Files       []File `json:"files"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || strings.TrimSpace(in.Title) == "" || len(in.Files) == 0 {
			http.Error(w, "title and at least one file required", http.StatusBadRequest)
			return
		}
		tx, err := db.Begin()
		if err != nil {
			httpError(w, err)
			return
		}
		defer tx.Rollback()
		var id int
		if err := tx.QueryRow(`INSERT INTO clips (title, description) VALUES ($1, $2) RETURNING id`,
			in.Title, in.Description).Scan(&id); err != nil {
			httpError(w, err)
			return
		}
		for _, f := range in.Files {
			if _, err := tx.Exec(`INSERT INTO files (clip_id, filename, content) VALUES ($1, $2, $3)`,
				id, f.Filename, f.Content); err != nil {
				httpError(w, err)
				return
			}
		}
		if err := tx.Commit(); err != nil {
			httpError(w, err)
			return
		}
		w.WriteHeader(http.StatusCreated)
		writeJSON(w, map[string]int{"id": id})
	})

	static, _ := fs.Sub(staticFS, "static")
	mux.Handle("/", http.FileServer(http.FS(static)))

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func httpError(w http.ResponseWriter, err error) {
	log.Println(err)
	http.Error(w, err.Error(), http.StatusInternalServerError)
}
