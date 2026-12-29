package main

import (
	"bufio"
	"fmt"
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

func runBatch(input io.Reader, stdout, stderr io.Writer) int {
	reader := bufio.NewReader(input)
	lineNumber := 0
	exitCode := 0

	writeOnce := func(writer io.Writer, text string) bool {
		n, err := io.WriteString(writer, text)
		return err == nil && n == len(text)
	}
	processRecord := func(record string) bool {
		lineNumber++
		if validCatalogCode(record) {
			return writeOnce(stdout, record+"\n")
		}

		exitCode = 1
		message := fmt.Sprintf("line %d: invalid catalog code %q\n", lineNumber, record)
		return writeOnce(stderr, message)
	}

	for {
		record, err := reader.ReadString('\n')
		if err == nil {
			record = strings.TrimSuffix(record, "\n")
			record = strings.TrimSuffix(record, "\r")
			if !processRecord(record) {
				return 1
			}
			continue
		}
		if err == io.EOF {
			if len(record) > 0 && !processRecord(record) {
				return 1
			}
			return exitCode
		}
		return 1
	}
}
