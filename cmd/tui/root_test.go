package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/corygyarmathy/typist/internal/openapi"
)

// testRoot builds a root with a client that is never called: every test below
// stops at the screen swap, before the new screen's Init would issue a request.
func testRoot(t *testing.T) root {
	t.Helper()
	return newRoot(context.Background(), NewClient("http://example.invalid", "token"), NewTokenStoreIn(t.TempDir()))
}

// update runs one message through root and returns the result as a root, which
// is the one type assertion the screen interface does not remove - tea.Model is
// the framework's signature for the program's top level.
func update(t *testing.T, m root, msg tea.Msg) root {
	t.Helper()

	next, _ := m.Update(msg)
	updated, ok := next.(root)
	if !ok {
		t.Fatalf("root.Update returned %T, want root", next)
	}
	return updated
}

// The screen swaps are root's whole job, and each is driven by a message a
// screen emitted rather than by the screen constructing its successor.
func TestRootSwapsScreensOnTheTransitionMessages(t *testing.T) {
	m := testRoot(t)
	if _, ok := m.screen.(loadingScreen); !ok {
		t.Fatalf("newRoot screen = %T, want loadingScreen", m.screen)
	}

	m = update(t, m, lessonMsg(openapi.Lesson{Words: []string{"the", "cat"}}))
	typing, ok := m.screen.(typingScreen)
	if !ok {
		t.Fatalf("screen after lessonMsg = %T, want typingScreen", m.screen)
	}

	m = update(t, m, finishedMsg{typing.acc})
	if _, ok := m.screen.(resultsScreen); !ok {
		t.Fatalf("screen after finishedMsg = %T, want resultsScreen", m.screen)
	}

	m = update(t, m, nextLessonMsg{})
	if _, ok := m.screen.(loadingScreen); !ok {
		t.Fatalf("screen after nextLessonMsg = %T, want loadingScreen", m.screen)
	}
}

// The window size is kept as well as forwarded, because a screen constructed
// after the one tea.WindowSizeMsg at startup never sees one. The typing screen
// below is created three messages later and still has to know the width.
func TestRootPassesTheRememberedWidthToALaterScreen(t *testing.T) {
	m := update(t, testRoot(t), tea.WindowSizeMsg{Width: 7, Height: 24})
	if m.width != 7 {
		t.Fatalf("root.width = %d, want 7", m.width)
	}

	m = update(t, m, lessonMsg(openapi.Lesson{Words: []string{"the", "cat", "sat"}}))
	typing, ok := m.screen.(typingScreen)
	if !ok {
		t.Fatalf("screen after lessonMsg = %T, want typingScreen", m.screen)
	}
	if typing.width != 7 {
		t.Errorf("typingScreen.width = %d, want the remembered 7", typing.width)
	}
}

// A resize after a screen exists has to reach that screen, which is why the
// message is forwarded and not merely recorded.
func TestRootForwardsAResizeToTheCurrentScreen(t *testing.T) {
	m := update(t, testRoot(t), lessonMsg(openapi.Lesson{Words: []string{"the", "cat", "sat"}}))
	m = update(t, m, tea.WindowSizeMsg{Width: 7, Height: 24})

	typing, ok := m.screen.(typingScreen)
	if !ok {
		t.Fatalf("screen = %T, want typingScreen", m.screen)
	}
	if typing.width != 7 {
		t.Errorf("typingScreen.width = %d, want 7 after a resize", typing.width)
	}
}

// Errors are root's because a screen that renders its own failures has to be
// two things at once. Every screen emits errMsg and none of them handles it.
func TestRootRendersAnErrorFromAnyScreen(t *testing.T) {
	m := update(t, testRoot(t), errMsg(context.DeadlineExceeded))

	if m.err == nil {
		t.Fatal("root.err = nil, want the error the screen emitted")
	}
	if got := m.View().Content; got != "Error: "+context.DeadlineExceeded.Error()+"\n" {
		t.Errorf("View().Content = %q, want the error text", got)
	}
}

// The footer is appended below the screen's content so it cannot move the
// caret: tea.Cursor.Position is relative to the frame, and only rows rendered
// above the text shift it.
func TestRootFramesTheScreenWithoutMovingItsCaret(t *testing.T) {
	m := update(t, testRoot(t), tea.WindowSizeMsg{Width: 7, Height: 24})
	m = update(t, m, lessonMsg(openapi.Lesson{Words: []string{"the", "cat", "sat"}}))

	inner := m.screen.View()
	outer := m.View()

	if inner.Cursor == nil || outer.Cursor == nil {
		t.Fatal("want a cursor on both the screen's view and root's")
	}
	if *outer.Cursor != *inner.Cursor {
		t.Errorf("root cursor = %v, want the screen's %v unchanged", *outer.Cursor, *inner.Cursor)
	}
}

