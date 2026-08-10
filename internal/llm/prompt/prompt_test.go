package prompt

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
)

// fakeSkillsRoot copies the real internal/skills tree into a temp dir so we
// don't pollute the repo. Returns the temp dir.
func fakeSkillsRoot(t *testing.T) string {
	t.Helper()
	// Build the candidate list from runtime.Caller (works on POSIX + native
	// Windows shells) plus the literal Windows path the CI uses. The first
	// one that os.Stat-succeeds wins.
	candidates := []string{}
	if _, thisFile, _, ok := runtime.Caller(0); ok {
		// thisFile is "<repo>/internal/llm/prompt/prompt_test.go".
		repoRoot := filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(thisFile))))
		candidates = append(candidates, filepath.Join(repoRoot, "internal", "skills"))
		// MSYS-bash mangled path → translate to native Windows.
		if strings.HasPrefix(thisFile, "/c/") {
			translated := "C:" + filepath.ToSlash(strings.TrimPrefix(thisFile, "/c"))
			translated = strings.ReplaceAll(translated, "/", "\\")
			candidates = append(candidates, translated)
		}
	}
	// Absolute fallbacks for environments where runtime.Caller can't see the
	// test source (e.g. some -trimpath configurations).
	candidates = append(candidates,
		filepath.Join("C:", "Project", "ctrl-agent", "internal", "skills"),
		filepath.Join(os.TempDir(), "ctrl-agent-skills-src"),
	)
	var src string
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			src = c
			break
		}
	}
	if src == "" {
		t.Skip("could not locate internal/skills from any candidate path")
	}

	dst, err := os.MkdirTemp(os.TempDir(), "ctrl-agent-skills-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dst) })
	// Mirror only directories that contain a SKILL.md at the right depth.
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		srcCat := filepath.Join(src, e.Name())
		dstCat := filepath.Join(dst, e.Name())
		skills, err := os.ReadDir(srcCat)
		if err != nil {
			continue
		}
		for _, s := range skills {
			if !s.IsDir() {
				continue
			}
			if _, err := os.Stat(filepath.Join(srcCat, s.Name(), "SKILL.md")); err != nil {
				continue
			}
			// Make sure dest dir exists then copy SKILL.md.
			if err := os.MkdirAll(filepath.Join(dstCat, s.Name()), 0o755); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filepath.Join(srcCat, s.Name(), "SKILL.md"))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dstCat, s.Name(), "SKILL.md"), data, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	return dst
}

func TestResolveSkillPath_TwoComponent(t *testing.T) {
	root := fakeSkillsRoot(t)
	cats, _ := os.ReadDir(root)
	if len(cats) == 0 {
		t.Skip("no skills available")
	}
	cat := cats[0].Name()
	skills, _ := os.ReadDir(filepath.Join(root, cat))
	if len(skills) == 0 {
		t.Skip("no skills under first category")
	}
	skill := skills[0].Name()

	path, ok := resolveSkillPath(root, cat+"/"+skill)
	if !ok {
		t.Fatalf("expected to resolve %s/%s", cat, skill)
	}
	if !strings.HasSuffix(path, "SKILL.md") {
		t.Errorf("path does not end in SKILL.md: %s", path)
	}
}

func TestResolveSkillPath_OneComponent(t *testing.T) {
	root := fakeSkillsRoot(t)
	cats, _ := os.ReadDir(root)
	if len(cats) == 0 {
		t.Skip("no skills available")
	}
	cat := cats[0].Name()
	skills, _ := os.ReadDir(filepath.Join(root, cat))
	if len(skills) == 0 {
		t.Skip("no skills under first category")
	}
	skill := skills[0].Name()

	path, ok := resolveSkillPath(root, skill)
	if !ok {
		t.Fatalf("expected to resolve single-component %s", skill)
	}
	if !strings.HasSuffix(path, "SKILL.md") {
		t.Errorf("path does not end in SKILL.md: %s", path)
	}
}

func TestResolveSkillPath_NotFound(t *testing.T) {
	root := fakeSkillsRoot(t)
	if _, ok := resolveSkillPath(root, "definitely-not-a-skill-xyz"); ok {
		t.Error("expected miss for unknown skill")
	}
}

func TestLoadActivatedSkills_Empty(t *testing.T) {
	if got := LoadActivatedSkills(nil); got != "" {
		t.Errorf("expected empty string for nil input, got %q", got)
	}
}

func TestActivatedSkillStore_AddRemove(t *testing.T) {
	// Reset for isolation.
	SetActivatedSkills(nil)

	if !AddActivatedSkill("foo/bar") {
		t.Error("first Add should return true")
	}
	if AddActivatedSkill("foo/bar") {
		t.Error("second Add should return false (already present)")
	}
	AddActivatedSkill("baz/qux")
	got := GetActivatedSkillsPublic()
	sort.Strings(got)
	if len(got) != 2 || got[0] != "baz/qux" || got[1] != "foo/bar" {
		t.Errorf("unexpected active set: %v", got)
	}

	if !RemoveActivatedSkill("foo/bar") {
		t.Error("Remove should return true for present skill")
	}
	if RemoveActivatedSkill("foo/bar") {
		t.Error("Remove should return false for already-removed skill")
	}
	if got := GetActivatedSkillsPublic(); len(got) != 1 || got[0] != "baz/qux" {
		t.Errorf("after remove, expected [baz/qux], got %v", got)
	}

	SetActivatedSkills(nil)
	if got := GetActivatedSkillsPublic(); len(got) != 0 {
		t.Errorf("SetActivatedSkills(nil) should clear, got %v", got)
	}
}
