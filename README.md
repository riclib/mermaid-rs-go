# mermaid-rs-go

Fast, in-process Mermaid diagram rendering for Go via Rust FFI.

## Features

- **Fast**: Renders diagrams in milliseconds (vs seconds with browser-based solutions)
- **No dependencies**: No Node.js, Puppeteer, or browser required at runtime
- **Simple API**: Single `Render(string) ([]byte, error)` function
- **Cross-platform**: Pre-compiled libraries for Linux and macOS (amd64/arm64)

## Installation

```bash
go get github.com/riclib/mermaid-rs-go
```

## Usage

```go
package main

import (
    "fmt"
    "log"

    mermaid "github.com/riclib/mermaid-rs-go"
)

func main() {
    diagram := `graph TD
        A[Start] --> B[Process]
        B --> C[End]`

    svg, err := mermaid.Render(diagram)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(string(svg))
}
```

## CLI Tool

A command-line converter is included:

```bash
# Build
go build -o mermaid2svg ./cmd/mermaid2svg

# Usage
mermaid2svg diagram.mmd              # outputs to diagram.svg
mermaid2svg diagram.mmd -o out.svg   # outputs to out.svg
echo "graph TD; A-->B" | mermaid2svg # outputs to stdout
```

## Supported Diagram Types

Most Mermaid diagram types are supported:

- Flowcharts
- Sequence diagrams
- Class diagrams
- State diagrams
- Entity Relationship diagrams
- Gantt charts
- Pie charts

**Known limitations**: The underlying `mermaid-rs-renderer` is still maturing. Some advanced features like decision diamonds (`{}`) with multiple labeled edges may not render correctly.

## Performance

Typical rendering times on Apple M1:

| Diagram Type | Complexity | Time |
|--------------|------------|------|
| Flowchart    | Simple     | ~2ms |
| Flowchart    | Complex    | ~5ms |
| Sequence     | Simple     | ~3ms |
| Class        | Medium     | ~4ms |

## Building from Source

### Prerequisites

- Go 1.23+
- Rust toolchain (install via [rustup](https://rustup.rs/))

### Build Steps

```bash
# Clone the repository
git clone https://github.com/riclib/mermaid-rs-go.git
cd mermaid-rs-go

# Build the Rust library
cd rust
./build.sh
cd ..

# Run tests
go test -v
```

### Cross-Compilation

To build for other platforms:

```bash
# macOS arm64 to x86_64
rustup target add x86_64-apple-darwin
cargo build --release --target x86_64-apple-darwin
cp target/x86_64-apple-darwin/release/libmermaid_renderer.a ../lib/darwin_amd64/

# For Linux from macOS (using zig as cross-compiler)
brew install zig
cargo install cargo-zigbuild
rustup target add x86_64-unknown-linux-gnu
cargo zigbuild --release --target x86_64-unknown-linux-gnu
cp target/x86_64-unknown-linux-gnu/release/libmermaid_renderer.a ../lib/linux_amd64/
```

## Platform Support

| Platform       | Architecture | Status |
|----------------|--------------|--------|
| macOS          | arm64        | ✅     |
| macOS          | amd64        | ✅     |
| Linux          | amd64        | ✅     |
| Linux          | arm64        | 🚧     |
| Windows        | amd64        | 🚧     |

## How It Works

This library wraps [mermaid-rs-renderer](https://crates.io/crates/mermaid-rs-renderer), a pure Rust implementation that uses resvg and typst for rendering. The Rust code is compiled to a static library and linked via cgo.

## License

MIT

## Credits

- [mermaid-rs-renderer](https://github.com/mermaid-rs/mermaid-rs) - The Rust rendering engine
- [Mermaid](https://mermaid.js.org/) - The diagram syntax
