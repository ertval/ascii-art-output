
# ASCII Art Banner Generator

This program generates ASCII art banners with customizable colors for specific keywords. It supports different banner styles and the option to output results to a file. 

## Table of Contents
- [Getting Started](#getting-started)
- [Usage](#usage)
- [Options and Arguments](#options-and-arguments)
- [Examples](#examples)
- [Available Banners](#available-banners)
- [Testing](#testing)

---

## Getting Started

To run the ASCII Art Banner Generator, you need [Go](https://golang.org/) installed. Clone this repository and navigate to its root directory.

### Installation

Clone this repository:
```bash
git clone <repository-url>
cd <repository-name>
```

To build and run the program:
```bash
go build
./banner
```

## Usage

```bash
go run . [OPTIONS] [STRING] [BANNER]
```

- `STRING`: The text you want to convert into an ASCII banner.
- `BANNER`: The style of the ASCII banner (e.g., `standard`, `shadow`, `block`).

## Options and Arguments

- `--color=<color>`: Specify the color for the keyword or entire string. Available colors include `red`, `blue`, `yellow`, `green`, `cyan`, `magenta`, etc.
- `--output=<fileName.txt>`: Save the output to a specified file. If not provided, output is printed to the console.

### Command Line Argument Structure
- `[STRING] [BANNER]`: Generate a banner using the specified string and banner style.
- `[--color=<color>] <substring> [STRING]`: Apply color to a specific keyword in the string.

### Notes
- If only `STRING` and `BANNER` are specified, the format should follow `go run . [STRING] [BANNER]`.
- Color options must be specified before the string argument to avoid misinterpretation.
- Only one banner style can be specified per command.

## Examples

1. **Basic ASCII Art with Default Settings:**
    ```bash
    go run . "Hello, World!" standard
    ```

2. **Save Output to a File:**
    ```bash
    go run . --output=output.txt "Hello, World!" standard
    ```

3. **Apply Color to Specific Keywords:**
    ```bash
    go run . --color=red Hello "Hello, World!" standard
    ```

4. **Colorize Entire String:**
    ```bash
    go run . "Hello, World!" standard --color=blue
    ```

## Available Banners

The `banners` directory contains various banner styles that can be used. Available banners are loaded automatically by the program from this directory. If a specified banner does not exist, the program defaults to `standard`.

Run the program without arguments to see the list of available banners:
```bash
go run .
```

## Testing

To test the program, you can use the `testing` package in Go. Example tests include validating input handling, color application, and output file generation.

Example test command:
```bash
go test
```

For further test examples, refer to the `*_test.go` files in the project.

---

This README should provide a solid overview of how to use your program and get started with its features!
