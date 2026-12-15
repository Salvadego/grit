package cmd

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Salvadego/qlvm"
	"github.com/spf13/cobra"
)

var (
	listQuery   string
	listSort    string
	listExec    string
	listConfirm bool
)

var listCmd = &cobra.Command{
	Use:   "list [query]",
	Short: "List tasks. Supports qlvm filter expressions.",
	Example: `  grit list
  grit list ".bug AND @open"
  grit list "@open AND NOT blocked"
  grit list "title ~ 'auth'"
  grit list "NOT @closed"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		query := listQuery
		if query == "" {
			query = "@open"
		}
		if len(args) > 0 {
			query = args[0]
		}
		cq, err := gritEngine.Compile(query)
		if err != nil {
			return fmt.Errorf("invalid query: %w", err)
		}

		tasks, err := loadTasks()
		if err != nil {
			return err
		}
		if len(tasks) == 0 {
			fmt.Println("grit: no tasks. run `grit add`")
			return nil
		}

		out, err := qlvm.FilterCompiled(cq, tasks, newResolver(tasks))
		if err != nil {
			return err
		}
		if len(out) == 0 {
			fmt.Println("grit: no matching tasks.")
			return nil
		}

		if listExec != "" {
			return execBatch(out, listExec, listConfirm)
		}
		sortTasks(out, listSort)
		if isPiped() {
			renderPiped(out)
		} else {
			renderTable(out)
		}
		return nil
	},
}

func init() {
	listCmd.Flags().StringVarP(&listQuery, "query", "q", "", `filter expression, e.g. ".bug AND @open"`)
	listCmd.Flags().MarkHidden("query")

	listCmd.Flags().StringVarP(&listSort, "sort", "s", "created", "sort field: created, modified (append :asc for ascending)")
	listCmd.RegisterFlagCompletionFunc("sort", sortCompletionFn)

	listCmd.Flags().StringVarP(&listExec, "exec", "x", "", "batch action to apply: close, reopen, delete, tag:<name>, untag:<name>")
	listCmd.Flags().BoolVar(&listConfirm, "confirm", false, "confirm destructive batch operation")
	listCmd.RegisterFlagCompletionFunc("exec", execCompletionFn)

	rootCmd.AddCommand(listCmd)
}

func sortTasks(tasks []Task, by string) {
	asc := strings.HasSuffix(by, ":asc")
	field, _, _ := strings.Cut(by, ":")

	sort.Slice(tasks, func(i, j int) bool {
		var a, b int64
		switch field {
		case "modified":
			a, b = tasks[i].MTime, tasks[j].MTime
		default:
			a, b = int64(tasks[i].ID), int64(tasks[j].ID)
		}
		if asc {
			return a < b
		}
		return a > b
	})
}
