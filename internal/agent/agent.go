package agent

import (
	"github.com/C0deNe0/notes-tui/internal/domain"
)

type Agent interface {
	GenerateReadme(notes []domain.Note) (string, error)
}

type ReadmeAgent struct{}

func (a *ReadmeAgent) GenerateReadme(notes []domain.Note) (string, error) {
	// send notes to LLM
	return "result", nil
}
