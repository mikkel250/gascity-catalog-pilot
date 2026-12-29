package main

import (
	"bytes"
	"os"
	"testing"
)

func TestCatalogC5(t *testing.T) {
	t.Run("C5.1 help prints full usage without reading stdin", func(t *testing.T) {
		stdin, err := os.CreateTemp(t.TempDir(), "catalog-c5-stdin-*")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := stdin.WriteString("AA-123\n"); err != nil {
			t.Fatal(err)
		}
		if _, err := stdin.Seek(0, 0); err != nil {
			t.Fatal(err)
		}

		originalStdin := os.Stdin
		os.Stdin = stdin
		t.Cleanup(func() {
			os.Stdin = originalStdin
			_ = stdin.Close()
		})

		var out, errOut bytes.Buffer
		if code := run([]string{"--help"}, &out, &errOut); code != 0 {
			t.Errorf("run returned %d, want 0", code)
		}
		if got, want := out.String(), "usage: catalog-check CODE\n       catalog-check --batch\n"; got != want {
			t.Errorf("stdout = %q, want %q", got, want)
		}
		if got := errOut.String(); got != "" {
			t.Errorf("stderr = %q, want empty", got)
		}
		if offset, err := stdin.Seek(0, 1); err != nil {
			t.Errorf("checking stdin offset: %v", err)
		} else if offset != 0 {
			t.Errorf("stdin offset = %d, want 0", offset)
		}
	})

	t.Run("C5.2 help with an extra argument prints error usage", func(t *testing.T) {
		var out, errOut bytes.Buffer
		if code := run([]string{"--help", "extra"}, &out, &errOut); code != 2 {
			t.Errorf("run returned %d, want 2", code)
		}
		if got := out.String(); got != "" {
			t.Errorf("stdout = %q, want empty", got)
		}
		if got, want := errOut.String(), "usage: catalog-check CODE\n"; got != want {
			t.Errorf("stderr = %q, want %q", got, want)
		}
	})
}
