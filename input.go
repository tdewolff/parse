package parse

import (
	"io"
)

// Input is a buffered reader that allows peeking forward and shifting, taking an io.Reader.
// It keeps data in-memory until Free, taking a byte length, is called to move beyond the data.
type Input struct {
	buf   []byte
	pos   int // index in buf
	start int // index in buf
	err   error
}

// NewInput returns a new Input for a given io.Reader and uses io.ReadAll to read it into a byte slice.
// If the io.Reader implements Bytes, that is used instead.
func NewInput(r io.Reader) *Input {
	var b []byte
	if r != nil {
		if buffer, ok := r.(interface {
			Bytes() []byte
		}); ok {
			b = buffer.Bytes()
		} else {
			var err error
			b, err = io.ReadAll(r)
			if err != nil {
				return &Input{
					err: err,
				}
			}
		}
	}
	return NewInputBytes(b)
}

// NewInputString returns a new Input for a given string.
func NewInputString(s string) *Input {
	return NewInputBytes([]byte(s))
}

// NewInputBytes returns a new Input for a given byte slice.
func NewInputBytes(b []byte) *Input {
	return &Input{
		buf: b,
	}
}

// Restore is a no-op retained for backwards compatibility.
func (z *Input) Restore() {}

// Err returns the error returned from io.Reader or io.EOF when the end has been reached.
func (z *Input) Err() error {
	return z.PeekErr(0)
}

// PeekErr returns the error at position pos. When pos is zero, this is the same as calling Err().
func (z *Input) PeekErr(pos int) error {
	if z.err != nil {
		return z.err
	} else if len(z.buf) <= z.pos+pos {
		return io.EOF
	}
	return nil
}

// Peek returns the ith byte relative to the end position.
// Peek returns 0 when an error has occurred or past EOF, Err returns the error.
func (z *Input) Peek(pos int) byte {
	pos += z.pos
	if uint(pos) >= uint(len(z.buf)) { // uint for BCE
		return 0
	}
	return z.buf[pos]
}

// PeekRune returns the rune and rune length of the ith byte relative to the end position.
func (z *Input) PeekRune(pos int) (rune, int) {
	p := z.pos + pos
	if uint(p) >= uint(len(z.buf)) {
		return 0, 1
	}
	c := z.buf[p]
	if c < 0xC0 {
		return rune(c), 1
	}
	b := z.buf[p:]
	if len(b) < 2 {
		return rune(c), 1
	} else if c < 0xE0 || len(b) < 3 {
		return rune(c&0x1F)<<6 | rune(b[1]&0x3F), 2
	} else if c < 0xF0 || len(b) < 4 {
		return rune(c&0x0F)<<12 | rune(b[1]&0x3F)<<6 | rune(b[2]&0x3F), 3
	}
	return rune(c&0x07)<<18 | rune(b[1]&0x3F)<<12 | rune(b[2]&0x3F)<<6 | rune(b[3]&0x3F), 4
}

// Move advances the position.
func (z *Input) Move(n int) {
	z.pos += n
}

// MoveRune advances the position by the length of the current rune.
func (z *Input) MoveRune() {
	c := z.Peek(0)
	if c < 0xC0 {
		z.pos++
		return
	}
	n := 2
	if c >= 0xF0 {
		n = 4
	} else if c >= 0xE0 {
		n = 3
	}
	if rem := len(z.buf) - z.pos; n > rem {
		n = rem
	}
	z.pos += n
}

// Pos returns a mark to which can be rewinded.
func (z *Input) Pos() int {
	return z.pos - z.start
}

// Rewind rewinds the position to the given position.
func (z *Input) Rewind(pos int) {
	z.pos = z.start + pos
}

// Lexeme returns the bytes of the current selection.
func (z *Input) Lexeme() []byte {
	return z.buf[z.start:z.pos:z.pos]
}

// Skip collapses the position to the end of the selection.
func (z *Input) Skip() {
	z.start = z.pos
}

// Shift returns the bytes of the current selection and collapses the position to the end of the selection.
func (z *Input) Shift() []byte {
	b := z.buf[z.start:z.pos:z.pos]
	z.start = z.pos
	return b
}

// Offset returns the character position in the buffer.
func (z *Input) Offset() int {
	return z.pos
}

// Bytes returns the underlying buffer.
func (z *Input) Bytes() []byte {
	return z.buf[:len(z.buf):len(z.buf)]
}

// Len returns the length of the underlying buffer.
func (z *Input) Len() int {
	return len(z.buf)
}

// Reset resets position to the underlying buffer.
func (z *Input) Reset() {
	z.start = 0
	z.pos = 0
}
