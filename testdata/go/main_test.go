package main

import "testing"

func TestGreeting(t *testing.T) {
	if got, want := greeting("Cadoles"), "Hello, Cadoles!"; got != want {
		t.Errorf("greeting() = %q, want %q", got, want)
	}
}

// Shows in the summary of the test job of the go workflow.
func TestSkipped(t *testing.T) {
	t.Skip("skipped on purpose")
}
