package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:     "delete <id|slug>",
	Aliases: []string{"rm"},
	Short:   "Permanently delete a task, its asset folder and relations to it",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		t, err := findTask(args[0])
		if err != nil {
			return err
		}
		if err := deleteTask(t); err != nil {
			return err
		}
		printDone(t.ID, fmt.Sprintf("grit: deleted %s", t.Filename))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
