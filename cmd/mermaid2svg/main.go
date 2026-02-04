// mermaid2svg converts Mermaid diagrams to SVG.
//
// Usage:
//
//	mermaid2svg input.mmd                    # outputs to input.svg
//	mermaid2svg input.mmd -o output.svg      # outputs to output.svg
//	mermaid2svg -o output.svg < input.mmd    # reads from stdin
//	echo "graph TD; A-->B" | mermaid2svg     # outputs to stdout
//
// Note: Uses mermaid-rs-renderer which supports most but not all Mermaid
// syntax. Some advanced features like decision diamonds with multiple
// labeled edges may not render correctly.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	mermaid "github.com/riclib/mermaid-rs-go"
)

func main() {
	output := flag.String("o", "", "output file (default: input with .svg extension, or stdout if reading from stdin)")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options] [input.mmd]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Converts Mermaid diagrams to SVG.\n\n")
		fmt.Fprintf(os.Stderr, "Examples:\n")
		fmt.Fprintf(os.Stderr, "  %s diagram.mmd              # outputs to diagram.svg\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s diagram.mmd -o out.svg   # outputs to out.svg\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s < diagram.mmd > out.svg  # stdin to stdout\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  echo \"graph TD; A-->B\" | %s\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	var input []byte
	var err error
	var inputFile string

	if flag.NArg() > 0 {
		// Read from file
		inputFile = flag.Arg(0)
		input, err = os.ReadFile(inputFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading %s: %v\n", inputFile, err)
			os.Exit(1)
		}
	} else {
		// Read from stdin
		input, err = io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading stdin: %v\n", err)
			os.Exit(1)
		}
	}

	if len(strings.TrimSpace(string(input))) == 0 {
		fmt.Fprintf(os.Stderr, "Error: empty input\n")
		os.Exit(1)
	}

	// Render
	svg, err := mermaid.Render(string(input))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error rendering diagram: %v\n", err)
		os.Exit(1)
	}

	// Determine output destination
	outputFile := *output
	if outputFile == "" && inputFile != "" {
		// Default: replace extension with .svg
		ext := filepath.Ext(inputFile)
		if ext != "" {
			outputFile = strings.TrimSuffix(inputFile, ext) + ".svg"
		} else {
			outputFile = inputFile + ".svg"
		}
	}

	if outputFile != "" {
		// Write to file
		if err := os.WriteFile(outputFile, svg, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing %s: %v\n", outputFile, err)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "Written to %s (%d bytes)\n", outputFile, len(svg))
	} else {
		// Write to stdout
		os.Stdout.Write(svg)
	}
}
