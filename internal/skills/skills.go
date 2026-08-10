package skills

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Skill represents a single skill loaded from a SKILL.md file.
type Skill struct {
	// Name is the directory name of the skill (e.g. "github-issues").
	Name string
	// Category is the top-level category folder (e.g. "github").
	Category string
	// Path is the absolute path to the skill directory.
	Path string
}

// Category groups skills under a common category name.
type Category struct {
	Name   string
	Skills []Skill
}

// LoadFromDir scans rootDir (which should be the skills/ folder) and returns
// all discovered skills grouped by category, sorted alphabetically.
// Skills are identified by the presence of a SKILL.md file two levels deep:
//
//	<rootDir>/<category>/<skill-name>/SKILL.md
func LoadFromDir(rootDir string) ([]Category, error) {
	catEntries, err := os.ReadDir(rootDir)
	if err != nil {
		return nil, err
	}

	var categories []Category

	for _, catEntry := range catEntries {
		if !catEntry.IsDir() {
			continue
		}
		catName := catEntry.Name()
		catPath := filepath.Join(rootDir, catName)

		skillEntries, err := os.ReadDir(catPath)
		if err != nil {
			continue
		}

		var skillsInCat []Skill
		for _, skillEntry := range skillEntries {
			if !skillEntry.IsDir() {
				continue
			}
			skillName := skillEntry.Name()
			skillPath := filepath.Join(catPath, skillName)
			skillMD := filepath.Join(skillPath, "SKILL.md")

			if _, err := os.Stat(skillMD); err == nil {
				skillsInCat = append(skillsInCat, Skill{
					Name:     skillName,
					Category: catName,
					Path:     skillPath,
				})
			}
		}

		if len(skillsInCat) == 0 {
			continue
		}

		sort.Slice(skillsInCat, func(i, j int) bool {
			return skillsInCat[i].Name < skillsInCat[j].Name
		})

		categories = append(categories, Category{
			Name:   catName,
			Skills: skillsInCat,
		})
	}

	sort.Slice(categories, func(i, j int) bool {
		return categories[i].Name < categories[j].Name
	})

	return categories, nil
}

// SkillsDir returns the path to the embedded skills directory relative to
// the given base directory. It looks for internal/skills next to the binary,
// then falls back to a path relative to the working directory.
func SkillsDir(workingDir string) string {
	// Primary: <workingDir>/internal/skills  (dev / repo checkout)
	candidate := filepath.Join(workingDir, "internal", "skills")
	if fi, err := os.Stat(candidate); err == nil && fi.IsDir() {
		return candidate
	}

	// Secondary: executable's directory
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		candidate = filepath.Join(exeDir, "skills")
		if fi, err := os.Stat(candidate); err == nil && fi.IsDir() {
			return candidate
		}
	}

	return ""
}

// DisplayName converts a kebab-case skill or category name to a readable title.
// e.g. "github-issues" → "Github Issues"
func DisplayName(name string) string {
	parts := strings.Split(name, "-")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, " ")
}
