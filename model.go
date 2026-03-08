package main

import (
	"log"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

const (
	listView = iota
	titleView
	bodyView
)

type model struct {
	state     uint
	store     *Store
	notes     []Note
	currNote  Note
	listIdx   int
	textInput textinput.Model
	textArea  textarea.Model
}

func NewModel(store *Store) model {
	notes, err := store.GetNotes()
	if err != nil {
		log.Fatalf("unable to get notes: %v", err)
	}
	return model{
		state:     listView,
		store:     store,
		notes:     notes,
		textInput: textinput.New(),
		textArea:  textarea.New(),
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)
	m.textInput, cmd = m.textInput.Update(msg)
	cmds = append(cmds, cmd)
	m.textArea, cmd = m.textArea.Update(msg)
	cmds = append(cmds, cmd)
	switch msg := msg.(type) {
	case tea.KeyMsg:
		key := msg.String()
		switch m.state {
		case listView:
			switch key {
			case "q":
				return m, tea.Quit
			case "n":
				m.textInput.SetValue("")
				m.textInput.Focus()
				m.currNote = Note{}
				m.state = titleView

			case "down", "s":
				if m.listIdx < len(m.notes)-1 {
					m.listIdx++
				}
			case "up", "w":
				if m.listIdx > 0 {
					m.listIdx--
				}
			case "enter":
				m.currNote = m.notes[m.listIdx]
				m.textArea.SetValue(m.currNote.Body)
				m.textArea.Focus()
				m.textArea.CursorEnd()
				m.state = bodyView
			}
		case titleView:
			switch key {
			case "enter":
				title := m.textInput.Value()
				if title != "" {
					m.currNote.Title = title

					m.textArea.SetValue("")
					m.textArea.Focus()
					m.textArea.CursorEnd()
					m.state = bodyView

				}
			case "esc":
				m.state = listView

			}
		case bodyView:
			switch key {
			case "ctrl+s":
				body := m.textArea.Value()
				m.currNote.Body = body

				var err error
				if err = m.store.SaveNote(m.currNote); err != nil {
					//can handle error better here
					return m, tea.Quit
				}

				m.notes, err = m.store.GetNotes()
				if err != nil {
					return m, tea.Quit
				}

				m.currNote = Note{}
				m.state = listView
			case "esc":
				m.state = listView
			}

		}
	}
	return m, tea.Batch(cmds...)
}
