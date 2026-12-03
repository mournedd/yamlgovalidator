# GitHub YAML Validator (Go + TUI)

A Go-based validator for GitHub Actions workflow YAML files with an interactive Terminal User Interface (TUI) and command-line interface.

## Features

- **Interactive TUI** - Browse, select, and validate YAML files with a beautiful terminal interface
- **Multiple Validation Modes**:
  - **Syntax Only** - Basic YAML parsing
  - **Workflow Checks** - GitHub Actions schema validation (triggers, jobs, steps, runners)
  - **Actionlint** - Deep linting with actionlint binary (if available)
- **Custom Rules** - Define your own regex-based validation rules through the TUI
- **CLI Mode** - Validate files directly from command line for CI/CD integration

## Building

```bash
cd go-validator
go build -o gh-yaml-validator .
```

Or use the Makefile:
```bash
cd go-validator
make build
```

## Usage

### Interactive TUI Mode

Launch without arguments to enter the interactive TUI:

```bash
./gh-yaml-validator
```

**Navigation:**
- `↑/↓` or `j/k` - Navigate menu
- `Enter` - Select item
- `1/2/3` - Change validation mode
- `?` - Toggle help
- `q` or `Ctrl+C` - Quit

### CLI Mode

Validate files directly from the command line:

```bash
# Basic workflow validation
./gh-yaml-validator .github/workflows/ci.yml

# Syntax-only check
./gh-yaml-validator -s config.yaml

# With actionlint (requires actionlint on PATH)
./gh-yaml-validator -a .github/workflows/*.yml

# Multiple files
./gh-yaml-validator file1.yml file2.yml file3.yml
```

### Custom Rules

In TUI mode, navigate to "Custom Rules" to:
- Add regex-based validation rules
- Edit existing rules
- Delete rules
- Rules are checked against the raw YAML content

Default rules included:
- **No hardcoded secrets** - Detects potential secrets in workflow files
- **Require timeout** - Ensures jobs have `timeout-minutes` set

## Validation Checks

### Workflow Structure
- Valid job IDs (must start with letter or `_`)
- Required `on` trigger events
- Required `jobs` mapping
- Job `runs-on` declarations
- Step structure (exactly one of `run` or `uses`)
- Reusable workflow constraints

### YAML Syntax
- Valid YAML parsing
- Proper document structure

### Actionlint Integration
- Expression validation
- Event name checking
- Shell script linting (disabled by default)
- Python script linting (disabled by default)

## Exit Codes

- `0` - All checks passed
- `1` - Validation failed
- `2` - Usage or setup error

## Requirements

- Go 1.21+
- Optional: [actionlint](https://github.com/rhysd/actionlint) for deep workflow linting

## Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Styling
- [Bubbles](https://github.com/charmbracelet/bubbles) - TUI components
- [yaml.v3](https://gopkg.in/yaml.v3) - YAML parsing
