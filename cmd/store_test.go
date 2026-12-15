package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// inTempGrit runs the test inside a fresh directory holding an empty .grit.
func inTempGrit(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := os.Mkdir(TaskDir, 0755); err != nil {
		t.Fatal(err)
	}
}

func mustNew(t *testing.T, title string, tags []string, rels []Relation, body string) Task {
	t.Helper()
	task, errs := newTask(title, tags, rels, body)
	if len(errs) > 0 {
		t.Fatalf("newTask(%q): %v", title, errs)
	}
	return task
}

func mustFind(t *testing.T, ref string) Task {
	t.Helper()
	task, err := findTask(ref)
	if err != nil {
		t.Fatalf("findTask(%q): %v", ref, err)
	}
	return task
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestWriteKeepsUnknownKeysAndBody(t *testing.T) {
	inTempGrit(t)
	path := filepath.Join(TaskDir, "100-hand-made.md")
	src := "---\nid: 100\nstatus: open\ntags: [a]\nrelations: []\npriority: high\n---\n# Hand made\n\nbody line\n\n```\n---\n```\n"
	os.WriteFile(path, []byte(src), 0644)

	task := mustFind(t, "100")
	task.Tags = append(task.Tags, "b")
	if err := writeTask(task); err != nil {
		t.Fatal(err)
	}

	got := readFile(t, path)
	want := strings.Replace(src, "tags: [a]", "tags: [a, b]", 1)
	if got != want {
		t.Fatalf("rewrite changed the file:\n got: %q\nwant: %q", got, want)
	}
}

func TestFindTaskRefs(t *testing.T) {
	inTempGrit(t)
	one := mustNew(t, "auth one", nil, nil, "")
	two := mustNew(t, "auth two", nil, nil, "")
	mustNew(t, "auth", nil, nil, "")

	if got := mustFind(t, "auth-two"); got.ID != two.ID {
		t.Errorf("exact slug: got %d, want %d", got.ID, two.ID)
	}
	if got := mustFind(t, "auth"); got.Title != "auth" {
		t.Errorf("exact slug must beat substrings, got %q", got.Title)
	}
	if got := mustFind(t, "one"); got.ID != one.ID {
		t.Errorf("unique substring: got %d, want %d", got.ID, one.ID)
	}
	_, err := findTask("auth-")
	if err == nil || !strings.Contains(err.Error(), "matches 2 tasks") {
		t.Errorf("ambiguous ref must fail listing candidates, got %v", err)
	}
	if _, err := findTask("nope"); err == nil {
		t.Error("unknown ref must fail")
	}
}

func TestNewTaskIDsNeverCollide(t *testing.T) {
	inTempGrit(t)
	seen := map[uint64]bool{}
	for i := 0; i < 20; i++ {
		task := mustNew(t, "same title", nil, nil, "")
		if seen[task.ID] {
			t.Fatalf("id %d reused", task.ID)
		}
		seen[task.ID] = true
	}
}

func TestRelateWritesBothSidesAndDeleteCleansUp(t *testing.T) {
	inTempGrit(t)
	a := mustNew(t, "alpha", nil, nil, "")
	b := mustNew(t, "beta", nil, nil, "")

	if _, err := relateTasks("alpha", "beta", RelBlocks); err != nil {
		t.Fatal(err)
	}
	a, b = mustFind(t, "alpha"), mustFind(t, "beta")
	if len(a.Relations) != 1 || a.Relations[0] != (Relation{b.ID, RelBlocks}) {
		t.Fatalf("alpha relations = %v", a.Relations)
	}
	if len(b.Relations) != 1 || b.Relations[0] != (Relation{a.ID, RelBlockedBy}) {
		t.Fatalf("beta relations = %v", b.Relations)
	}
	if _, err := relateTasks("alpha", "alpha", RelBlocks); err == nil {
		t.Error("self relation must fail")
	}

	src := filepath.Join(t.TempDir(), "shot.png")
	os.WriteFile(src, []byte("png"), 0644)
	if _, err := attachFile(a, src); err != nil {
		t.Fatal(err)
	}

	if err := deleteTask(a); err != nil {
		t.Fatal(err)
	}
	if b = mustFind(t, "beta"); len(b.Relations) != 0 {
		t.Errorf("beta still points at deleted alpha: %v", b.Relations)
	}
	if _, err := os.Stat(assetDir(a)); !os.IsNotExist(err) {
		t.Errorf("asset folder survived delete: %v", err)
	}
}

func TestBlockedOnlyByOpenTasks(t *testing.T) {
	inTempGrit(t)
	mustNew(t, "blocker", nil, nil, "")
	mustNew(t, "waiting", nil, nil, "")
	if _, err := relateTasks("waiting", "blocker", RelBlockedBy); err != nil {
		t.Fatal(err)
	}

	blocked := func() bool {
		tasks, _ := loadTasks()
		var waiting Task
		for _, task := range tasks {
			if task.Title == "waiting" {
				waiting = task
			}
		}
		v, _ := newResolver(tasks)(waiting)("blocked")
		return v.(bool)
	}

	if !blocked() {
		t.Fatal("waiting should be blocked by an open blocker")
	}
	blocker := mustFind(t, "blocker")
	if err := setStatus(&blocker, "closed"); err != nil {
		t.Fatal(err)
	}
	if blocked() {
		t.Fatal("a closed blocker must not block")
	}
}

func TestBodyAndNotes(t *testing.T) {
	inTempGrit(t)
	task := mustNew(t, "write docs", nil, nil, "line1\nline2\n")
	if want := "# write docs\n\nline1\nline2\n"; task.Body != want {
		t.Fatalf("body = %q, want %q", task.Body, want)
	}

	setBody(&task, "replaced")
	now := time.Date(2026, 12, 15, 9, 30, 0, 0, time.UTC)
	appendNote(&task, "first", now)
	appendNote(&task, "second", now)
	if err := writeTask(task); err != nil {
		t.Fatal(err)
	}

	got := mustFind(t, "write-docs").Body
	want := "# write docs\n\nreplaced\n\n- 2026-12-15 09:30 first\n- 2026-12-15 09:30 second\n"
	if got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}

func TestSetStatus(t *testing.T) {
	inTempGrit(t)
	task := mustNew(t, "x", nil, nil, "status: open in the body")
	if err := setStatus(&task, "closed"); err != nil {
		t.Fatal(err)
	}
	if err := setStatus(&task, "closed"); err == nil {
		t.Error("closing a closed task must fail")
	}
	got := mustFind(t, "x")
	if got.Status != "closed" || !strings.Contains(got.Body, "status: open in the body") {
		t.Fatalf("status %q, body %q", got.Status, got.Body)
	}
}

func TestAttachFile(t *testing.T) {
	inTempGrit(t)
	task := mustNew(t, "has assets", nil, nil, "")
	dir := t.TempDir()
	img := filepath.Join(dir, "my shot.png")
	os.WriteFile(img, []byte("png"), 0644)
	doc := filepath.Join(dir, "spec.pdf")
	os.WriteFile(doc, []byte("pdf"), 0644)

	folder := filepath.Base(assetDir(task))
	link, err := attachFile(task, img)
	if err != nil {
		t.Fatal(err)
	}
	if want := "![my shot.png](<" + folder + "/my shot.png>)"; link != want {
		t.Errorf("image link = %q, want %q", link, want)
	}
	if link, _ = attachFile(task, doc); link != "[spec.pdf]("+folder+"/spec.pdf)" {
		t.Errorf("file link = %q", link)
	}
	if got := readFile(t, filepath.Join(assetDir(task), "spec.pdf")); got != "pdf" {
		t.Errorf("copied content = %q", got)
	}
	if _, err := attachFile(task, doc); err == nil {
		t.Error("attaching over an existing file must fail")
	}

	tasks, _ := loadTasks()
	if len(tasks) != 1 {
		t.Errorf("asset folder must not show up as a task, got %d tasks", len(tasks))
	}
}
