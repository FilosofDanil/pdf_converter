package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"baliance.com/gooxml/document"
	"github.com/ledongthuc/pdf"
)

func main() {
	input := flag.String("in", "", "Path to input PDF file")
	output := flag.String("out", "", "Path to output DOCX file (optional)")
	flag.Parse()

	if strings.TrimSpace(*input) == "" {
		exitWithError(errors.New("missing required -in flag"))
	}

	inPath := filepath.Clean(*input)
	if strings.ToLower(filepath.Ext(inPath)) != ".pdf" {
		exitWithError(fmt.Errorf("input must be a .pdf file: %s", inPath))
	}

	outPath := strings.TrimSpace(*output)
	if outPath == "" {
		base := strings.TrimSuffix(filepath.Base(inPath), filepath.Ext(inPath))
		outPath = filepath.Join(filepath.Dir(inPath), base+".docx")
	}
	if strings.ToLower(filepath.Ext(outPath)) != ".docx" {
		exitWithError(fmt.Errorf("output must be a .docx file: %s", outPath))
	}

	pages, err := extractPagesText(inPath)
	if err != nil {
		exitWithError(fmt.Errorf("failed to read PDF: %w", err))
	}
	if len(pages) == 0 {
		exitWithError(errors.New("pdf has no extractable text pages"))
	}

	if err := writeDocx(outPath, pages); err != nil {
		exitWithError(fmt.Errorf("failed to write DOCX: %w", err))
	}

	fmt.Printf("Converted successfully:\n  PDF:  %s\n  DOCX: %s\n", inPath, outPath)
}

func extractPagesText(pdfPath string) ([]string, error) {
	file, reader, err := pdf.Open(pdfPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	total := reader.NumPage()
	if total == 0 {
		return nil, nil
	}

	pages := make([]string, 0, total)
	for i := 1; i <= total; i++ {
		page := reader.Page(i)
		if page.V.IsNull() {
			continue
		}

		text, err := page.GetPlainText(nil)
		if err != nil {
			return nil, fmt.Errorf("page %d: %w", i, err)
		}
		pages = append(pages, strings.TrimSpace(text))
	}

	return pages, nil
}

func writeDocx(path string, pages []string) error {
	doc := document.New()

	for idx, pageText := range pages {
		if idx > 0 {
			doc.AddParagraph().AddRun().AddBreak()
			doc.AddParagraph().AddRun().AddText(fmt.Sprintf("----- Page %d -----", idx+1))
		}

		scanner := bufio.NewScanner(strings.NewReader(pageText))
		for scanner.Scan() {
			line := scanner.Text()
			p := doc.AddParagraph()
			p.AddRun().AddText(line)
		}
		if err := scanner.Err(); err != nil {
			return err
		}

		if strings.TrimSpace(pageText) == "" {
			doc.AddParagraph().AddRun().AddText(" ")
		}
	}

	return doc.SaveToFile(path)
}

func exitWithError(err error) {
	fmt.Fprintf(os.Stderr, "Error: %v\n\n", err)
	fmt.Fprintln(os.Stderr, "Usage: go run . -in input.pdf [-out output.docx]")
	os.Exit(1)
}
