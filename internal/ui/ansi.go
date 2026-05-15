package ui

import (
	"fmt"
	"io"
)

const (
	ansiHideCursor = "\x1b[?25l"
	ansiShowCursor = "\x1b[?25h"
	ansiClearLine  = "\r\033[K"
	ansiMoveUp     = "\033[%dA"
	ansiMoveDown   = "\033[%dB"
)

func hideCursor(w io.Writer) {
	fmt.Fprint(w, ansiHideCursor)
}

func showCursor(w io.Writer) {
	fmt.Fprint(w, ansiShowCursor)
}

func clearLine(w io.Writer) {
	fmt.Fprint(w, ansiClearLine)
}

func moveUp(w io.Writer, n int) {
	if n > 0 {
		fmt.Fprintf(w, ansiMoveUp, n)
	}
}

func moveDown(w io.Writer, n int) {
	if n > 0 {
		fmt.Fprintf(w, ansiMoveDown, n)
	}
}

func renderLine(w io.Writer, s string) {
	clearLine(w)
	fmt.Fprint(w, s)
}

func finishLine(w io.Writer, s string) {
	renderLine(w, s)
	fmt.Fprint(w, "\r\n")
}

func clearLines(w io.Writer, n int) {
	if n <= 0 {
		return
	}
	moveUp(w, n)

	for i := range n {
		clearLine(w)

		if i < n-1 {
			moveDown(w, 1)
		}
	}

	if n > 1 {
		moveUp(w, n-1)
	}
}
