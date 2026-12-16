package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var showCmd = &cobra.Command{
	Use:   "show <id|slug>",
	Short: "Print a task file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		t, err := findTask(args[0])
		if err != nil {
			return err
		}
		raw, err := os.ReadFile(t.Filename)
		if err != nil {
			return err
		}
		fmt.Print(string(raw))
		return nil
	},
}

var noteCmd = &cobra.Command{
	Use:   "note <id|slug> <text>",
	Short: "Append a timestamped note to a task",
	Args:  cobra.MinimumNArgs(2),
	Example: `  grit note auth "found the cause: token expiry not checked"
  echo "long note" | grit note auth -`,
	RunE: func(cmd *cobra.Command, args []string) error {
		t, err := findTask(args[0])
		if err != nil {
			return err
		}
		text, err := readBodyArg(strings.Join(args[1:], " "))
		if err != nil {
			return err
		}
		if strings.TrimSpace(text) == "" {
			return fmt.Errorf("empty note")
		}
		appendNote(&t, text, time.Now())
		if err := writeTask(t); err != nil {
			return err
		}
		printDone(t.ID, fmt.Sprintf("grit: noted on %d", t.ID))
		return nil
	},
}

var attachCmd = &cobra.Command{
	Use:   "attach <id|slug> <file>...",
	Short: "Copy files into a task's asset folder and print their Markdown links",
	Long: `Copies files into .grit/<id>-<slug>/, the folder next to the task file,
and prints one Markdown link per file, relative to the task file.

From nvim, insert the link at the cursor with:
  :r !grit attach <ref> <file>`,
	Args: cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		t, err := findTask(args[0])
		if err != nil {
			return err
		}
		for _, src := range args[1:] {
			link, err := attachFile(t, src)
			if err != nil {
				return err
			}
			fmt.Println(link)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(showCmd)
	rootCmd.AddCommand(noteCmd)
	rootCmd.AddCommand(attachCmd)
}
