package main

import (
	"io"
	"strings"
)

func readRecords(input io.Reader) ([]string, error) {
	data, err := io.ReadAll(input)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, nil
	}

	text := string(data)
	records := strings.Split(text, "\n")
	endsWithLF := strings.HasSuffix(text, "\n")
	if endsWithLF {
		records = records[:len(records)-1]
	}
	for i, record := range records {
		hasLF := i < len(records)-1 || endsWithLF
		if hasLF && strings.HasSuffix(record, "\r") {
			records[i] = strings.TrimSuffix(record, "\r")
		}
	}
	return records, nil
}
