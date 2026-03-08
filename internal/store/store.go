package store

import "github.com/C0deNe0/notes-tui/internal/domain"

type Store interface {
	GetNotes() ([]domain.Note, error)
	SaveNote(domain.Note) error
}
