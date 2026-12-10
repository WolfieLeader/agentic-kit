package main

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
)

var (
	gooseDownLine = regexp.MustCompile(`(?i)^\s*--\s*\+goose\s+down\b`)
	contractOKTag = regexp.MustCompile(`(?i)--\s*contract-ok\s*:\s*(.*)$`)

	contractRules = []struct {
		pattern *regexp.Regexp
		why     string
	}{
		{
			regexp.MustCompile(`(?i)\bdrop\s+table\b`),
			"DROP TABLE breaks running code during rolling deploys; split expand/contract or add `-- contract-ok: <reason>`",
		},
		{
			regexp.MustCompile(`(?i)\bdrop\s+column\b`),
			"DROP COLUMN breaks running code still reading the column; split expand/contract or add `-- contract-ok: <reason>`",
		},
		{
			regexp.MustCompile(`(?i)\btruncate\b`),
			"TRUNCATE destroys table data and takes ACCESS EXCLUSIVE lock; add `-- contract-ok: <reason>` if intentional",
		},
		{
			regexp.MustCompile(`(?i)\brename\s+(column|to)\b`),
			"RENAME breaks running code referencing the old name; expand with a new name first or add `-- contract-ok: <reason>`",
		},
		{
			regexp.MustCompile(`(?i)\balter\s+column\b[^;]*\btype\b`),
			"ALTER COLUMN ... TYPE rewrites the table under lock; add a new column or `-- contract-ok: <reason>`",
		},
	}

	addNotNullStmt = regexp.MustCompile(`(?i)\badd\s+(?:column\s+)?(?:if\s+not\s+exists\s+)?\S+\s+[^;]*\bnot\s+null\b`)
	hasDefaultWord = regexp.MustCompile(`(?i)\bdefault\b`)
)

// checkMigrations enforces expand/contract safety on SQL migration files.
// Goose `-- +goose Down` sections are skipped so rollback scripts can drop
// objects they created.
func checkMigrations(repo string, files []string) error {
	root, err := os.OpenRoot(repo)
	if err != nil {
		return fmt.Errorf("open the repository: %w", err)
	}

	var problems []string

	for _, file := range files {
		data, readErr := root.ReadFile(file)
		if readErr != nil {
			return errors.Join(fmt.Errorf("read %s: %w", file, readErr), root.Close())
		}

		problems = append(problems, checkMigrationContent(file, string(data))...)
	}

	closeErr := root.Close()
	if len(problems) > 0 {
		return errors.Join(errors.New(strings.Join(problems, "\n")), closeErr)
	}

	return closeErr
}

type sqlStmt struct {
	startLine int
	sql       string
	approved  bool
	bareTag   int
}

func checkMigrationContent(file, content string) []string {
	var problems []string

	for _, stmt := range parseUpStatements(content) {
		if stmt.bareTag > 0 {
			problems = append(problems, fmt.Sprintf("%s:%d: `-- contract-ok:` requires a non-empty reason", file, stmt.bareTag))
		}

		if stmt.approved {
			continue
		}

		problems = append(problems, checkContractStatement(file, stmt)...)
	}

	return problems
}

type stmtParser struct {
	stmts       []sqlStmt
	buf         strings.Builder
	startLine   int
	approved    bool
	bareTagLine int
}

func (p *stmtParser) flush() {
	text := strings.TrimSpace(p.buf.String())
	if text != "" || p.bareTagLine > 0 {
		p.stmts = append(p.stmts, sqlStmt{
			startLine: p.startLine,
			sql:       text,
			approved:  p.approved,
			bareTag:   p.bareTagLine,
		})
	}

	p.buf.Reset()
	p.startLine = 0
	p.approved = false
	p.bareTagLine = 0
}

func (p *stmtParser) addLine(lineNum int, rawLine string) {
	if m := contractOKTag.FindStringSubmatch(rawLine); m != nil {
		if strings.TrimSpace(m[1]) == "" {
			p.bareTagLine = lineNum
		} else {
			p.approved = true
		}
	}

	code, _, _ := strings.Cut(rawLine, "--")
	parts := strings.Split(code, ";")
	for idx, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			if p.startLine == 0 {
				p.startLine = lineNum
			}

			if p.buf.Len() > 0 {
				p.buf.WriteByte(' ')
			}

			p.buf.WriteString(trimmed)
		}

		if idx < len(parts)-1 {
			p.flush()
		}
	}
}

func parseUpStatements(content string) []sqlStmt {
	var p stmtParser

	for i, rawLine := range strings.Split(content, "\n") {
		if gooseDownLine.MatchString(rawLine) {
			break
		}

		p.addLine(i+1, rawLine)
	}

	p.flush()

	return p.stmts
}

func checkContractStatement(file string, stmt sqlStmt) []string {
	var problems []string

	for _, rule := range contractRules {
		if rule.pattern.MatchString(stmt.sql) {
			problems = append(problems, fmt.Sprintf("%s:%d: %s", file, stmt.startLine, rule.why))
		}
	}

	if addNotNullStmt.MatchString(stmt.sql) && !hasDefaultWord.MatchString(stmt.sql) {
		problems = append(problems, fmt.Sprintf("%s:%d: ADD COLUMN ... NOT NULL without DEFAULT breaks running instances; add a DEFAULT or backfill first, or annotate `-- contract-ok: <reason>`", file, stmt.startLine))
	}

	return problems
}
