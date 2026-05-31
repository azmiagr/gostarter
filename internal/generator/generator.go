package generator

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	templateRepo   = "https://github.com/azmiagr/golang-project-template.git"
	oldModulePath  = "github.com/azmiagr/golang-project-template"
	defaultEnvFile = ".env.example"
)

type Options struct {
	ProjectName string
	ModulePath  string
	SkipGit     bool
	SkipTidy    bool
}

func Generate(opts Options) error {
	if err := validateOptions(opts); err != nil {
		return err
	}

	projectPath, err := filepath.Abs(opts.ProjectName)
	if err != nil {
		return fmt.Errorf("failed to resolve project path: %w", err)
	}

	if _, err := os.Stat(projectPath); err == nil {
		return fmt.Errorf("directory %q already exists", opts.ProjectName)
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("failed to check project directory: %w", err)
	}

	fmt.Printf("Creating project %q...\n", opts.ProjectName)

	if err := cloneTemplate(opts.ProjectName); err != nil {
		return err
	}

	if err := removeTemplateGitHistory(projectPath); err != nil {
		return err
	}

	if err := updateGoModule(projectPath, opts.ModulePath); err != nil {
		return err
	}

	if err := replaceModulePath(projectPath, opts.ModulePath); err != nil {
		return err
	}

	if err := createEnvFile(projectPath); err != nil {
		return err
	}

	if !opts.SkipTidy {
		if err := run(projectPath, "go", "mod", "tidy"); err != nil {
			return fmt.Errorf("failed to run go mod tidy: %w", err)
		}
	}

	if !opts.SkipGit {
		if err := initGitRepository(projectPath); err != nil {
			return err
		}
	}

	printSuccessMessage(opts.ProjectName)

	return nil
}

func validateOptions(opts Options) error {
	if strings.TrimSpace(opts.ProjectName) == "" {
		return fmt.Errorf("project name is required")
	}

	if strings.TrimSpace(opts.ModulePath) == "" {
		return fmt.Errorf("module path is required, example: --module github.com/azmiagr/auth-service")
	}

	if strings.Contains(opts.ProjectName, string(filepath.Separator)) {
		return fmt.Errorf("project name should be a simple folder name, example: auth-service")
	}

	return nil
}

func cloneTemplate(projectName string) error {
	if err := run("", "git", "clone", "--depth=1", templateRepo, projectName); err != nil {
		return fmt.Errorf("failed to clone template repository: %w", err)
	}

	return nil
}

func removeTemplateGitHistory(projectPath string) error {
	gitPath := filepath.Join(projectPath, ".git")

	if err := os.RemoveAll(gitPath); err != nil {
		return fmt.Errorf("failed to remove template .git directory: %w", err)
	}

	return nil
}

func updateGoModule(projectPath string, modulePath string) error {
	if err := run(projectPath, "go", "mod", "edit", "-module", modulePath); err != nil {
		return fmt.Errorf("failed to update go module path: %w", err)
	}

	return nil
}

func replaceModulePath(root string, newModulePath string) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			if shouldSkipDir(d.Name()) {
				return filepath.SkipDir
			}

			return nil
		}

		if !isEditableTextFile(path) {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read file %s: %w", path, err)
		}

		oldContent := string(content)
		newContent := strings.ReplaceAll(oldContent, oldModulePath, newModulePath)

		if oldContent == newContent {
			return nil
		}

		if err := os.WriteFile(path, []byte(newContent), 0644); err != nil {
			return fmt.Errorf("failed to write file %s: %w", path, err)
		}

		return nil
	})
}

func shouldSkipDir(name string) bool {
	switch name {
	case ".git", "vendor", "node_modules", ".idea", ".vscode", "tmp", "dist", "build":
		return true
	default:
		return false
	}
}

func isEditableTextFile(path string) bool {
	base := filepath.Base(path)
	ext := filepath.Ext(path)

	switch base {
	case "go.mod", "go.sum", "Makefile", "Dockerfile", ".env", ".env.example", ".gitignore":
		return true
	}

	switch ext {
	case ".go",
		".mod",
		".sum",
		".md",
		".txt",
		".env",
		".example",
		".yml",
		".yaml",
		".json",
		".toml",
		".ini",
		".conf",
		".sql":
		return true
	default:
		return false
	}
}

func createEnvFile(projectPath string) error {
	envExamplePath := filepath.Join(projectPath, defaultEnvFile)
	envPath := filepath.Join(projectPath, ".env")

	if _, err := os.Stat(envExamplePath); os.IsNotExist(err) {
		return nil
	} else if err != nil {
		return fmt.Errorf("failed to check .env.example: %w", err)
	}

	if _, err := os.Stat(envPath); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("failed to check .env: %w", err)
	}

	content, err := os.ReadFile(envExamplePath)
	if err != nil {
		return fmt.Errorf("failed to read .env.example: %w", err)
	}

	if err := os.WriteFile(envPath, content, 0644); err != nil {
		return fmt.Errorf("failed to create .env: %w", err)
	}

	return nil
}

func initGitRepository(projectPath string) error {
	if err := run(projectPath, "git", "init"); err != nil {
		return fmt.Errorf("failed to initialize git repository: %w", err)
	}

	if err := run(projectPath, "git", "add", "."); err != nil {
		return fmt.Errorf("failed to add files to git: %w", err)
	}

	if err := run(projectPath, "git", "commit", "-m", "Initial commit"); err != nil {
		return fmt.Errorf("failed to create initial commit: %w", err)
	}

	return nil
}

func run(dir string, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	return cmd.Run()
}

func printSuccessMessage(projectName string) {
	fmt.Println()
	fmt.Println("Project created successfully.")
	fmt.Println()
	fmt.Println("Next steps:")
	fmt.Printf("  cd %s\n", projectName)
	fmt.Println("  make run")
	fmt.Println()
}
