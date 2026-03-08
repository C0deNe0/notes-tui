package main

import (
	"log"

	"github.com/C0deNe0/notes-tui/internal/notes"
	"github.com/C0deNe0/notes-tui/internal/store"
	"github.com/C0deNe0/notes-tui/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	store, err := store.NewSqLiteStore("./notes.db")
	if err != nil {
		log.Fatal(err)
	}

	notesService := notes.NewService(store)
	model := tui.NewModel(notesService)
	program := tea.NewProgram(model, tea.WithAltScreen())

	if _, err := program.Run(); err != nil {
		log.Fatal(err)
	}

}
