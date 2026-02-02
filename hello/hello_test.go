package main

import "testing"

func TestHello(t *testing.T) {
	got := Hello("yamuna")
	want := "Hello, yamuna"

	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}