package pipeline

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"
)

type LogEntry struct {
	Line  string
	Level string
}

func parse(ctx context.Context, r io.Reader) chan LogEntry {
	entries := make(chan LogEntry)
	scanner := bufio.NewScanner(r)
	go func() {
		defer close(entries)
		for scanner.Scan() {
			line := scanner.Text()
			level := "INFO"
			if strings.Contains(line, "ERROR") {
				level = "ERROR"
			} else if strings.Contains(line, "WARN") {
				level = "WARN"
			}
			entry := LogEntry{Line: line, Level: level}
			select {
			case <-ctx.Done():
				return
			case entries <- entry:
			}
		}
		if err := scanner.Err(); err != nil {
			fmt.Println("scan error %w", err)
		}
	}()

	return entries
}

func filter(ctx context.Context, entries chan LogEntry, level string) chan LogEntry {
	result := make(chan LogEntry)
	go func() {
		defer close(result)
		for e := range entries {
			if e.Level != level {
				continue
			}
			select {
			case <-ctx.Done():
				return
			case result <- e:
			}
		}
	}()
	return result
}

func format(ctx context.Context, entries chan LogEntry) chan string {
	result := make(chan string)

	go func() {
		defer close(result)
		for e := range entries {
			select {
			case <-ctx.Done():
				return
			case result <- "[" + e.Level + "] " + e.Line:
			}
		}
	}()
	return result
}

func Process(ctx context.Context, r io.Reader, level string) []string {
	entriesChan := parse(ctx, r)
	filtered := filter(ctx, entriesChan, level)
	formated := format(ctx, filtered)
	results := []string{}

	for r := range formated {
		results = append(results, r)
	}

	return results
}
