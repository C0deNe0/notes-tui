package share

import "github.com/C0deNe0/notes-tui/internal/domain"

type ShareService interface {
	Share(note domain.Note) (string, error)
}
