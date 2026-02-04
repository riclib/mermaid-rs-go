#ifndef MERMAID_H
#define MERMAID_H

#include <stddef.h>

// Renders Mermaid diagram to SVG
// Returns allocated string, caller must free with free_mermaid_string
char* render_mermaid(const char* input, size_t* output_len);

// Frees string returned by render_mermaid
void free_mermaid_string(char* s);

#endif
