package notes

import (
	"github.com/C0deNe0/notes-tui/internal/domain"
	"github.com/C0deNe0/notes-tui/internal/store"
)

type Service struct {
	store store.Store
}

func NewService(s store.Store) *Service {
	return &Service{store: s}
}

func (s *Service) List() ([]domain.Note, error) {
	return s.store.GetNotes()
}

func (s *Service) Save(note domain.Note) error {
	return s.store.SaveNote(note)
}
