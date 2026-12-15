package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

// The skill folders of Claude Code and of Codex (code.claude.com/docs/en/skills,
// developers.openai.com/codex/skills). A project that has both keeps them the
// same, best with a link per skill: a copy kept by hand rots.
const (
	claudeSkills = ".claude/skills/"
	codexSkills  = ".agents/skills/"
)

// folderName is a skills folder as a message names it.
func folderName(base, side string) string {
	return base + strings.TrimSuffix(side, "/")
}

// skillMirror checks that, in each folder with both skill folders, every
// skill is in both and the same in both.
func (c *checker) skillMirror(context.Context) error {
	pairs := c.skillFolders()
	if len(pairs) == 0 {
		return inapplicable("no folder has both " + claudeSkills + " and " + codexSkills)
	}

	root, err := os.OpenRoot(c.repo)
	if err != nil {
		return fmt.Errorf("open the repository: %w", err)
	}

	var problems []string

	for _, base := range slices.Sorted(maps.Keys(pairs)) {
		problems = append(problems, c.mirrorProblems(root, base, pairs[base][claudeSkills], pairs[base][codexSkills])...)
	}

	if err = root.Close(); err != nil {
		return err
	}

	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "\n"))
	}

	return nil
}

// skillFolders maps each folder that has both skills folders to the files
// of each side's skills, by their path below the skills folder.
func (c *checker) skillFolders() map[string]map[string]map[string]string {
	all := map[string]map[string]map[string]string{}

	for _, name := range c.names() {
		base, side, rel, ok := skillSide(name)
		if !ok {
			continue
		}

		if all[base] == nil {
			all[base] = map[string]map[string]string{}
		}

		if all[base][side] == nil {
			all[base][side] = map[string]string{}
		}

		// A file right in the skills folder, such as the kit's lock file,
		// belongs to no skill.
		if strings.Contains(rel, "/") && !slices.Contains(c.symlinks, name) && !slices.Contains(c.folders, name) {
			all[base][side][rel] = name
		}
	}

	maps.DeleteFunc(all, func(_ string, sides map[string]map[string]string) bool { return len(sides) < 2 })

	return all
}

// mirrorProblems compares the two skills folders of one folder.
func (c *checker) mirrorProblems(root *os.Root, base string, claude, codex map[string]string) []string {
	var problems []string

	for _, link := range c.symlinks {
		if b, _, _, ok := skillSide(link); ok && b == base {
			if _, statErr := root.Stat(link); statErr != nil {
				problems = append(problems, link+": links to nothing in the repository: point it at a skill folder in "+folderName(base, claudeSkills))
			}
		}
	}

	for _, rel := range slices.Sorted(maps.Keys(claude)) {
		problems = append(problems, mirrorProblem(root, base, rel, claude[rel], codex[rel])...)
	}

	for _, rel := range slices.Sorted(maps.Keys(codex)) {
		if _, ok := claude[rel]; !ok {
			problems = append(problems, fmt.Sprintf("%s is not in %s, which Claude Code reads: move it there, and link %s to it",
				codex[rel], folderName(base, claudeSkills), base+codexSkills+skillOf(rel)))
		}
	}

	return problems
}

// skillSide splits a path in a skills folder into the folder above the
// skills folder, which skills folder, and the path below it.
func skillSide(name string) (base, side, rel string, ok bool) {
	for _, side := range []string{claudeSkills, codexSkills} {
		if i := strings.Index("/"+name, "/"+side); i >= 0 {
			return name[:i], side, name[i+len(side):], true
		}
	}

	return "", "", "", false
}

func skillOf(rel string) string {
	skill, _, _ := strings.Cut(rel, "/")

	return skill
}

// mirrorProblem compares one file of a skill with Codex's copy.
func mirrorProblem(root *os.Root, base, rel, claude, codex string) []string {
	link := fmt.Sprintf("link %s to ../../%s", base+codexSkills+skillOf(rel), claudeSkills+skillOf(rel))

	if codex == "" {
		return []string{fmt.Sprintf("%s is not in %s, so Codex does not see it: %s", claude, folderName(base, codexSkills), link)}
	}

	a, errA := root.ReadFile(claude)
	b, errB := root.ReadFile(codex)

	switch {
	case errA != nil || errB != nil:
		return []string{fmt.Sprintf("read %s and %s: %v", claude, codex, errors.Join(errA, errB))}
	case !bytes.Equal(a, b):
		return []string{fmt.Sprintf("%s and %s differ, so Claude Code and Codex follow different instructions: %s in place of the copy", claude, codex, link)}
	}

	return nil
}
