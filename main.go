package main

import (
	"cmp"
	"encoding/json"
	"net/http"

	"llocal.app/kit"
)

type note struct {
	ID   int64  `json:"id"`
	Body string `json:"body"`
	By   string `json:"by"`
	Done bool   `json:"done"`
}

func main() {
	app := kit.New()
	app.Get("/api/notes", listNotes(app))
	app.Post("/api/notes", addNote(app))
	app.Post("/api/notes/done", setDone(app))
	app.Tool("GET /api/notes", kit.Tool{Name: "list_notes", Title: "List notes",
		Description: "Every note, newest first: its id, its text (body), who wrote it (by) and whether it is ticked off (done)."})
	app.Tool("POST /api/notes", kit.Tool{Name: "add_note", Title: "Add a note",
		Description: "Adds a note, written by the person the agent works for. Answers the note, with its id.",
		Input: struct {
			Body string `json:"body" jsonschema:"the note's text"`
		}{}})
	app.Tool("POST /api/notes/done", kit.Tool{Name: "set_note_done", Title: "Tick a note off or back on",
		Description: "Ticks a note off, or back on. Answers the note's id and whether it is done now.",
		Input: struct {
			ID   int64 `json:"id" jsonschema:"the note's id, from list_notes"`
			Done bool  `json:"done" jsonschema:"true to tick it off, false to tick it back on"`
		}{}})
	app.Run()
}

func listNotes(app *kit.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := app.DB.QueryContext(r.Context(), `SELECT id, body, by_name, done FROM notes ORDER BY id DESC`)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		notes := []note{}
		for rows.Next() {
			var n note
			if err := rows.Scan(&n.ID, &n.Body, &n.By, &n.Done); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			notes = append(notes, n)
		}
		if err := rows.Err(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		kit.JSON(w, http.StatusOK, notes)
	}
}

func addNote(app *kit.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := kit.CurrentUser(r)
		var n note
		if err := json.NewDecoder(r.Body).Decode(&n); err != nil || n.Body == "" {
			http.Error(w, "body is required", http.StatusBadRequest)
			return
		}
		n.By = cmp.Or(user.Name, user.Email)
		res, err := app.DB.ExecContext(r.Context(),
			`INSERT INTO notes (body, user_id, by_name) VALUES (?, ?, ?)`, n.Body, user.ID, n.By)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		n.ID, _ = res.LastInsertId()
		kit.JSON(w, http.StatusCreated, n)
	}
}

func setDone(app *kit.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var n note
		if err := json.NewDecoder(r.Body).Decode(&n); err != nil || n.ID == 0 {
			http.Error(w, "id is required", http.StatusBadRequest)
			return
		}
		if _, err := app.DB.ExecContext(r.Context(), `UPDATE notes SET done = ? WHERE id = ?`, n.Done, n.ID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		kit.JSON(w, http.StatusOK, n)
	}
}
