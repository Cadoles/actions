package main

import "testing"

func TestGreeting(t *testing.T) {
	if got, want := greeting("Cadoles"), "Hello, Cadoles!"; got != want {
		t.Errorf("greeting() = %q, want %q", got, want)
	}
}
