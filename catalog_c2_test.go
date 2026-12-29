package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestCatalogC2(t *testing.T) {
	t.Run("splits records and removes one CR before LF", func(t *testing.T) {
		got, err := readRecords(strings.NewReader("AA-123\r\n\ninvalid\r\r\nZZ-999"))
		if err != nil {
			t.Fatalf("readRecords() error = %v, want nil", err)
		}

		want := []string{"AA-123", "", "invalid\r", "ZZ-999"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("readRecords() = %#v, want %#v", got, want)
		}
	})

	t.Run("empty input has no records", func(t *testing.T) {
		got, err := readRecords(strings.NewReader(""))
		if err != nil {
			t.Fatalf("readRecords() error = %v, want nil", err)
		}
		if len(got) != 0 {
			t.Errorf("readRecords() = %#v, want no records", got)
		}
	})
}
