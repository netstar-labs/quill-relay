package codec

import (
	jsonv2 "encoding/json/v2"
	"errors"
	"io"
	"os"
	"syscall"
)

// MaxFile bounds what is read of a key file, a bindings file or an access
// file.
const MaxFile = 4 << 20

// ErrTooLarge reports that ReadLimited found more than its limit.
var ErrTooLarge = errors.New("too large")

// DecodeStrict reads one JSON value into v. It refuses an unknown field, a
// name that appears twice in one object, a name in another case and anything
// after the value: the files and bodies it reads decide who is trusted, and
// encoding/json would take the last of two values for one name without a word.
func DecodeStrict(b []byte, v any) error {
	return jsonv2.Unmarshal(b, v, jsonv2.RejectUnknownMembers(true))
}

// OpenFile opens a file to be read, and does not wait in the open. Opening a
// FIFO that has no writer for reading blocks until one comes, so a caller that
// opens first and tests the mode afterwards never reaches the test; with
// O_NONBLOCK the open returns at once and the caller's test of the opened
// file's mode refuses it. A regular file reads as it always did.
func OpenFile(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
}

// ReadLimited reads r to its end, or fails with ErrTooLarge if r holds more
// than limit bytes. It never reads more than limit+1.
func ReadLimited(r io.Reader, limit int) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, int64(limit)+1))
	if err != nil {
		return b, err
	}
	if len(b) > limit {
		return nil, ErrTooLarge
	}
	return b, nil
}
