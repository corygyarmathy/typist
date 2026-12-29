package main

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

// doneModel builds a results screen for a lesson typed to its end.
func doneModel(t *testing.T, words []string, width int) resultsScreen {
	t.Helper()

	acc := newAccumulator(words, time.Now())
	for !acc.Done() {
		acc.Press(acc.text[acc.cursor], time.Now())
	}

	return resultsScreen{lessonText: lessonText{acc: acc, width: width}}
}

// The results screen shows the same text the typing screen did, so it has to
// wrap the same way. bubbletea's renderer truncates a line wider than the
// frame rather than soft-wrapping it, so an unwrapped results screen loses
// every line but the first - the text does not merely reflow, it disappears.
func TestViewWrapsTheTextOnTheResultsScreen(t *testing.T) {
	view := doneModel(t, []string{"the", "cat", "sat"}, 7).View()

	if !strings.Contains(ansi.Strip(view.Content), "the \ncat sat") {
		t.Errorf("view.Content = %q, want its stripped text to contain the wrapped lesson %q",
			view.Content, "the \ncat sat")
	}
}

// The next lesson is chosen from competency the submission updates, so asking
// for one before the server has answered would get a lesson that ignores the
// one just typed. Enter does nothing, and is not offered, until then.
func TestResultsScreenOffersTheNextLessonOnlyOnceScored(t *testing.T) {
	const prompt = "Press Enter for the next lesson"
	var s screen = doneModel(t, []string{"the"}, 80)

	if content := ansi.Strip(s.View().Content); strings.Contains(content, prompt) {
		t.Errorf("view.Content before the summary = %q, want no prompt", content)
	}
	s, cmd := s.Update(enterKey)
	if cmd != nil {
		t.Fatalf("enter before the summary returned a command producing %T, want none", cmd())
	}

	s, _ = s.Update(summaryMsg{Wpm: 40, Accuracy: 0.9})

	if content := ansi.Strip(s.View().Content); !strings.Contains(content, prompt) {
		t.Errorf("view.Content after the summary = %q, want it to contain %q", content, prompt)
	}
	if _, cmd = s.Update(tabKey); cmd != nil {
		t.Errorf("tab returned a command producing %T, want only enter to continue", cmd())
	}
	_, cmd = s.Update(enterKey)
	if cmd == nil {
		t.Fatal("enter after the summary returned a nil command, want nextLessonMsg")
	}
	if msg := cmd(); msg != (nextLessonMsg{}) {
		t.Errorf("enter after the summary produced %#v, want nextLessonMsg", msg)
	}
}
