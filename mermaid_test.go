package mermaid

import (
	"strings"
	"testing"
)

func TestRenderSimpleFlowchart(t *testing.T) {
	diagram := `graph TD
    A[Start] --> B[Process]
    B --> C[End]`

	svg, err := Render(diagram)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if !strings.Contains(string(svg), "<svg") {
		t.Error("Result doesn't contain SVG tag")
	}
}

func TestRenderSequenceDiagram(t *testing.T) {
	diagram := `sequenceDiagram
    Alice->>Bob: Hello Bob, how are you?
    Bob-->>Alice: Great!`

	svg, err := Render(diagram)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if !strings.Contains(string(svg), "<svg") {
		t.Error("Result doesn't contain SVG tag")
	}
}

func TestRenderToString(t *testing.T) {
	diagram := `graph LR
    A --> B`

	svg, err := RenderToString(diagram)
	if err != nil {
		t.Fatalf("RenderToString failed: %v", err)
	}

	if !strings.HasPrefix(svg, "<svg") && !strings.Contains(svg, "<svg") {
		t.Error("Result doesn't contain SVG tag")
	}
}

func TestRenderEmpty(t *testing.T) {
	_, err := Render("")
	if err == nil {
		t.Error("Expected error for empty diagram")
	}
}

func TestRenderInvalid(t *testing.T) {
	// Note: mermaid-rs-renderer is lenient and will produce SVG
	// even for malformed input, treating it as a simple text node.
	// This test verifies it doesn't crash on garbage input.
	svg, err := Render("this is not valid mermaid syntax at all!!!")
	if err != nil {
		// If it does error, that's acceptable too
		return
	}
	// If it succeeds, it should still be valid SVG
	if !strings.Contains(string(svg), "<svg") {
		t.Error("Result doesn't contain SVG tag")
	}
}

func BenchmarkRenderFlowchart(b *testing.B) {
	diagram := `graph TD
    A[Start] --> B[Process]
    B --> C[End]`

	for i := 0; i < b.N; i++ {
		_, err := Render(diagram)
		if err != nil {
			b.Fatal(err)
		}
	}
}
