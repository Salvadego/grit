package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var relateCmd = &cobra.Command{
	Use:   "relate <ref> <target-ref> [type]",
	Short: "Add a relation between two tasks",
	Args:  cobra.RangeArgs(2, 3),
	Example: `  grit relate auth 1776481293919
  grit relate auth 1776481293919 blocks
  grit relate auth 1776481293919 blocked-by`,
	RunE: func(cmd *cobra.Command, args []string) error {
		relType := RelRelated
		if len(args) == 3 {
			relType = parseRelationType(args[2])
		}
		t, err := relateTasks(args[0], args[1], relType)
		if err != nil {
			return err
		}
		printDone(t.ID, fmt.Sprintf("grit: updated relations for task %d", t.ID))
		return nil
	},
}

var unrelateCmd = &cobra.Command{
	Use:   "unrelate <ref> <target-ref>",
	Short: "Remove a relation between two tasks",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		t, err := findTask(args[0])
		if err != nil {
			return err
		}
		target, err := findTask(args[1])
		if err != nil {
			return err
		}
		if err := removeRelation(t.ID, target.ID); err != nil {
			return err
		}
		if err := removeRelation(target.ID, t.ID); err != nil {
			return err
		}
		printDone(t.ID, fmt.Sprintf("grit: updated relations for task %d", t.ID))
		return nil
	},
}

// relateTasks sets a relation from ref to target and the inverse on target.
func relateTasks(ref, targetRef string, relType RelationType) (Task, error) {
	t, err := findTask(ref)
	if err != nil {
		return Task{}, err
	}
	target, err := findTask(targetRef)
	if err != nil {
		return Task{}, err
	}
	if t.ID == target.ID {
		return Task{}, fmt.Errorf("a task cannot relate to itself")
	}
	if err := setRelation(t.ID, target.ID, relType); err != nil {
		return Task{}, err
	}
	return t, setRelation(target.ID, t.ID, inverseType(relType))
}

func inverseType(r RelationType) RelationType {
	switch r {
	case RelParent:
		return RelChild
	case RelChild:
		return RelParent
	case RelBlocks:
		return RelBlockedBy
	case RelBlockedBy:
		return RelBlocks
	default:
		return RelRelated
	}
}

// setRelation makes taskID hold exactly "otherID:typ", retyping any
// existing relation to otherID.
func setRelation(taskID, otherID uint64, typ RelationType) error {
	t, err := findByID(taskID)
	if err != nil {
		return err
	}
	for i, r := range t.Relations {
		if r.TargetID == otherID {
			if r.Type == typ {
				return nil
			}
			t.Relations[i].Type = typ
			return writeTask(t)
		}
	}
	t.Relations = append(t.Relations, Relation{TargetID: otherID, Type: typ})
	return writeTask(t)
}

// removeRelation drops any relation in taskID that points at sourceID.
// A missing task is not an error: there is nothing left to clean.
func removeRelation(taskID, sourceID uint64) error {
	t, err := findByID(taskID)
	if err != nil {
		return nil
	}
	kept := t.Relations[:0]
	for _, r := range t.Relations {
		if r.TargetID != sourceID {
			kept = append(kept, r)
		}
	}
	if len(kept) == len(t.Relations) {
		return nil
	}
	t.Relations = kept
	return writeTask(t)
}

func init() {
	rootCmd.AddCommand(unrelateCmd)
	rootCmd.AddCommand(relateCmd)
}
