package cmd

// The task store: every read and write of a task file goes through here.
//
// A task file is:
//
//	---
//	id: <ms timestamp>
//	status: open|closed
//	tags: [a, b]
//	relations: [<id>:<type>, ...]
//	<any other key: kept verbatim>
//	---
//	# Title
//
//	body...
//
// Its asset folder (optional) sits next to it, named like the file without
// ".md": .grit/<id>-<slug>/

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ParseTask reads one task file.
func ParseTask(path string) (Task, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Task{}, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return Task{}, err
	}

	t := Task{Filename: path, MTime: info.ModTime().UnixNano(), Status: "open"}

	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	rest, ok := strings.CutPrefix(text, "---\n")
	if !ok {
		return Task{}, fmt.Errorf("%s: missing frontmatter", path)
	}
	front, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		front, ok = strings.CutSuffix(rest, "\n---")
		if !ok {
			return Task{}, fmt.Errorf("%s: unterminated frontmatter", path)
		}
		body = ""
	}
	t.Body = body

	for _, line := range strings.Split(front, "\n") {
		key, val, ok := strings.Cut(line, ":")
		key, val = strings.TrimSpace(key), strings.TrimSpace(val)
		switch {
		case !ok:
			t.Extra = append(t.Extra, line)
		case key == "id":
			t.ID, _ = strconv.ParseUint(val, 10, 64)
		case key == "status":
			t.Status = val
		case key == "tags":
			t.Tags = parseList(val)
		case key == "relations":
			for _, part := range parseList(val) {
				idStr, relType, _ := strings.Cut(part, ":")
				id, err := strconv.ParseUint(strings.TrimSpace(idStr), 10, 64)
				if err != nil {
					continue
				}
				t.Relations = append(t.Relations, Relation{TargetID: id, Type: parseRelationType(relType)})
			}
		default:
			t.Extra = append(t.Extra, line)
		}
	}

	for _, line := range strings.Split(body, "\n") {
		if title, ok := strings.CutPrefix(line, "# "); ok {
			t.Title = strings.TrimSpace(title)
			break
		}
	}

	if t.ID == 0 {
		return Task{}, fmt.Errorf("%s: missing id", path)
	}
	if t.Title == "" {
		t.Title = "(untitled)"
	}
	return t, nil
}

func parseList(val string) []string {
	val = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(val, "["), "]"))
	if val == "" {
		return nil
	}
	var out []string
	for _, item := range strings.Split(val, ",") {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}

// writeTask writes t to t.Filename atomically (tmp file + rename).
// Unknown frontmatter lines and the body are written back unchanged.
func writeTask(t Task) error {
	var b strings.Builder
	fmt.Fprintf(&b, "---\nid: %d\nstatus: %s\ntags: [%s]\nrelations: %s\n",
		t.ID, t.Status, strings.Join(t.Tags, ", "), formatRelations(t.Relations))
	for _, line := range t.Extra {
		if strings.TrimSpace(line) != "" {
			b.WriteString(line + "\n")
		}
	}
	b.WriteString("---\n")
	b.WriteString(t.Body)

	tmp := t.Filename + ".tmp"
	if err := os.WriteFile(tmp, []byte(b.String()), 0644); err != nil {
		return err
	}
	return os.Rename(tmp, t.Filename)
}

// taskFiles lists the task files in .grit, sorted by name (= by id).
func taskFiles() ([]string, error) {
	if _, err := os.Stat(TaskDir); err != nil {
		return nil, fmt.Errorf("no %s directory here: run `grit init`", TaskDir)
	}
	return filepath.Glob(filepath.Join(TaskDir, "*.md"))
}

