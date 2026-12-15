package sql

import (
	"slices"
	"strings"
	"testing"
)

func TestSplit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, text string
		want       []string
		lines      []int
	}{
		{"two statements", "SELECT 1;\nSELECT 2;\n", []string{"SELECT 1;", "SELECT 2;"}, []int{1, 2}},
		{"a comment between them", "-- one\nSELECT 1; /* a ; b */\n\nSELECT 2", []string{"SELECT 1;", "SELECT 2"}, []int{2, 4}},
		{"a nested block comment", "/* a /* b; */ c; */ SELECT 1;", []string{"SELECT 1;"}, []int{1}},
		{"a semicolon in a string", "SELECT 'a;b', E'c\\';d';", []string{"SELECT 'a;b', E'c\\';d';"}, []int{1}},
		{"a semicolon in a quoted name", "SELECT 1 AS \"a;b\";", []string{"SELECT 1 AS \"a;b\";"}, []int{1}},
		{
			"a dollar-quoted body", "CREATE FUNCTION f() RETURNS int AS $body$ SELECT 1; $body$ LANGUAGE sql;\nSELECT $1;",
			[]string{"CREATE FUNCTION f() RETURNS int AS $body$ SELECT 1; $body$ LANGUAGE sql;", "SELECT $1;"},
			[]int{1, 2},
		},
		{
			"a BEGIN ATOMIC body", "CREATE FUNCTION f() RETURNS int LANGUAGE sql BEGIN ATOMIC SELECT 1; SELECT 2; END;\nSELECT 3;",
			[]string{"CREATE FUNCTION f() RETURNS int LANGUAGE sql BEGIN ATOMIC SELECT 1; SELECT 2; END;", "SELECT 3;"},
			[]int{1, 2},
		},
		{
			"a CASE inside a BEGIN ATOMIC body", "CREATE PROCEDURE p() BEGIN ATOMIC SELECT CASE WHEN true THEN 1 END; END;\nSELECT 3;",
			[]string{"CREATE PROCEDURE p() BEGIN ATOMIC SELECT CASE WHEN true THEN 1 END; END;", "SELECT 3;"},
			[]int{1, 2},
		},
		{"a transaction block", "BEGIN;\nSELECT 1;\nCOMMIT;", []string{"BEGIN;", "SELECT 1;", "COMMIT;"}, []int{1, 2, 3}},
		{
			"a drizzle-kit breakpoint", "CREATE TABLE a (id bigint);\n--> statement-breakpoint\nCREATE TABLE b (id bigint);\n",
			[]string{"CREATE TABLE a (id bigint);", "CREATE TABLE b (id bigint);"},
			[]int{1, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var (
				got   []string
				lines []int
			)

			for _, s := range Split(tt.text) {
				got, lines = append(got, s.Text), append(lines, s.Line)
			}

			if !slices.Equal(got, tt.want) || !slices.Equal(lines, tt.lines) {
				t.Errorf("Split = %q at %v, want %q at %v", got, lines, tt.want, tt.lines)
			}
		})
	}
}

func TestWords(t *testing.T) {
	t.Parallel()

	s := Split("create index /* concurrently */ concurrently \"Idx\" on t ('a b') -- note\n;")[0]
	if got := strings.Join(s.Words, " "); got != "CREATE INDEX CONCURRENTLY ON T" {
		t.Errorf("words = %q", got)
	}
}
