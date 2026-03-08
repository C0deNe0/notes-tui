package store

import (
	"database/sql"
	"time"

	"github.com/C0deNe0/notes-tui/internal/domain"
	_ "modernc.org/sqlite"
)

type SqLiteStore struct {
	conn *sql.DB
}

func NewSqLiteStore(dbPath string) (*SqLiteStore, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	createTable := `
	CREATE TABLE IF NOT EXISTS notes (
		id INTEGER PRIMARY KEY,
		title TEXT NOT NULL,
		body TEXT NOT NULL
	);`

	if _, err := db.Exec(createTable); err != nil {
		return nil, err
	}
	return &SqLiteStore{conn: db}, nil
}

func (s *SqLiteStore) GetNotes() ([]domain.Note, error) {
	rows, err := s.conn.Query(`SELECT id, title, body FROM notes ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var notesList []domain.Note

	for rows.Next() {
		var note domain.Note

		if err := rows.Scan(&note.ID, &note.Title, &note.Body); err != nil {
			return nil, err
		}

		notesList = append(notesList, note)
	}

	return notesList, nil
}

func (s *SqLiteStore) SaveNote(note domain.Note) error {
	if note.ID == 0 {
		note.ID = int(time.Now().UnixNano())

	}
	stmt := `
	INSERT INTO notes (id, title, body)
	VALUES (?, ?, ?)
	ON CONFLICT (id) DO UPDATE
	SET title = excluded.title, body = excluded.body;
	`

	if _, err := s.conn.Exec(stmt, note.ID, note.Title, note.Body); err != nil {
		return err
	}

	return nil
}