// loadTasks parses every task. Files that fail to parse are reported on
// stderr and skipped, so one broken file never hides the others.
func loadTasks() ([]Task, error) {
	files, err := taskFiles()
	if err != nil {
		return nil, err
	}
	tasks := make([]Task, 0, len(files))
	for _, f := range files {
		t, err := ParseTask(f)
		if err != nil {
			fmt.Fprintf(os.Stderr, "grit: warning: skipping %v\n", err)
			continue
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

// findTask resolves a ref to exactly one task.
//
// An exact id or exact slug wins. Otherwise the ref may be an id prefix or a
// slug substring, and it must match exactly one task: an ambiguous ref is an
// error listing the candidates, never a silent pick.
func findTask(ref string) (Task, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return Task{}, fmt.Errorf("empty task ref")
	}
	files, err := taskFiles()
	if err != nil {
		return Task{}, err
	}

	var partial []string
	for _, f := range files {
		id, slug := idString(f), slugFromFilename(f)
		if id == ref || slug == ref {
			return ParseTask(f)
		}
		if strings.HasPrefix(id, ref) || strings.Contains(slug, strings.ToLower(ref)) {
			partial = append(partial, f)
		}
	}

	switch len(partial) {
	case 0:
		return Task{}, fmt.Errorf("no task matches %q", ref)
	case 1:
		return ParseTask(partial[0])
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%q matches %d tasks, use the id:", ref, len(partial))
	for _, f := range partial {
		fmt.Fprintf(&b, "\n  %s  %s", idString(f), slugFromFilename(f))
	}
	return Task{}, fmt.Errorf("%s", b.String())
}

// findByID returns the task with exactly this id.
func findByID(id uint64) (Task, error) {
	files, _ := filepath.Glob(filepath.Join(TaskDir, fmt.Sprintf("%d-*.md", id)))
	if len(files) == 0 {
		return Task{}, fmt.Errorf("no task with id %d", id)
	}
	return ParseTask(files[0])
}

// newTask creates a task file and writes the inverse of each relation into
// its target. The id is the creation time in ms, bumped past any id in use.
func newTask(title string, tags []string, rels []Relation, body string) (Task, []error) {
	id := uint64(time.Now().UnixMilli())
	for {
		if _, err := findByID(id); err != nil {
			break
		}
		id++
	}

	t := Task{
		ID:        id,
		Status:    "open",
		Title:     title,
		Tags:      tags,
		Relations: rels,
		Filename:  filepath.Join(TaskDir, fmt.Sprintf("%d-%s.md", id, makeSlug(title))),
		Body:      bodyWithTitle(title, body),
	}
	if err := writeTask(t); err != nil {
		return Task{}, []error{err}
	}

	var warnings []error
	for _, r := range rels {
		if err := setRelation(r.TargetID, t.ID, inverseType(r.Type)); err != nil {
			warnings = append(warnings, fmt.Errorf("inverse relation on %d not written: %w", r.TargetID, err))
		}
	}
	return t, warnings
}

// bodyWithTitle builds a body: the title heading, then text (if any).
func bodyWithTitle(title, text string) string {
	text = strings.Trim(text, "\n")
	if text == "" {
		return "# " + title + "\n"
	}
	return "# " + title + "\n\n" + text + "\n"
}

// setBody replaces everything after the title heading with text.
func setBody(t *Task, text string) {
	t.Body = bodyWithTitle(t.Title, text)
}

// appendNote adds "- <time> <text>" to the end of the body. Consecutive notes
// form one Markdown list.
func appendNote(t *Task, text string, now time.Time) {
	body := strings.TrimRight(t.Body, "\n")
	lines := strings.Split(body, "\n")
	last := lines[len(lines)-1]
	sep := "\n\n"
	if strings.HasPrefix(last, "- ") {
		sep = "\n"
	}
	t.Body = body + sep + "- " + now.Format("2006-01-02 15:04") + " " + strings.TrimSpace(text) + "\n"
}

// setStatus moves a task to status to; it is an error if it is already there.
func setStatus(t *Task, to string) error {
	if t.Status == to {
		return fmt.Errorf("task %d is already %s", t.ID, to)
	}
	t.Status = to
	return writeTask(*t)
}

// deleteTask removes a task, its asset folder, and every inverse relation
// that points back at it.
func deleteTask(t Task) error {
	for _, r := range t.Relations {
		if err := removeRelation(r.TargetID, t.ID); err != nil {
			fmt.Fprintf(os.Stderr, "grit: warning: relation on %d not removed: %v\n", r.TargetID, err)
		}
	}
	if err := os.Remove(t.Filename); err != nil {
		return err
	}
	return os.RemoveAll(assetDir(t))
}

// assetDir is the task's asset folder: the file path without ".md".
func assetDir(t Task) string {
	dir := strings.TrimSuffix(t.Filename, ".md")
	if dir == t.Filename || filepath.Dir(dir) != filepath.Clean(TaskDir) {
		panic(fmt.Sprintf("grit: bad task filename %q", t.Filename))
	}
	return dir
}

// attachFile copies src into the task's asset folder and returns the
// Markdown link to it, relative to the task file. It never overwrites.
func attachFile(t Task, src string) (string, error) {
	dir := assetDir(t)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	name := filepath.Base(src)
	dst := filepath.Join(dir, name)

	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		if os.IsExist(err) {
			return "", fmt.Errorf("%s already exists", dst)
		}
		return "", err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(dst)
		return "", err
	}
	if err := out.Close(); err != nil {
		return "", err
	}

	target := filepath.Base(dir) + "/" + name
	if strings.ContainsAny(target, " ()") {
		target = "<" + target + ">"
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".avif":
		return "![" + name + "](" + target + ")", nil
	}
	return "[" + name + "](" + target + ")", nil
}

func formatRelations(rels []Relation) string {
	parts := make([]string, len(rels))
	for i, r := range rels {
		parts[i] = fmt.Sprintf("%d:%s", r.TargetID, r.Type)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func idString(filename string) string {
	base := filepath.Base(filename)
	id, _, _ := strings.Cut(base, "-")
	return strings.TrimSuffix(id, ".md")
}

func slugFromFilename(filename string) string {
	base := strings.TrimSuffix(filepath.Base(filename), ".md")
	_, slug, ok := strings.Cut(base, "-")
	if !ok {
		return base
	}
	return slug
}
