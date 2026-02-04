// Package mermaid provides fast, in-process Mermaid diagram rendering.
// It wraps mermaid-rs-renderer (Rust) via cgo, avoiding browser dependencies.
package mermaid

/*
#cgo linux,amd64 LDFLAGS: -L${SRCDIR}/lib/linux_amd64 -lmermaid_renderer -lm -ldl -lpthread
#cgo darwin,amd64 LDFLAGS: -L${SRCDIR}/lib/darwin_amd64 -lmermaid_renderer -framework CoreFoundation -framework Security
#cgo darwin,arm64 LDFLAGS: -L${SRCDIR}/lib/darwin_arm64 -lmermaid_renderer -framework CoreFoundation -framework Security
#include <stdlib.h>
#include "mermaid.h"
*/
import "C"
import (
	"errors"
	"strings"
	"unsafe"
)

// Render converts a Mermaid diagram to SVG.
// Returns SVG as bytes or error if rendering fails.
func Render(diagram string) ([]byte, error) {
	if diagram == "" {
		return nil, errors.New("empty diagram")
	}

	cDiagram := C.CString(diagram)
	defer C.free(unsafe.Pointer(cDiagram))

	var outputLen C.size_t
	cResult := C.render_mermaid(cDiagram, &outputLen)
	if cResult == nil {
		return nil, errors.New("render failed: null result")
	}
	defer C.free_mermaid_string(cResult)

	// Copy to Go memory
	result := C.GoBytes(unsafe.Pointer(cResult), C.int(outputLen))

	// Check if it's an error message
	if strings.HasPrefix(string(result), "Error:") {
		return nil, errors.New(strings.TrimSpace(string(result[6:])))
	}

	return result, nil
}

// RenderToString is a convenience function that returns SVG as a string.
func RenderToString(diagram string) (string, error) {
	svg, err := Render(diagram)
	if err != nil {
		return "", err
	}
	return string(svg), nil
}
