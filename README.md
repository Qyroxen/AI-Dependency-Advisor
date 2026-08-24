# 🤖 AI Dependency Advisor

![Go](https://img.shields.io/badge/Go-1.21%2B-00ADD8?style=flat-square&logo=go&logoColor=white)
![Version](https://img.shields.io/badge/Version-v2.0.0-00ADD8?style=flat-square)
![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)
![PRs](https://img.shields.io/badge/PRs-Welcome-brightgreen?style=flat-square)

> AI/ML tool by [AetherCodeHQ](https://github.com/AetherCodeHQ)

`ai` `machine-learning` `cli` `golang` `io`

---

## What is AI-Dependency-Advisor?

**AI-Dependency-Advisor** is an AI-powered analysis tool that scans and processes code using pattern recognition.

## Features

- ✅ Streaming file processing
- 🚀 **Zero dependencies** — only Go standard library
- 📦 **Single binary** — compile and run anywhere
- 🔄 **Offline capable** — no internet required

## Installation

```bash
# Clone
git clone https://github.com/AetherCodeHQ/AI-Dependency-Advisor.git
cd AI-Dependency-Advisor

# Build
go build -o ai-dependency-advisor .

# Run
./ai-dependency-advisor Usage: dep-advisor <go.mod|package.json|requirements.txt>
```

### Or directly with `go run`:
```bash
go run main.go Usage: dep-advisor <go.mod|package.json|requirements.txt>
```

## Usage

```bash
# Basic usage
./ai-dependency-advisor Usage: dep-advisor <go.mod|package.json|requirements.txt>

# With flags
./ai-dependency-advisor Usage: dep-advisor <go.mod|package.json|requirements.txt> value Usage: dep-advisor <go.mod|package.json|requirements.txt>
```

### Example Output

```
$ ./ai-dependency-advisor Usage: dep-advisor <go.mod|package.json|requirements.txt>
Usage: dep-advisor <go.mod|package.json|requirements.txt>
Error:
Dependency Advisor\n
```

## Project Structure

```
AI-Dependency-Advisor/
  main.go          # Entry point (57 lines)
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
