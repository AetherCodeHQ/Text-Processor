# ⚡ Text Processor

![Go](https://img.shields.io/badge/Go-1.21%2B-00ADD8?style=flat-square&logo=go&logoColor=white)
![Version](https://img.shields.io/badge/Version-v4.0.0-00ADD8?style=flat-square)
![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)
![PRs](https://img.shields.io/badge/PRs-Welcome-brightgreen?style=flat-square)

> Transform tool by [AetherCodeHQ](https://github.com/AetherCodeHQ)

`transform` `data-processing` `cli` `golang`

---

## What is Text-Processor?

**Text-Processor** is a data transformation tool that converts, formats, and processes files between different formats.

## Features

- 🚀 **Zero dependencies** — only Go standard library
- 📦 **Single binary** — compile and run anywhere
- 🔄 **Offline capable** — no internet required

## Installation

```bash
# Clone
git clone https://github.com/AetherCodeHQ/Text-Processor.git
cd Text-Processor

# Build
go build -o text-processor .

# Run
./text-processor <file> [wc|upper|lower|stats]
```

### Or directly with `go run`:
```bash
go run main.go <file> [wc|upper|lower|stats]
```

## Usage

```bash
# Basic usage
./text-processor <file> [wc|upper|lower|stats]

# With flags
./text-processor <file> [wc|upper|lower|stats] value <file> [wc|upper|lower|stats]
```

### Example Output

```
$ ./text-processor <file> [wc|upper|lower|stats]
<file> [wc|upper|lower|stats]
words=%d lines=%d chars=%d\n
words=%d letters=%d digits=%d punct=%d\n
```

## Project Structure

```
Text-Processor/
  main.go          # Entry point (51 lines)
  go.mod            # Go module definition
  go.sum            # Dependency checksums
  README.md         # This file
  LICENSE           # MIT License
  CHANGELOG.md      # Version history
```

## Contributing

Contributions are welcome! Feel free to open issues or submit pull requests.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

MIT License - see [LICENSE](LICENSE) for details.

---

Built with ❤️ by [AetherCodeHQ](https://github.com/AetherCodeHQ)
