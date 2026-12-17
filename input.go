package main

import (
	"bufio"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

const prompt = "Pokedex > "

// commandHistory remembers the lines the user has typed so the up/down arrow
// keys can cycle through them. pos == len(items) means "editing a brand new
// line"; anything lower is showing items[pos].
type commandHistory struct {
	items []string
	pos   int
	draft string
}

func (h *commandHistory) reset() {
	h.pos = len(h.items)
	h.draft = ""
}

// add records a line. Empty lines and consecutive duplicates are skipped so
// pressing up twice on "map" doesn't give you "map" twice in a row.
func (h *commandHistory) add(line string) {
	if line == "" {
		return
	}
	if n := len(h.items); n > 0 && h.items[n-1] == line {
		return
	}
	h.items = append(h.items, line)
	h.reset()
}

// up moves to an older entry. current is what is on screen right now, stashed
// as the draft so the user can walk back down to it later.
func (h *commandHistory) up(current string) (string, bool) {
	if h.pos == 0 {
		return current, false
	}
	if h.pos == len(h.items) {
		h.draft = current
	}
	h.pos--
	return h.items[h.pos], true
}

// down moves towards the newest entry, eventually landing back on the draft.
func (h *commandHistory) down() (string, bool) {
	if h.pos >= len(h.items) {
		return "", false
	}
	h.pos++
	if h.pos == len(h.items) {
		return h.draft, true
	}
	return h.items[h.pos], true
}

// lineReader reads one line at a time from in, handling backspace, Ctrl+C,
// Ctrl+D and arrow-key history when in is a terminal.
type lineReader struct {
	br     *bufio.Reader
	out    io.Writer
	termFd int // -1 when the input is not a terminal (piped input, tests)
	hist   commandHistory
}

func newLineReader(in *os.File, out io.Writer) *lineReader {
	fd := int(in.Fd())
	if !term.IsTerminal(fd) {
		fd = -1
	}
	return &lineReader{br: bufio.NewReader(in), out: out, termFd: fd}
}

func (lr *lineReader) write(s string) {
	io.WriteString(lr.out, s)
}

// readLine returns the next line the user typed. It returns io.EOF on Ctrl+D
// or when the input stream ends.
func (lr *lineReader) readLine() (string, error) {
	interactive := lr.termFd >= 0
	if interactive {
		state, err := term.MakeRaw(lr.termFd)
		if err != nil {
			return "", err
		}
		// Restored on return, so commands run (and the program can exit)
		// with the terminal back in its normal state.
		defer term.Restore(lr.termFd, state)
		lr.write(prompt)
	}

	lr.hist.reset()
	var buf []rune

	for {
		r, _, err := lr.br.ReadRune()
		if err != nil {
			// A final line with no trailing newline still counts.
			if len(buf) > 0 {
				return string(buf), nil
			}
			return "", err
		}

		switch {
		case r == '\r' || r == '\n':
			if interactive {
				lr.write("\r\n")
			}
			line := strings.TrimSpace(string(buf))
			lr.hist.add(line)
			return line, nil

		case r == 3: // Ctrl+C cancels the current line
			if interactive {
				lr.write("^C\r\n")
			}
			return "", nil

		case r == 4 && len(buf) == 0: // Ctrl+D on an empty line exits
			if interactive {
				lr.write("\r\n")
			}
			return "", io.EOF

		case r == 127 || r == 8: // backspace
			if len(buf) > 0 {
				buf = buf[:len(buf)-1]
				lr.redraw(buf, interactive)
			}

		case r == 27: // escape sequence, e.g. ESC [ A for the up arrow
			key, ok := lr.readEscape()
			if !ok {
				continue
			}
			var (
				line  string
				moved bool
			)
			switch key {
			case 'A':
				line, moved = lr.hist.up(string(buf))
			case 'B':
				line, moved = lr.hist.down()
			}
			if moved {
				buf = []rune(line)
				lr.redraw(buf, interactive)
			}

		case r >= 32 && r != 127: // printable characters
			buf = append(buf, r)
			lr.redraw(buf, interactive)
		}
	}
}

// readEscape consumes the remainder of an ANSI escape sequence and returns its
// final byte, e.g. 'A' for ESC [ A. The loop skips parameter bytes like the
// "1 ; 5" in Ctrl+Arrow sequences so they never leak into the input line.
func (lr *lineReader) readEscape() (rune, bool) {
	r, _, err := lr.br.ReadRune()
	if err != nil || r != '[' {
		return 0, false
	}
	for i := 0; i < 16; i++ {
		r, _, err = lr.br.ReadRune()
		if err != nil {
			return 0, false
		}
		if r >= 0x40 && r <= 0x7e {
			return r, true
		}
	}
	return 0, false
}

// redraw rewrites the whole prompt line. \r returns to column 0 and ESC [ 2K
// erases the line, so a shorter replacement never leaves stale characters.
func (lr *lineReader) redraw(buf []rune, interactive bool) {
	if !interactive {
		return
	}
	lr.write("\r\033[2K" + prompt + string(buf))
}
