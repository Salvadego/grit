package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var closeCmd = &cobra.Command{
	Use:   "close <id|slug>",
	Short: "Mark a task as closed",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return setStatusByRef(args[0], "closed")
	},
}

var reopenCmd = &cobra.Command{
	Use:   "reopen <id|slug>",
	Short: "Reopen a closed task",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return setStatusByRef(args[0], "open")
	},
}

func setStatusByRef(ref, to string) error {
	t, err := findTask(ref)
	if err != nil {
		return err
	}
	if err := setStatus(&t, to); err != nil {
		return err
	}
	printDone(t.ID, fmt.Sprintf("grit: %d %s -> %s", t.ID, t.Title, to))
	return nil
}

func init() {
	rootCmd.AddCommand(closeCmd)
	rootCmd.AddCommand(reopenCmd)
}
