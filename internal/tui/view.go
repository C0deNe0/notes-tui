package tui

import (
	"strings"

	"github.com/C0deNe0/notes-tui/pkg/styles"
)

func (m model) View() string {

	s := styles.App.Render("NOTES APP") + "\n\n"

	switch m.state {

	case TitleView:

		s += "Note title:\n\n"
		s += m.textInput.View() + "\n\n"
		s += styles.Faint.Render("enter -save, esc -discard")

	case BodyView:

		s += "Note:\n\n"
		s += m.textArea.View() + "\n\n"
		s += styles.Faint.Render("ctrl+s -save, esc -discard")

	case ListView:

		for i, n := range m.notes {

			prefix := ""

			if i == m.listIdx {
				prefix = ">"
			}

			shortBody := strings.ReplaceAll(n.Body, "\n", "")

			if len(shortBody) > 30 {
				shortBody = shortBody[:30] + "..."
			}

			s += styles.Enum.Render(prefix) +
				" " + n.Title +
				" " + styles.Faint.Render(shortBody) +
				"\n"
		}

		s += styles.Faint.Render("\n n -new note, q - quit")
	}

	return s
}
