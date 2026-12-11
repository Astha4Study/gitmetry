package ui

import (
	"strings"
	"testing"
)

func TestOptionDefaults(t *testing.T) {
	opt := Option{Label: "One", Data: 42}
	if opt.Label != "One" {
		t.Errorf("expected label One, got %q", opt.Label)
	}
	if opt.Data != 42 {
		t.Errorf("expected Data 42, got %v", opt.Data)
	}
}

func TestFallbackSelectValid(t *testing.T) {
	selected := 0
	options := []Option{
		{Label: "One", Action: func() { selected = 1 }},
		{Label: "Two", Action: func() { selected = 2 }},
		{Label: "Three", Action: func() { selected = 3 }},
	}

	opt, ok := fallbackSelect(strings.NewReader("2\n"), "Choose", options)
	if !ok {
		t.Fatal("expected selection to succeed")
	}
	if opt.Label != "Two" {
		t.Errorf("expected Two, got %q", opt.Label)
	}
	if selected != 2 {
		t.Errorf("expected action selected=2, got %d", selected)
	}
}

func TestFallbackSelectInvalid(t *testing.T) {
	_, ok := fallbackSelect(strings.NewReader("99\n"), "Choose", []Option{{Label: "One"}})
	if ok {
		t.Error("expected invalid selection to fail")
	}
}

func TestFallbackSelectNoInput(t *testing.T) {
	_, ok := fallbackSelect(strings.NewReader(""), "Choose", []Option{{Label: "One"}})
	if ok {
		t.Error("expected no input to fail")
	}
}

func TestFallbackSelectNonNumeric(t *testing.T) {
	_, ok := fallbackSelect(strings.NewReader("abc\n"), "Choose", []Option{{Label: "One"}})
	if ok {
		t.Error("expected non-numeric input to fail")
	}
}
