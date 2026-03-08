package tui

import (
	"log"

	"github.com/C0deNe0/notes-tui/internal/domain"
	"github.com/C0deNe0/notes-tui/internal/notes"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	state     ViewState
	service   *notes.Service
	notes     []domain.Note
	currNote  domain.Note
	listIdx   int
	textInput textinput.Model
	textArea  textarea.Model
}

func NewModel(service *notes.Service) model {
	notesList, err := service.List()
	if err != nil {
		log.Fatal(err)
	}

	return model{
		state:     ListView,
		service:   service,
		notes:     notesList,
		textInput: textinput.New(),
		textArea:  textarea.New(),
	}
}

func (m model) Init() tea.Cmd {
	return nil
}
