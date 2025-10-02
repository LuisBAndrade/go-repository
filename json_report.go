package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

func writeJSONReport(pages map[string]PageData, w io.Writer) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", " ")
	if err := encoder.Encode(pages); err != nil {
		return fmt.Errorf("could not encode JSON:%w", err)
	}

	return nil
}

func saveJSONReportToFile(pages map[string]PageData, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("could not create file: %w", err)
	}
	defer file.Close()
	return writeJSONReport(pages, file)
}