package main

// The root model: it owns what every screen needs and nothing a screen can
// own itself, and it is the only place a screen is swapped for another.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/corygyarmathy/typist/internal/openapi"
)

// screen is tea.Model with one return type narrowed: Update hands back a
// screen rather than a tea.Model. Nothing here is invented - it is the
// framework's own three methods - and the narrowing is what lets root assign
// the result straight back to its field instead of type-asserting on every
// keystroke.
type screen interface {
	Init() tea.Cmd
	Update(tea.Msg) (screen, tea.Cmd)
	View() tea.View
}

// errMsg is sent when a screen encounters an error the user cannot act on from
// that screen, replacing the whole program with the error message and no way
// back without restarting it. A screen that offers a retry shows its failures
// itself instead, since a failure the user can fix there should not end the
// program.
type errMsg error

type root struct {
	ctx     context.Context // stored here b/c tea.Cmd() can't take it
	client  *Client
	store   *TokenStore
	screen  screen
	width   int
	warning string
	err     error
}

func newRoot(ctx context.Context, client *Client, store *TokenStore) root {
	var sc screen
	switch client.token {
	case "":
		sc = newLoginScreen(ctx, client)
	default:
		sc = newLoadingScreen(ctx, client)
	}
	return root{
		ctx:    ctx,
		client: client,
		screen: sc,
		store:  store,
	}
}

func (m root) Init() tea.Cmd {
	return m.screen.Init()
}

// Update handles the three things that are root's business - quitting,
// tracking the window size, and swapping screens - and forwards everything
// else to the current screen.
//
// The screen swaps sit here rather than in the screens because a screen that
// constructs its successor has to know that successor exists, which is the
// coupling the split is for. A screen announces what happened to it; root
// decides what that means.
func (m root) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}

	case tea.WindowSizeMsg:
		// Kept as well as forwarded: tea.WindowSizeMsg arrives once at startup
		// and then only on resize, so a screen constructed later never sees
		// one and would render at a width it cannot discover.
		m.width = msg.Width

	case loggedInMsg:
		m.warning = ""
		err := m.store.Save(openapi.TokenResponse(msg), time.Now())
		if err != nil {
			m.warning = err.Error()
		}
		c := NewClient(m.client.baseURL, msg.Token)
		m.client = c
		next := newLoadingScreen(m.ctx, m.client)
		m.screen = next
		return m, next.Init()

	case lessonMsg:
		next := newTypingScreen(m.width, openapi.Lesson(msg))
		m.screen = next
		return m, next.Init()

	case finishedMsg:
		next := newResultsScreen(m.ctx, m.client, m.width, msg.acc)
		m.screen = next
		return m, next.Init()

	case nextLessonMsg:
		next := newLoadingScreen(m.ctx, m.client)
		m.screen = next
		return m, next.Init()

	case errMsg:
		// login / register if unauthorised
		var se *statusError
		if errors.As(msg, &se) && se.Status == http.StatusUnauthorized {
			next := newLoginScreen(m.ctx, m.client)
			next.err = errors.New("session has expired, re-authenticate")
			m.screen = next
			return m, next.Init()
		}

		m.err = msg
		return m, nil
	}

	next, cmd := m.screen.Update(msg)
	m.screen = next
	return m, cmd
}

// View frames whatever the current screen drew. The footer goes below the
// screen's own content so that it cannot move the caret: tea.Cursor.Position
// is relative to the frame, and only rows rendered *above* the text shift it.
func (m root) View() tea.View {
	if m.err != nil {
		return tea.NewView("Error: " + m.err.Error() + "\n")
	}

	inner := m.screen.View()
	if m.warning != "" {
		inner.Content += fmt.Sprintf("\nWarning: %s\n", m.warning)
	}
	view := tea.NewView(inner.Content + "\nPress ctrl+c to quit.\n")
	view.Cursor = inner.Cursor
	return view
}
