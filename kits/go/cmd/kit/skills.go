package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

const (
	maxSkillNameLen = 64
	maxSkillDescLen = 250
)

var skillNamePattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

type skillFrontmatter struct {
	Name          string            `yaml:"name"`
	Description   string            `yaml:"description"`
	License       string            `yaml:"license"`
	Compatibility string            `yaml:"compatibility"`
	Metadata      map[string]string `yaml:"metadata"`
	AllowedTools  string            `yaml:"allowed-tools"`
}

func skillFile(file string) bool {
	if path.Base(file) != "SKILL.md" {
		return false
	}

	return slices.Contains(strings.Split(path.Dir(file), "/"), "skills")
}

// checkSkills validates every SKILL.md in files against the AAIF agentskills.io
// frontmatter and structure contract.
func checkSkills(repo string, files []string) error {
	root, err := os.OpenRoot(repo)
	if err != nil {
		return fmt.Errorf("open the repository: %w", err)
	}

	var (
		problems []string
		seen     = map[string]string{}
	)

	for _, file := range files {
		data, readErr := root.ReadFile(file)
		if readErr != nil {
			return errors.Join(fmt.Errorf("read %s: %w", file, readErr), root.Close())
		}

		name, fileProblems := validateSkill(file, string(data))
		problems = append(problems, fileProblems...)

		if name != "" {
			if prev, dup := seen[name]; dup {
				problems = append(problems, fmt.Sprintf("%s: duplicate skill name %q (already defined in %s)", file, name, prev))
			} else {
				seen[name] = file
			}
		}
	}

	closeErr := root.Close()
	if len(problems) > 0 {
		return errors.Join(errors.New(strings.Join(problems, "\n")), closeErr)
	}

	return closeErr
}

func validateSkill(file, content string) (string, []string) {
	front, body, err := splitFrontmatter(content)
	if err != nil {
		return "", []string{fmt.Sprintf("%s: %v", file, err)}
	}

	var meta skillFrontmatter

	dec := yaml.NewDecoder(bytes.NewBufferString(front))
	dec.KnownFields(true)

	if err = dec.Decode(&meta); err != nil && !errors.Is(err, io.EOF) {
		return "", []string{fmt.Sprintf("%s: invalid YAML frontmatter: %v", file, err)}
	}

	var problems []string

	problems = append(problems, validateSkillName(file, meta.Name)...)
	problems = append(problems, validateSkillDescription(file, meta.Description)...)

	if strings.TrimSpace(body) == "" {
		problems = append(problems, file+": skill body after frontmatter is empty")
	}

	return meta.Name, problems
}

func validateSkillName(file, name string) []string {
	var problems []string

	if name == "" {
		return []string{file + ": frontmatter is missing required `name`"}
	}

	if len(name) > maxSkillNameLen {
		problems = append(problems, fmt.Sprintf("%s: skill name %q is %d characters (max %d)", file, name, len(name), maxSkillNameLen))
	}

	if !skillNamePattern.MatchString(name) {
		problems = append(problems, fmt.Sprintf("%s: skill name %q must be lowercase kebab-case", file, name))
	}

	folder := path.Base(path.Dir(file))
	if folder != "." && folder != "skills" && name != folder {
		problems = append(problems, fmt.Sprintf("%s: skill name %q does not match parent folder %q", file, name, folder))
	}

	return problems
}

func validateSkillDescription(file, desc string) []string {
	trimmed := strings.TrimSpace(desc)
	if trimmed == "" {
		return []string{file + ": frontmatter is missing required `description`"}
	}

	if len(trimmed) > maxSkillDescLen {
		return []string{fmt.Sprintf("%s: description is %d characters (max %d)", file, len(trimmed), maxSkillDescLen)}
	}

	return nil
}

func splitFrontmatter(content string) (string, string, error) {
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	if len(lines) < 3 || strings.TrimSpace(lines[0]) != "---" {
		return "", "", errors.New("missing opening `---` YAML frontmatter delimiter on line 1")
	}

	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			return strings.Join(lines[1:i], "\n"), strings.Join(lines[i+1:], "\n"), nil
		}
	}

	return "", "", errors.New("missing closing `---` YAML frontmatter delimiter")
}
