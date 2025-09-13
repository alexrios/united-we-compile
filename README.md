# United We Compile

A demonstration project for the "United We Compile" talk at GopherCon India 25, showcasing CGO (C-Go interoperability) and cross-compilation using `zig cc`.

## Overview

This project demonstrates how different compilation toolchains work together:
- **Go** with CGO for C interoperability
- **Zig** as a cross-compilation toolchain
- **mise** for development environment management

The program calls C's `random()` and `srandom()` functions from Go code and displays a humorous message about "days since last CGO issues" - a playful nod to the complexities of cross-language compilation.

## Prerequisites

- [mise](https://mise.jdx.dev/) - Development tool version manager
- Or manually install:
  - Go 1.25.0
  - Zig 0.15.1 (for cross-compilation)
  - zls 0.15.0 (Zig Language Server, optional)

## Setup

1. Clone the repository:
```bash
git clone <repository-url>
cd united-we-compile
```

2. Install tools using mise:
```bash
mise install
```

## Usage

### Basic Run (Native)
```bash
# Using mise task
mise run gorun

# Or directly
go run main.go
```

### CGO-enabled Run
```bash
mise run goruncgo
```

### Build Examples

#### Native macOS Build
```bash
# Regular build
mise run mac:build

# CGO-enabled build
mise run mac:build:cgo
```

#### Cross-compilation to Linux
```bash
# Basic Linux build (It wont work intentionally)
mise run mac:build:linux

# Linux build with Zig cross-compiler (CGO-enabled)
mise run mac:build:linux:cgo
```

### Utility Tasks

#### View Source Code on terminal
```bash
mise run maingo
```

#### Check CGO Status
```bash
mise run cgo
```

#### Disable CGO
```bash
mise run cgo0
```

#### Check Binary Linking/Dependencies
```bash
# For macOS binary
mise run mac:check-link

# For Linux binary
mise run linux:check-link
```

## Technical Details

### CGO Integration
The project uses CGO to call C standard library functions:
- `C.random()` - Generate pseudo-random number
- `C.srandom()` - Seed the random number generator

### Cross-compilation with Zig
Zig serves as a cross-compilation toolchain, providing:
- C/C++ compiler wrappers (`mise-tasks/CC` and `mise-tasks/CXX`)
- Cross-platform target support
- Seamless integration with Go's CGO

### Build Targets
- **Native**: Builds for the host platform
- **Cross-platform**: Targets `x86_64-linux` and `aarch64-linux` from macOS

## Project Structure

```
├── README.md              # This file
├── go.mod                 # Go module definition
├── main.go                # Main Go source with CGO
├── mise.toml              # Development environment config
└── mise-tasks/
    ├── CC                 # Zig C compiler wrapper
    └── CXX                # Zig C++ compiler wrapper
```

## The "United We Compile" Theme

This project exemplifies the "United We Compile" concept by demonstrating:

1. **Language Interoperability**: Go calling C functions seamlessly
2. **Toolchain Collaboration**: Go, Zig, and system compilers working together (United :D)
3. **Cross-platform Compilation**: Building for different architectures and operating systems
4. **Modern Development Practices**: Using mise for reproducible development environments

## Common Issues and Solutions

### CGO_ENABLED=0 Error
If you encounter CGO-related build errors, ensure CGO is enabled:
```bash
go env -w CGO_ENABLED=1
```

### Cross-compilation Failures
For cross-compilation issues, ensure Zig is properly installed and the target triple is correct in the mise-tasks scripts.

### Missing C Dependencies
The project only uses standard C library functions (`stdlib.h`), so no additional C libraries should be required.

## Talk Context

This repository was created as supporting material for the "United We Compile" presentation at [GopherCon India 25](https://gopherconindia.org/), demonstrating practical aspects of:
- CGO usage and best practices
- Modern cross-compilation workflows
- Tool interoperability in the Go ecosystem