// The loading screen must get the new client. If it does not, the user will
// receive an authentication error when the next lesson is fetched.
func TestRootCanLogin(t *testing.T) {
	m := testRoot(t)

	m.screen = newLoginScreen(m.ctx, m.client)

	m = update(t, m, loggedInMsg{Token: "new-token"})
	loadingSc, ok := m.screen.(loadingScreen)
	if !ok {
		t.Fatalf("screen after loggedInMsg = %T, want loadingScreen", m.screen)
	}

	if loadingSc.client.token != "new-token" {
		t.Fatalf("loading screen client token after login = %s, want 'new-token'", loadingSc.client.token)
	}

	if m.client.token != "new-token" {
		t.Fatalf("root client token after login = %s, want 'new-token'", m.client.token)
	}

	if m.client.baseURL != "http://example.invalid" {
		t.Fatalf("root base URL after login = %s, want 'http://example.invalid'", m.client.baseURL)
	}
}

// Without a token the lesson request can only fail, so root has to start on
// the login screen instead.
func TestNewRootWithoutATokenStartsOnLogin(t *testing.T) {
	m := newRoot(
		context.Background(),
		NewClient("http://example.invalid", ""),
		NewTokenStoreIn(t.TempDir()),
	)

	if _, ok := m.screen.(loginScreen); !ok {
		t.Errorf("newRoot screen = %T, want loginScreen", m.screen)
	}
}

// The login itself worked, so failing to save the token warns the user but does
// not stop them from playing.
func TestRootWarnsWhenTheTokenCannotBeSaved(t *testing.T) {
	// A regular file where the store expects its directory makes Save fail.
	notADir := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(notADir, nil, 0o600); err != nil {
		t.Fatalf("writing file: %v", err)
	}

	m := testRoot(t)
	m.store = NewTokenStoreIn(notADir)
	m.screen = newLoginScreen(m.ctx, m.client)

	m = update(t, m, loggedInMsg{Token: "new-token"})
	if _, ok := m.screen.(loadingScreen); !ok {
		t.Fatalf("screen after loggedInMsg = %T, want loadingScreen", m.screen)
	}

	content := m.View().Content
	for _, want := range []string{"Warning:", "Loading lesson..."} {
		if !strings.Contains(content, want) {
			t.Errorf("View() = %q, want it to contain %q", content, want)
		}
	}
}

// Only a 401 is fixed by logging in again. The errors come from the loading
// screen's own request, so this also fails if a screen stops wrapping with %w
// and root can no longer see the status.
func TestRootReturnsToLoginOnlyOnA401(t *testing.T) {
	tests := []struct {
		name      string
		status    int
		wantLogin bool
	}{
		{name: "unauthorized", status: http.StatusUnauthorized, wantLogin: true},
		{name: "server error", status: http.StatusInternalServerError, wantLogin: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, _ := loginServer(t, tt.status, "application/problem+json",
				`{"title":"Error","detail":"from the server"}`)
			m := testRoot(t)
			m.client = client
			m.screen = newLoadingScreen(m.ctx, client)

			m = update(t, m, m.Init()())

			if _, ok := m.screen.(loginScreen); ok != tt.wantLogin {
				t.Errorf("screen = %T, want loginScreen: %t", m.screen, tt.wantLogin)
			}
			if fatal := m.err != nil; fatal == tt.wantLogin {
				t.Errorf("root.err = %v, want an error: %t", m.err, !tt.wantLogin)
			}
			content := m.View().Content
			if got := strings.Contains(content, "session has expired"); got != tt.wantLogin {
				t.Errorf("View() = %q, want the expiry message: %t", content, tt.wantLogin)
			}
		})
	}
}

// A user can log in twice in one run, so a warning from the first save must not
// outlive a second one that worked.
func TestRootClearsTheSaveWarningOnTheNextLogin(t *testing.T) {
	m := testRoot(t)
	m.warning = "left over from an earlier login"

	m = update(t, m, loggedInMsg{Token: "new-token"})

	if m.warning != "" {
		t.Errorf("warning = %q, want it cleared", m.warning)
	}
}
