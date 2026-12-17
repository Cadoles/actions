//go:build integration

package main

import "testing"

// Linted with the integration tag only, as projects pass it through the
// lint-build-tags input.
func TestGreetingIntegration(t *testing.T) {
	if greeting("") == "" {
		t.Error("greeting() is empty")
	}
}
