package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var bodyFlag string

var editCmd = &cobra.Command{
	Use:   "edit <id|slug>",
	Short: "Open a task in $EDITOR, or replace its body with --body",
	Args:  cobra.ExactArgs(1),
	Example: `  grit edit auth
  grit edit auth --body "new description"
  cat notes.md | grit edit auth --body -`,
	RunE: func(cmd *cobra.Command, args []string) error {
		t, err := findTask(args[0])
		if err != nil {
			return err
		}

		if cmd.Flags().Changed("body") {
			text, err := readBodyArg(bodyFlag)
			if err != nil {
				return err
			}
			setBody(&t, text)
			if err := writeTask(t); err != nil {
				return err
			}
			printDone(t.ID, fmt.Sprintf("grit: updated body of %d", t.ID))
			return nil
		}

		editor := viper.GetString("EDITOR")
		if editor == "" {
			editor = "vi"
		}
		c := exec.Command(editor, t.Filename)
		c.Stdin = os.Stdin
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		if err := c.Run(); err != nil {
			return fmt.Errorf("editor: %w", err)
		}
		return nil
	},
}

func init() {
	editCmd.Flags().StringVar(&bodyFlag, "body", "", `replace the text under the title ("-" reads stdin)`)
	rootCmd.AddCommand(editCmd)
}
