package main

import "github.com/01-edu/z01"

func QuadB(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}
	for row := 1; row <= y; row++ {
		for col := 1; col <= x; col++ {
			isTopRow    := row == 1
			isBottomRow := row == y
			isLeftCol   := col == 1
			isRightCol  := col == x

			if isTopRow && isLeftCol {
				z01.PrintRune('/')
			} else if isTopRow && isRightCol {
				z01.PrintRune('\\')
			} else if isBottomRow && isLeftCol {
				z01.PrintRune('\\')
			} else if isBottomRow && isRightCol {
				z01.PrintRune('/')
			} else if isTopRow || isBottomRow {
				z01.PrintRune('*')
			} else if isLeftCol || isRightCol {
				z01.PrintRune('*')
			} else {
				z01.PrintRune(' ')
			}
		}
		z01.PrintRune('\n')
	}
}