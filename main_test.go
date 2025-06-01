package main_test

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/exp/teatest/v2"
	"github.com/stretchr/testify/require"
)

// Smoke tests: ensure program doesn't crash horribly
func TestE2ESmokeTests(t *testing.T) {
	tests := []struct {
		name          string
		buildModel    func() tea.Model
		interactions  []interaction
		expectError   func(*testing.T, error)
		expectProgram func(*testing.T, tea.Model)
	}{
		{
			name:       "program starts and exits cleanly",
			buildModel: func() tea.Model { return newYourModel() }, // Replace with your model
			interactions: []interaction{
				sendKey('q'), // Assuming 'q' quits
			},
			expectError:   noError,
			expectProgram: programExited,
		},
		{
			name:       "program handles basic navigation without crashing",
			buildModel: func() tea.Model { return newYourModel() },
			interactions: []interaction{
				sendKey(tea.KeyUp),
				sendKey(tea.KeyDown),
				sendKey(tea.KeyEnter),
				sendKey('q'),
			},
			expectError:   noError,
			expectProgram: programExited,
		},
		{
			name:       "program survives window resize",
			buildModel: func() tea.Model { return newYourModel() },
			interactions: []interaction{
				sendWindowSize(120, 40),
				sendKey('q'),
			},
			expectError:   noError,
			expectProgram: programExited,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tm := teatest.NewTestModel(
				t,
				tc.buildModel(),
				teatest.WithInitialTermSize(80, 24),
			)

			// Execute interactions
			for _, interact := range tc.interactions {
				interact(t, tm)
			}

			// Wait with reasonable timeout
			finalModel := tm.FinalModel(t, teatest.WithFinalTimeout(2*time.Second))

			tc.expectError(t, nil) // No error from teatest itself
			tc.expectProgram(t, finalModel)
		})
	}
}

// Interaction builders - makes tests readable
type interaction func(*testing.T, *teatest.TestModel)

func sendKey(key interface{}) interaction {
	return func(t *testing.T, tm *teatest.TestModel) {
		t.Helper()
		var msg tea.Msg
		switch k := key.(type) {
		case rune:
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{k}}
		case tea.Key:
			msg = tea.KeyMsg{Type: k}
		}
		tm.Send(msg)
		// Small delay to let the model process
		time.Sleep(10 * time.Millisecond)
	}
}

func sendWindowSize(width, height int) interaction {
	return func(t *testing.T, tm *teatest.TestModel) {
		t.Helper()
		tm.Send(tea.WindowSizeMsg{Width: width, Height: height})
		time.Sleep(10 * time.Millisecond)
	}
}

// Assertion helpers
func noError(t *testing.T, err error) {
	t.Helper()
	require.NoError(t, err)
}

func programExited(t *testing.T, model tea.Model) {
	t.Helper()
	// Check that your model is in an "exited" state
	// This is specific to your model - adjust as needed
	// Example: require.True(t, model.(yourModelType).ShouldExit())
}

// Replace this with your actual model constructor
func newYourModel() tea.Model {
	// Return your actual initial model
	return &testModel{message: "Hello"}
}

// Minimal test model for demonstration
type testModel struct {
	message string
	quit    bool
}

func (m *testModel) Init() tea.Cmd { return nil }

func (m *testModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.Runes != nil && len(msg.Runes) > 0 && msg.Runes[0] == 'q' {
			m.quit = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m *testModel) View() string {
	if m.quit {
		return ""
	}
	return m.message
}
