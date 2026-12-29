package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestCatalogC3(t *testing.T) {
	t.Run("C3.1 reports invalid records and continues", func(t *testing.T) {
		var out, errOut bytes.Buffer

		got := runBatch(strings.NewReader("AA-123\ninvalid\n\nZZ-999"), &out, &errOut)

		if got != 1 {
			t.Errorf("runBatch() = %d, want 1", got)
		}
		if got, want := out.String(), "AA-123\nZZ-999\n"; got != want {
			t.Errorf("stdout = %q, want %q", got, want)
		}
		if got, want := errOut.String(), "line 2: invalid catalog code \"invalid\"\nline 3: invalid catalog code \"\"\n"; got != want {
			t.Errorf("stderr = %q, want %q", got, want)
		}
	})

	t.Run("C3.2 handles valid and empty batches", func(t *testing.T) {
		var out, errOut bytes.Buffer
		if got := runBatch(strings.NewReader("AB-456\n"), &out, &errOut); got != 0 {
			t.Errorf("valid batch status = %d, want 0", got)
		}
		if got, want := out.String(), "AB-456\n"; got != want {
			t.Errorf("valid batch stdout = %q, want %q", got, want)
		}
		if got := errOut.String(); got != "" {
			t.Errorf("valid batch stderr = %q, want empty", got)
		}

		var emptyOut, emptyErrOut bytes.Buffer
		if got := runBatch(strings.NewReader(""), &emptyOut, &emptyErrOut); got != 0 {
			t.Errorf("empty batch status = %d, want 0", got)
		}
		if got := emptyOut.String(); got != "" {
			t.Errorf("empty batch stdout = %q, want empty", got)
		}
		if got := emptyErrOut.String(); got != "" {
			t.Errorf("empty batch stderr = %q, want empty", got)
		}
	})

	t.Run("C3.3 ignores an unfinished record after a read error", func(t *testing.T) {
		var out, errOut bytes.Buffer
		input := &dataThenErrorReader{
			data: []byte("AA-123\nBB-456"),
			err:  errors.New("read failed"),
		}

		if got := runBatch(input, &out, &errOut); got != 1 {
			t.Errorf("runBatch() = %d, want 1", got)
		}
		if got, want := out.String(), "AA-123\n"; got != want {
			t.Errorf("stdout = %q, want %q", got, want)
		}
		if strings.Contains(errOut.String(), "invalid catalog code") {
			t.Errorf("stderr reports an invalid record after read error: %q", errOut.String())
		}
	})

	t.Run("C3.4 stops after the first stdout write fails", func(t *testing.T) {
		out := &failingWriter{}
		var errOut bytes.Buffer

		if got := runBatch(strings.NewReader("AA-123\nBB-456\nbad\n"), out, &errOut); got != 1 {
			t.Errorf("runBatch() = %d, want 1", got)
		}
		if out.writes != 1 {
			t.Errorf("stdout write attempts = %d, want 1", out.writes)
		}
		if strings.Contains(errOut.String(), "invalid catalog code") {
			t.Errorf("stderr reports a later invalid record: %q", errOut.String())
		}
	})

	t.Run("C3.5 stops after the first stderr write fails", func(t *testing.T) {
		var out bytes.Buffer
		errOut := &failingWriter{}

		if got := runBatch(strings.NewReader("bad\nZZ-999\n"), &out, errOut); got != 1 {
			t.Errorf("runBatch() = %d, want 1", got)
		}
		if got := out.String(); got != "" {
			t.Errorf("stdout = %q, want empty", got)
		}
	})
}

type dataThenErrorReader struct {
	data []byte
	err  error
}

func (r *dataThenErrorReader) Read(p []byte) (int, error) {
	if len(r.data) > 0 {
		n := copy(p, r.data)
		r.data = r.data[n:]
		return n, nil
	}
	return 0, r.err
}

type failingWriter struct {
	writes int
}

func (w *failingWriter) Write([]byte) (int, error) {
	w.writes++
	return 0, errors.New("write failed")
}

var _ io.Reader = (*dataThenErrorReader)(nil)
