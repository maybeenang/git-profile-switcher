package cli

import (
	"fmt"
	"os"

	"github.com/maybeenang/git-profile-switcher/internal/config"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "git-profile-swithcer",
	Short: "A CLI tool to switch between multiple Git profiles easily",
	Long: `git-profile-switcher is a command-line application that allows users to manage
and switch between multiple Git profiles seamlessly. It simplifies the process
of changing user configurations for different repositories or projects.`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func Execute() error {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	return nil
}

func init() {
	cobra.OnInitialize(func() {
		config.Init()
	})
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "Enable verbose output")
}
