package cmd

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

var slugInvalidChars = regexp.MustCompile(`[^a-z0-9-]+`)
var slugRepeatedDashes = regexp.MustCompile(`-+`)

func slugifyUsername(name string) string {
	slug := strings.ToLower(strings.TrimSpace(name))
	slug = slugInvalidChars.ReplaceAllString(slug, "-")
	slug = slugRepeatedDashes.ReplaceAllString(slug, "-")
	return strings.Trim(slug, "-")
}

func detectGitHubUsername() string {
	if out, err := exec.Command("gh", "api", "user", "-q", ".login").Output(); err == nil {
		if username := strings.TrimSpace(string(out)); username != "" {
			return username
		}
	}

	if out, err := exec.Command("git", "config", "user.name").Output(); err == nil {
		if slug := slugifyUsername(string(out)); slug != "" {
			return slug
		}
	}

	return ""
}

func promptGitHubUsername() (string, error) {
	fmt.Print("GitHub username tidak terdeteksi. Masukkan username GitHub: ")

	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("failed to read GitHub username: %w", err)
	}

	username := strings.TrimSpace(input)
	if username == "" {
		return "", fmt.Errorf("GitHub username is required to build a module path")
	}

	return username, nil
}

func resolveModulePath(projectName string) (string, error) {
	username := detectGitHubUsername()

	if username == "" {
		var err error
		username, err = promptGitHubUsername()
		if err != nil {
			return "", err
		}
	}

	return fmt.Sprintf("github.com/%s/%s", username, projectName), nil
}
