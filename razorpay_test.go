package main

import "testing"

func TestSign(t *testing.T) {
	got := sign([]byte("The quick brown fox jumps over the lazy dog"), "key")
	want := "f7bc83f430538424b13298e6aa6fb143ef4d59a14946175997479dbc2d1a3cd8"

	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}