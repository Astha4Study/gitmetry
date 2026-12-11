package ui

import (
	"fmt"
	"strings"
	"time"
)

// Spinner is a lightweight terminal spinner using a rotating frame set.
type Spinner struct {
	frames []string
	idx    int
	msg    string
	stopCh chan struct{}
	doneCh chan struct{}
}

// NewSpinner creates a spinner with the default frames.
func NewSpinner(msg string) *Spinner {
	return &Spinner{
		frames: []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
		msg:    msg,
		stopCh: make(chan struct{}),
		doneCh: make(chan struct{}),
	}
}

// Start begins spinning in a goroutine. The message is displayed after a
// frame.
func (s *Spinner) Start() {
	go func() {
		defer close(s.doneCh)
		for {
			select {
			case <-s.stopCh:
				return
			case <-time.After(90 * time.Millisecond):
				frame := s.frames[s.idx%len(s.frames)]
				s.idx++
				fmt.Printf("\r  %s %s", frame, s.msg)
			}
		}
	}()
}

// Stop halts the spinner and clears the line.
func (s *Spinner) Stop() {
	close(s.stopCh)
	<-s.doneCh
	fmt.Print("\r" + strings.Repeat(" ", 80) + "\r")
}

// SetMessage updates the spinner message.
func (s *Spinner) SetMessage(msg string) {
	s.msg = msg
}

// Success prints a success-marked line.
func Success(msg string) {
	fmt.Printf("  ✔ %s\n", msg)
}

// Info prints an info line.
func Info(msg string) {
	fmt.Printf("  ℹ %s\n", msg)
}

// Warn prints a warning line.
func Warn(msg string) {
	fmt.Printf("  ⚠ %s\n", msg)
}

// Error prints an error-marked line.
func Error(msg string) {
	fmt.Printf("  ✖ %s\n", msg)
}
