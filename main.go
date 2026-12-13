package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var version = "dev"

func count(text string) (int, int, int) {
	lines := strings.Count(text, "\n")
	if len(text) > 0 && !strings.HasSuffix(text, "\n") {
		lines++
	}
	return lines, len(strings.Fields(text)), len([]rune(text))
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: quill [--version] FILE")
		os.Exit(2)
	}
	if os.Args[1] == "--version" {
		fmt.Println("quill", version)
		return
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	l, wd, c := count(string(data))
	fmt.Fprintf(w, "%d lines, %d words, %d characters\n", l, wd, c)
}

func TestCountEmpty(t *testing.T) {
	l, w, c := count("")
	if l != 0 || w != 0 || c != 0 {
		t.Fatalf("got %d %d %d, l, w, c")
	 }
}

