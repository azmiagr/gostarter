package cmd

import (
	"fmt"

	"github.com/azmiagr/gostarter/internal/generator"
	"github.com/spf13/cobra"
)

var modulePath string
var skipGit bool
var skipTidy bool

var newCmd = &cobra.Command{
	Use:   "new [project-name]",
	Short: "Create a new Go REST API project",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		projectName := args[0]

		if modulePath == "" {
			return fmt.Errorf("module path is required, example: --module github.com/user/auth-service")
		}

		opts := generator.Options{
			ProjectName: projectName,
			ModulePath:  modulePath,
			SkipGit:     skipGit,
			SkipTidy:    skipTidy,
		}

		return generator.Generate(opts)
	},
}

func init() {
	newCmd.Flags().StringVar(&modulePath, "module", "", "Go module path for the new project")
	newCmd.Flags().BoolVar(&skipGit, "skip-git", false, "Skip git init")
	newCmd.Flags().BoolVar(&skipTidy, "skip-tidy", false, "Skip go mod tidy")

	rootCmd.AddCommand(newCmd)
}
