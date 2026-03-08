package tui

import (
	"github.com/C0deNe0/notes-tui/internal/domain"
	tea "github.com/charmbracelet/bubbletea"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	var cmd tea.Cmd

	m.textInput, cmd = m.textInput.Update(msg)
	m.textArea, cmd = m.textArea.Update(msg)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		key := msg.String()
		switch m.state {
		case ListView:
			switch key {
			case "q":
				return m, tea.Quit
			case "n":
				m.textInput.SetValue("")
				m.textInput.Focus()
				m.currNote = domain.Note{}
				m.state = TitleView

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

				m.state = BodyView
			}
		case TitleView:
			switch key {
			case "enter":
				title := m.textInput.Value()
				if title != "" {
					m.currNote.Title = title

					m.textArea.SetValue("")
					m.textArea.Focus()
					m.textArea.CursorEnd()
					m.state = BodyView

				}
			case "esc":
				m.state = ListView

			}
		case BodyView:
			switch key {
			case "ctrl+s":
				body := m.textArea.Value()
				m.currNote.Body = body

				err := m.service.Save(m.currNote)
				if err != nil {
					return m, nil
				}
				notesList, err := m.service.List()
				if err != nil {
					return m, nil
				}

				m.notes = notesList

				m.listIdx = len(m.notes) - 1
				m.currNote = domain.Note{}
				m.state = ListView
			case "esc":
				m.state = ListView
			}

		}
	}
	return m, cmd
}
