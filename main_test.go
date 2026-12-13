package main

import "testing"

func TestCount(t *testing.T) {
	l, w, c := count("one two\nthree\n")
	if l != 2 || w != 3 || c != 14 {
		t.Fatalf("got %d %d %d", l, w, c)
	}
}

func TestCountNoTrailingNewline(t *testing.T) {
	l, w, _ := count("a b c")
	if l != 1 || w != 3 {
		t.Fatalf("got %d %d", l, w)
	}
}

func TestCountEmpty(t *testing.T) {
	l, w, c := count("")
	if l != 0 || w != 0 || c != 0 {
		t.Fatalf("got %d %d %d", l, w, c)
	 }
}
