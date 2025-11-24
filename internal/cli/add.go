package cli

import (
	"fmt"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add [key] [name] [email]",
	Short: "Add the current global Git profile to the configuration",
	Args:  cobra.ExactArgs(3),
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("TODO: add command")
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
