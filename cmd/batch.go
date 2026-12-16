package cmd

import (
	"fmt"
	"strings"
)

type batchAction func(t *Task, arg string) error

var batchActions = map[string]batchAction{
	"close":  func(t *Task, _ string) error { return setStatus(t, "closed") },
	"reopen": func(t *Task, _ string) error { return setStatus(t, "open") },
	"delete": func(t *Task, _ string) error { return deleteTask(*t) },
	"tag":    addTag,
	"untag":  removeTag,
}

func execBatch(tasks []Task, rawAction string, confirm bool) error {
	verb, arg, _ := strings.Cut(rawAction, ":")
	verb = strings.ToLower(strings.TrimSpace(verb))
	arg = strings.TrimSpace(arg)

	fn, ok := batchActions[verb]
	if !ok {
		return fmt.Errorf("unknown action %q - available: close, reopen, delete, tag:<name>, untag:<name>", rawAction)
	}
	if (verb == "tag" || verb == "untag") && arg == "" {
		return fmt.Errorf("%s requires a tag name, e.g. -x %s:v0.3.0", verb, verb)
	}
	if len(tasks) == 0 {
		fmt.Println("grit: no matching tasks.")
		return nil
	}

	if !confirm {
		fmt.Printf("grit: %s will affect %d task(s):\n\n", rawAction, len(tasks))
		for _, t := range tasks {
			fmt.Printf("  %-16d  %s\n", t.ID, t.Title)
		}
		fmt.Printf("\ngrit: dry run - pass --confirm to apply\n")
		return nil
	}

	var errs []string
	okCount := 0
	for _, listed := range tasks {
		// Re-read: an earlier action in this batch (a delete removing
		// relations) may have rewritten this file.
		t, err := findByID(listed.ID)
		if err == nil {
			err = fn(&t, arg)
		}
		if err != nil {
			errs = append(errs, fmt.Sprintf("  %d: %v", listed.ID, err))
			continue
		}
		okCount++
		printDone(t.ID, fmt.Sprintf("  %-16d  %s", t.ID, t.Title))
	}

	if !isPiped() {
		fmt.Printf("\ngrit: %d/%d succeeded\n", okCount, len(tasks))
	}
	if len(errs) > 0 {
		return fmt.Errorf("%d failed:\n%s", len(errs), strings.Join(errs, "\n"))
	}
	return nil
}

func addTag(t *Task, tag string) error {
	if hasTag(t.Tags, tag) {
		return nil
	}
	t.Tags = append(t.Tags, tag)
	return writeTask(*t)
}

func removeTag(t *Task, tag string) error {
	kept := t.Tags[:0]
	for _, existing := range t.Tags {
		if !strings.EqualFold(existing, tag) {
			kept = append(kept, existing)
		}
	}
	if len(kept) == len(t.Tags) {
		return nil
	}
	t.Tags = kept
	return writeTask(*t)
}

func hasTag(tags []string, tag string) bool {
	for _, t := range tags {
		if strings.EqualFold(t, tag) {
			return true
		}
	}
	return false
}
