package logging

import (
	"castle/lib/style"
	"os"

	"charm.land/lipgloss/v2"
)

var (
	errorStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(style.Error)

	warningStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(style.Warning)

	infoStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(style.Info)

	debugStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(style.Debug)
)

func Log(style lipgloss.Style, message ...string) {
	lipgloss.Println(style.Render(message...))
}

func Fatal(message ...string) {
	Log(errorStyle, message...)
	os.Exit(1)
}

func Warning(message ...string) {
	Log(warningStyle, message...)
}

func Info(message ...string) {
	Log(infoStyle, message...)
}

func Debug(message ...string) {
	Log(debugStyle, message...)
}
