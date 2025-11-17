# Contributing to middLLMware

Thank you for your interest in contributing! We welcome contributions from everyone.

## How to Contribute

### Reporting Bugs

If you find a bug, please open an issue with:
- A clear, descriptive title
- Steps to reproduce the issue
- Expected vs actual behavior
- Your environment (OS, Go version, etc.)

### Suggesting Features

Feature requests are welcome! Please open an issue describing:
- The problem you're trying to solve
- Your proposed solution
- Any alternatives you've considered

### Code Contributions

1. **Fork the repository** and create your branch from `main`
   ```bash
   git checkout -b feature/your-feature-name
   ```

2. **Make your changes**
   - Write clear, readable code
   - Follow existing code style
   - Add comments for complex logic
   - Update documentation if needed

3. **Test your changes**
   ```bash
   go test ./...
   go build ./cmd/midllmware_server
   ```

4. **Commit your changes**
   ```bash
   git commit -m "feat: add awesome feature"
   ```
   
   Use conventional commit messages:
   - `feat:` - new feature
   - `fix:` - bug fix
   - `docs:` - documentation changes
   - `refactor:` - code refactoring
   - `test:` - adding tests
   - `chore:` - maintenance tasks

5. **Push and create a Pull Request**
   ```bash
   git push origin feature/your-feature-name
   ```

### Creating Plugins

Want to create a new plugin? Check out existing plugins in `pkg/plugins/` for examples:

```go
type YourPlugin struct {
    config YourConfig
}

func (p *YourPlugin) ProcessRequest(ctx *PluginContext, req *Request) (*Request, error) {
    // Your logic here
    return req, nil
}

func (p *YourPlugin) ProcessResponse(ctx *PluginContext, resp *Response) (*Response, error) {
    // Your logic here
    return resp, nil
}
```

## Development Setup

1. **Prerequisites**
   - Go 1.21 or higher
   - Ollama running locally (or accessible URL)

2. **Clone and build**
   ```bash
   git clone https://github.com/EgorYolkin/middLLMware.git
   cd middLLMware
   go mod download
   go build -o middllmware ./cmd/midllmware_server
   ```

3. **Run tests**
   ```bash
   go test ./... -v
   ```

4. **Run the server**
   ```bash
   ./middllmware
   ```

## Code Style

- Use `gofmt` to format your code
- Run `go vet` to check for common mistakes
- Follow Go best practices
- Write meaningful variable and function names
- Keep functions small and focused

## Project Structure

```
middLLMware/
├── cmd/                    # Application entry points
├── internal/              # Private application code
│   ├── config/           # Configuration management
│   ├── controller/       # HTTP handlers
│   ├── ollama/          # Ollama client
│   └── plugin/          # Plugin system
├── pkg/                  # Public libraries
│   ├── logger/          # Logging utilities
│   └── plugins/         # Built-in plugins
└── configs/             # Configuration files
```

## Questions?

Feel free to open an issue with the `question` label if you need help!

## License

By contributing, you agree that your contributions will be licensed under the MIT License.

