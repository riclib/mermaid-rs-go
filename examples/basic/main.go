package main

import (
	"fmt"
	"log"
	"os"

	mermaid "github.com/riclib/mermaid-rs-go"
)

func main() {
	// Simple flowchart example
	diagram := `graph TD
    A[Christmas] -->|Get money| B(Go shopping)
    B --> C{Let me think}
    C -->|One| D[Laptop]
    C -->|Two| E[iPhone]
    C -->|Three| F[Car]`

	svg, err := mermaid.Render(diagram)
	if err != nil {
		log.Fatalf("Failed to render diagram: %v", err)
	}

	// Write to file
	if err := os.WriteFile("output.svg", svg, 0644); err != nil {
		log.Fatalf("Failed to write SVG: %v", err)
	}

	fmt.Println("Successfully rendered diagram to output.svg")
	fmt.Printf("SVG size: %d bytes\n", len(svg))
}
