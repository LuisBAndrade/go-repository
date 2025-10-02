package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

func writeCSVReport(pages map[string]PageData, w io.Writer) error {
	writer := csv.NewWriter(w)
	defer writer.Flush()

	err := writer.Write([]string{"page_url", "h1", "first_paragraph", "outgoing_link_urls", "image_urls"})
	if err != nil {
		return fmt.Errorf("couldn't write header: %w", err)
	}

	for _, page := range pages {
		row := []string{
			page.URL,
			page.H1,
			strings.Join(page.OutgoingLinks, ";"),
			strings.Join(page.ImageURLs, ";"),
		}
		if err := writer.Write(row); err != nil {
			return fmt.Errorf("couldn't write row: %w", err)
		}
	}

	return nil 
}