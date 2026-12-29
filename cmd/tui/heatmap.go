package main

import (
	"strings"

	lipgloss "charm.land/lipgloss/v2"
	"github.com/corygyarmathy/typist/internal/openapi"
)

var keyboardRows = []string{"qwertyuiop", "asdfghjkl", "zxcvbnm"}

var (
	lockedStyle               = lipgloss.NewStyle().Faint(true)
	unlockedNotPracticedStyle = lipgloss.NewStyle()
	weakStyle                 = lipgloss.NewStyle().Foreground(lipgloss.Color("1")) // red
	gettingThereStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("3")) // yellow
	strongStyle               = lipgloss.NewStyle().Foreground(lipgloss.Color("2")) // green
)

func renderHeatmap(c openapi.Competency) string {
	var b strings.Builder
	for i, row := range keyboardRows {
		b.WriteString(strings.Repeat(" ", i)) // each row sits further right
		for _, r := range row {
			key := string(r)
			b.WriteString(keyStyle(c, key).Render(key))
			b.WriteString(" ")
		}
		b.WriteString("\n")
	}
	// legend
	b.WriteString("\n")
	b.WriteString(lockedStyle.Render("locked "))
	b.WriteString(unlockedNotPracticedStyle.Render("new "))
	b.WriteString(weakStyle.Render("weak "))
	b.WriteString(gettingThereStyle.Render("getting there "))
	b.WriteString(strongStyle.Render("strong"))
	b.WriteString("\n")

	return b.String()
}

func keyStyle(c openapi.Competency, key string) lipgloss.Style {
	item, ok := c.Keys[key]
	switch {
	case !ok:
		return lockedStyle
	case item.Samples == 0:
		return unlockedNotPracticedStyle
	case item.Score < 0.60:
		return weakStyle
	case item.Score < 0.85:
		return gettingThereStyle
	default:
		return strongStyle
	}
}
