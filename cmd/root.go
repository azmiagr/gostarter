package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "gostarter",
	Short: "Generate Go REST API projects template",
	Long: `Create a new Go REST API project from the starter template.

		This command will:
		- Clone the Go project template
		- Remove the template git history
		- Replace the Go module path (auto-detected from your GitHub username if --module is omitted)
		- Copy .env.example to .env
		- Run go mod tidy
		- Initialize a new git repository`,
	Example: `		gostarter new auth-service
		gostarter new auth-service --module github.com/user/auth-service
		gostarter new inventory-service --module github.com/company/inventory-service --skip-git
		gostarter new payments-service --module github.com/company/payments-service --skip-tidy`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
