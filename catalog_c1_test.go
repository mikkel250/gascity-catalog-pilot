package main

import (
	"bytes"
	"testing"
)

func TestCatalogC1(t *testing.T) {
	t.Run("C1.1", func(t *testing.T) {
		if !validCatalogCode("AA-123") {
			t.Error(`validCatalogCode("AA-123") = false, want true`)
		}
		if validCatalogCode("aa-123") {
			t.Error(`validCatalogCode("aa-123") = true, want false`)
		}
		if validCatalogCode("AA-1234") {
			t.Error(`validCatalogCode("AA-1234") = true, want false`)
		}
	})

	t.Run("C1.2", func(t *testing.T) {
		var out, errOut bytes.Buffer
		if got := run([]string{"AA-123"}, &out, &errOut); got != 0 {
			t.Errorf(`run(["AA-123"]) = %d, want 0`, got)
		}
		if got := out.String(); got != "AA-123\n" {
			t.Errorf("stdout = %q, want %q", got, "AA-123\n")
		}
		if got := errOut.String(); got != "" {
			t.Errorf("stderr = %q, want empty", got)
		}

		var invalidOut, invalidErrOut bytes.Buffer
		if got := run([]string{"aa-123"}, &invalidOut, &invalidErrOut); got != 1 {
			t.Errorf(`run(["aa-123"]) = %d, want 1`, got)
		}
		if got := invalidOut.String(); got != "" {
			t.Errorf("stdout = %q, want empty", got)
		}
		if got := invalidErrOut.String(); got != "invalid catalog code: expected AA-123\n" {
			t.Errorf("stderr = %q, want %q", got, "invalid catalog code: expected AA-123\n")
		}
	})

	t.Run("C1.3", func(t *testing.T) {
		var out, errOut bytes.Buffer
		if got := run(nil, &out, &errOut); got != 2 {
			t.Errorf("run(nil) = %d, want 2", got)
		}
		if got := out.String(); got != "" {
			t.Errorf("stdout = %q, want empty", got)
		}
		if got := errOut.String(); got != "usage: catalog-check CODE\n" {
			t.Errorf("stderr = %q, want %q", got, "usage: catalog-check CODE\n")
		}

		var extraOut, extraErrOut bytes.Buffer
		if got := run([]string{"AA-123", "BB-456"}, &extraOut, &extraErrOut); got != 2 {
			t.Errorf(`run(["AA-123", "BB-456"]) = %d, want 2`, got)
		}
		if got := extraOut.String(); got != "" {
			t.Errorf("stdout = %q, want empty", got)
		}
		if got := extraErrOut.String(); got != "usage: catalog-check CODE\n" {
			t.Errorf("stderr = %q, want %q", got, "usage: catalog-check CODE\n")
		}
	})
}
