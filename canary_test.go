package canary

import "testing"

func TestWho(t *testing.T) {
	if Who == "" {
		t.Error("it has no name")
	}
}
