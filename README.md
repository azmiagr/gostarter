# GoStarter

GoStarter is a CLI tool for creating Go REST API projects from a ready-to-use starter template. It clones the template from `github.com/azmiagr/golang-project-template`, updates the module path, prepares the environment file, tidies dependencies, and can initialize a fresh git repository for the generated project.

## Features

- Create a Go REST API project with a single command.
- Replace the template module path with your new project module path.
- Copy `.env.example` to `.env` when the template provides one.
- Run `go mod tidy` automatically.
- Remove the template repository's git history.
- Initialize a new git repository and create an initial commit.
- Skip `go mod tidy` or git initialization when needed.

## Requirements

Make sure these tools are installed:

- Go matching this project version or newer. This project uses `go 1.25.5` in `go.mod`.
- Git, because GoStarter clones the starter template.
- Internet access to download the template and Go dependencies.

## Installation

### Install with Go

If the GoStarter repository is publicly available, install the binary with:

```bash
go install github.com/azmiagr/gostarter@latest
```

This command works on macOS, Linux, and Windows as long as Go and Git are installed.

Make sure your Go binary directory is available in `PATH`.

On macOS and Linux, add it to your shell profile (for `zsh`, that's `~/.zshrc`) with an **append**, not a replace, so you don't lose the existing `PATH` entries (including the one that makes the `go` command itself work):

```bash
echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.zshrc
source ~/.zshrc
```

> **Troubleshooting:** if `gostarter` still isn't found, or if `go version` stops working *after* editing your shell profile, you likely overwrote `PATH` instead of appending to it (for example `export PATH=$(go env GOPATH)/bin`, without `$PATH:` in front). That drops the directory containing the `go` binary itself (e.g. `/usr/local/go/bin` or your Homebrew Go path) from `PATH`. Fix it by re-adding that directory alongside the Go bin directory, always using `$PATH:` so nothing gets dropped.

On Windows, check your GOPATH with:

```powershell
go env GOPATH
```

Then add the `bin` directory inside that path to your user `PATH`. For example:

```text
C:\Users\<username>\go\bin
```

Verify the installation:

```bash
gostarter --help
```

### Install from Local Source

Clone the GoStarter repository and enter the project directory:

```bash
git clone https://github.com/azmiagr/gostarter.git
cd gostarter
```

Install dependencies and build the binary:

```bash
go mod tidy
go build -o gostarter .
```

Run the local binary:

```bash
./gostarter --help
```

Or install it into your Go binary directory:

```bash
go install .
```

After that, you can run:

```bash
gostarter --help
```

## Usage

Main command format:

```bash
gostarter new <project-name> [--module <go-module-path>]
```

`--module` is optional. If you omit it, GoStarter builds the module path automatically as `github.com/<github-username>/<project-name>`, detecting your GitHub username in this order:

1. `gh api user -q .login`, if the [GitHub CLI](https://cli.github.com/) is installed and you're logged in (`gh auth login`).
2. `git config user.name`, as a fallback.
3. An interactive prompt asking you to type your GitHub username, if neither of the above is available.

Example without `--module` (module path becomes `github.com/<detected-username>/auth-service`):

```bash
gostarter new auth-service
```

Example with an explicit `--module` (always overrides auto-detection):

```bash
gostarter new auth-service --module github.com/user/auth-service
```

After the project is created, enter the generated directory and run the application:

```bash
cd auth-service
make run
```

On Windows, `make run` requires `make` to be installed. If you do not use `make` on Windows, run the generated project with the equivalent Go command or follow the commands defined in the generated project's `Makefile`.

## Command Options

The `new` command supports these flags:

| Flag              | Required | Description                                                                     |
| ----------------- | -------- | ------------------------------------------------------------------------------- |
| `--module string` | No       | Go module path for the new project, for example `github.com/user/auth-service`. Defaults to `github.com/<detected-github-username>/<project-name>` when omitted. |
| `--skip-git`      | No       | Skip `git init`, `git add .`, and the initial commit.                           |
| `--skip-tidy`     | No       | Skip `go mod tidy`.                                                             |

Create a project without git initialization:

```bash
gostarter new inventory-service --module github.com/company/inventory-service --skip-git
```

Create a project without running `go mod tidy`:

```bash
gostarter new payments-service --module github.com/company/payments-service --skip-tidy
```

Skip both git initialization and dependency tidying:

```bash
gostarter new report-service --module github.com/company/report-service --skip-git --skip-tidy
```

## How It Works

When you run `gostarter new`, GoStarter will:

1. Validate the project name, and resolve the module path (auto-detected from your GitHub username when `--module` is omitted, see [Usage](#usage)).
2. Clone the template from `github.com/azmiagr/golang-project-template`.
3. Remove the template's `.git` directory.
4. Update the module path in `go.mod`.
5. Replace references to `github.com/azmiagr/golang-project-template` in editable text files with the new module path.
6. Copy `.env.example` to `.env` when the example file exists.
7. Run `go mod tidy`, unless `--skip-tidy` is used.
8. Run `git init`, `git add .`, and `git commit -m "Initial commit"`, unless `--skip-git` is used.

## Usage Notes

- `project-name` must be a simple folder name, such as `auth-service`. Do not use paths like `services/auth-service`.
- The target directory must not already exist. GoStarter stops if a folder with the same name is found.
- GoStarter itself can be installed with `go install` on macOS, Linux, and Windows. The generated project's helper commands may still depend on tools provided by the template, such as `make`.
- If the initial commit fails, make sure your git name and email are configured:

```bash
git config --global user.name "Your Name"
git config --global user.email "email@example.com"
```

## Development

Run the CLI directly from source:

```bash
go run . --help
go run . new auth-service --module github.com/user/auth-service
```

Build the binary:

```bash
go build -o gostarter .
```

Tidy dependencies:

```bash
go mod tidy
```

## Project Structure

```text
.
├── cmd
│   ├── new.go       # Command for creating a new project
│   └── root.go      # Root gostarter command
├── internal
│   └── generator
│       └── generator.go
├── go.mod
├── go.sum
└── main.go
```

## License

Add the project license information here when it is available.
