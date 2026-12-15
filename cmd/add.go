package cmd

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/gosimple/slug"
	"github.com/spf13/cobra"
)

var addTags []string
var addRelations []string
var addBody string

var addCmd = &cobra.Command{
	Use:   "add <title>",
	Short: "Create a new task",
	Args:  cobra.MinimumNArgs(1),
	Example: `  grit add "Fix login" -t bug
  grit add "Fix login" -r 1776481293919:blocks
  grit add "Fix login" --body "Steps to reproduce..."
  echo "long description" | grit add "Fix login" --body -`,
	RunE: func(cmd *cobra.Command, args []string) error {
		var rels []Relation
		for _, raw := range addRelations {
			idStr, relType, _ := strings.Cut(raw, ":")
			id, err := strconv.ParseUint(strings.TrimSpace(idStr), 10, 64)
			if err != nil {
				return fmt.Errorf("invalid relation %q: id must be numeric", raw)
			}
			if _, err := findByID(id); err != nil {
				return fmt.Errorf("invalid relation %q: %w", raw, err)
			}
			rels = append(rels, Relation{TargetID: id, Type: parseRelationType(relType)})
		}
		body, err := readBodyArg(addBody)
		if err != nil {
			return err
		}

		t, errs := newTask(strings.Join(args, " "), addTags, rels, body)
		if t.ID == 0 {
			return errs[0]
		}
		for _, err := range errs {
			fmt.Fprintf(os.Stderr, "grit: warning: %v\n", err)
		}
		printDone(t.ID, fmt.Sprintf("grit: created %d - %s\n  -> %s", t.ID, t.Title, t.Filename))
		return nil
	},
}

func init() {
	addCmd.Flags().StringSliceVarP(&addTags, "tags", "t", nil, "comma-separated tags")
	addCmd.Flags().StringSliceVarP(&addRelations, "relations", "r", nil, `related task IDs, e.g. -r 1776481293919 -r 1776481439085:blocks`)
	addCmd.Flags().StringVar(&addBody, "body", "", `text under the title ("-" reads stdin)`)
	addCmd.RegisterFlagCompletionFunc("relations", addRelationFlagCompletionFn)
	rootCmd.AddCommand(addCmd)
}

// readBodyArg returns arg, or all of stdin when arg is "-".
func readBodyArg(arg string) (string, error) {
	if arg != "-" {
		return arg, nil
	}
	b, err := io.ReadAll(os.Stdin)
	return string(b), err
}

// printDone reports a finished command: the bare id when piped (for
// scripts), the human message otherwise.
func printDone(id uint64, human string) {
	if isPiped() {
		fmt.Println(id)
	} else {
		fmt.Println(human)
	}
}

func makeSlug(title string) string {
	s := slug.Make(title)
	if s == "" {
		return "task"
	}
	if len(s) > 80 {
		s = strings.TrimRight(s[:80], "-")
	}
	return s
}
