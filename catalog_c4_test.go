package main

import (
	"bytes"
	"os"
	"testing"
)

func TestCatalogC4(t *testing.T) {
	setStdin := func(t *testing.T, input string) {
		t.Helper()

		file, err := os.CreateTemp(t.TempDir(), "catalog-batch-")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.WriteString(input); err != nil {
			t.Fatal(err)
		}
		if _, err := file.Seek(0, 0); err != nil {
			t.Fatal(err)
		}

		originalStdin := os.Stdin
		os.Stdin = file
		t.Cleanup(func() {
			os.Stdin = originalStdin
			_ = file.Close()
		})
	}

	t.Run("C4.1 batch stops on invalid code with line number", func(t *testing.T) {
		setStdin(t, "AA-123\ninvalid\n")

		var out, errOut bytes.Buffer
		if got := run([]string{"--batch"}, &out, &errOut); got != 1 {
			t.Errorf("run() = %d, want 1", got)
		}
		if got, want := out.String(), "AA-123\n"; got != want {
			t.Errorf("stdout = %q, want %q", got, want)
		}
		if got, want := errOut.String(), "line 2: invalid catalog code \"invalid\"\n"; got != want {
			t.Errorf("stderr = %q, want %q", got, want)
		}
	})

	t.Run("C4.2 batch accepts valid input", func(t *testing.T) {
		setStdin(t, "AA-123\n")

		var out, errOut bytes.Buffer
		if got := run([]string{"--batch"}, &out, &errOut); got != 0 {
			t.Errorf("run() = %d, want 0", got)
		}
		if got, want := out.String(), "AA-123\n"; got != want {
			t.Errorf("stdout = %q, want %q", got, want)
		}
		if got := errOut.String(); got != "" {
			t.Errorf("stderr = %q, want empty", got)
		}
	})

	t.Run("C4.3 invalid argument forms report usage or validation error", func(t *testing.T) {
		var out, errOut bytes.Buffer
		if got := run([]string{"--batch", "extra"}, &out, &errOut); got != 2 {
			t.Errorf("run(--batch extra) = %d, want 2", got)
		}
		if got := out.String(); got != "" {
			t.Errorf("stdout for --batch extra = %q, want empty", got)
		}
		if got, want := errOut.String(), "usage: catalog-check CODE\n"; got != want {
			t.Errorf("stderr for --batch extra = %q, want %q", got, want)
		}

		out.Reset()
		errOut.Reset()
		if got := run([]string{"--Batch"}, &out, &errOut); got != 1 {
			t.Errorf("run(--Batch) = %d, want 1", got)
		}
		if got := out.String(); got != "" {
			t.Errorf("stdout for --Batch = %q, want empty", got)
		}
		if got, want := errOut.String(), "invalid catalog code: expected AA-123\n"; got != want {
			t.Errorf("stderr for --Batch = %q, want %q", got, want)
		}
	})

	t.Run("single code behavior remains unchanged", func(t *testing.T) {
		var out, errOut bytes.Buffer
		if got := run([]string{"AA-123"}, &out, &errOut); got != 0 {
			t.Errorf("run(AA-123) = %d, want 0", got)
		}
		if got, want := out.String(), "AA-123\n"; got != want {
			t.Errorf("stdout = %q, want %q", got, want)
		}
		if got := errOut.String(); got != "" {
			t.Errorf("stderr = %q, want empty", got)
		}
	})
}
