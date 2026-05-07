package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func makeQuad(x, y int, tl, tr, bl, br, h, v rune) string {
	var sb strings.Builder
	for i := 1; i <= y; i++ {
		for j := 1; j <= x; j++ {
			switch {
			case i == 1 && j == 1:   sb.WriteRune(tl)
			case i == 1 && j == x:   sb.WriteRune(tr)
			case i == y && j == 1:   sb.WriteRune(bl)
			case i == y && j == x:   sb.WriteRune(br)
			case i == 1 || i == y:   sb.WriteRune(h)
			case j == 1 || j == x:   sb.WriteRune(v)
			default:                  sb.WriteRune(' ')
			}
		}
		sb.WriteRune('\n')
	}
	return sb.String()
}

func main() {
	bytes, err := io.ReadAll(os.Stdin)
	if err != nil || len(bytes) == 0 {
		fmt.Println("Not a quad function")
		return
	}

	input := string(bytes)
	lines := strings.Split(strings.TrimRight(input, "\n"), "\n")
	y, x := len(lines), len(lines[0])

	for _, line := range lines {
		if len(line) != x || x == 0 || y == 0 {
			fmt.Println("Not a quad function")
			return
		}
	}

	quads := []struct {
		name         string
		tl, tr, bl, br, h, v rune
	}{
		{"quadA", 'o', 'o',  'o',  'o',  '-', '|'},
		{"quadB", '/', '\\', '\\', '/',  '*', '*'},
		{"quadC", 'A', 'A',  'C',  'C',  'B', 'B'},
		{"quadD", 'A', 'C',  'A',  'C',  'B', 'B'},
		{"quadE", 'A', 'C',  'C',  'A',  'B', 'B'},
	}

	var matches []string
	for _, q := range quads {
		if input == makeQuad(x, y, q.tl, q.tr, q.bl, q.br, q.h, q.v) {
			matches = append(matches, fmt.Sprintf("[%s] [%d] [%d]", q.name, x, y))
		}
	}

	if len(matches) == 0 {
		fmt.Println("Not a quad function")
	} else {
		fmt.Println(strings.Join(matches, " || "))
	}
}