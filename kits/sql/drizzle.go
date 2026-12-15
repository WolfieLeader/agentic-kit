package sql

import (
	"path"
	"slices"
	"strings"
)

// pgCore is the module Drizzle's PostgreSQL column builders come from.
const pgCore = "drizzle-orm/pg-core"

// narrowColumns are Drizzle's PostgreSQL builders of 32-bit and 16-bit
// integer columns (drizzle-orm/src/pg-core/columns at v1.0.0-rc.6).
var narrowColumns = []string{"integer", "smallint", "serial", "smallserial"}

// Script reports whether a file is TypeScript or JavaScript source the kit
// reads: not a declaration file.
func Script(file string) bool {
	switch path.Ext(file) {
	case ".ts", ".tsx", ".mts", ".cts", ".js", ".jsx", ".mjs", ".cjs":
		return !strings.HasSuffix(file, ".d.ts") && !strings.HasSuffix(file, ".d.mts") && !strings.HasSuffix(file, ".d.cts")
	}

	return false
}

// CheckSchema reports the column builders of drizzle-orm/pg-core that make a
// column squawk's prefer-timestamp-tz or prefer-bigint rules report in the
// SQL drizzle-kit writes from it: timestamp() without withTimezone: true, and
// integer(), smallint(), serial() and smallserial(). A builder is found under
// the name the file imports it by, or through a namespace import.
func (k *Kit) CheckSchema(file, src string) []Finding {
	tokens := jsTokens(src)
	named, spaces := pgCoreImports(tokens)

	if len(named) == 0 && len(spaces) == 0 {
		return nil
	}

	var found []Finding

	for i, t := range tokens {
		if t.string || i+1 >= len(tokens) || tokens[i+1].text != "(" {
			continue
		}

		var builder string

		switch {
		case i >= 2 && tokens[i-1].text == "." && slices.Contains(spaces, tokens[i-2].text) && !tokens[i-2].string:
			builder = t.text
		case i >= 1 && tokens[i-1].text == ".":
			continue
		default:
			builder = named[t.text]
		}

		switch {
		case builder == "timestamp" && !withTimezone(tokens[i+1:]):
			found = append(found, k.Report(file, t.line, "drizzle-timestamptz", ""))
		case slices.Contains(narrowColumns, builder):
			found = append(found, k.Report(file, t.line, "drizzle-bigint", builder+"()"))
		}
	}

	return found
}

// pgCoreImports returns what a file imports from drizzle-orm/pg-core: the
// local name of each builder it names, and the names of namespace imports.
func pgCoreImports(tokens []jsToken) (map[string]string, []string) {
	named := map[string]string{}

	var spaces []string

	for i, t := range tokens {
		if t.string || t.text != "import" {
			continue
		}

		end := i + 1
		for end < len(tokens) && (tokens[end].string || tokens[end].text != ";") && tokens[end].text != "from" {
			end++
		}

		if end+1 >= len(tokens) || tokens[end].text != "from" || !tokens[end+1].string || tokens[end+1].text != pgCore {
			continue
		}

		spaces = readClause(tokens[i+1:end], named, spaces)
	}

	return named, spaces
}

// readClause reads the clause of one import from drizzle-orm/pg-core into
// named, and returns spaces with its namespace import added.
func readClause(clause []jsToken, named map[string]string, spaces []string) []string {
	for j := 0; j < len(clause); j++ {
		switch {
		case clause[j].text == "*" && j+2 < len(clause) && clause[j+1].text == "as":
			spaces = append(spaces, clause[j+2].text)
			j += 2
		case clause[j].text == "{":
			j = readBraces(clause, j+1, named)
		}
	}

	return spaces
}

// readBraces reads the names between braces from j, each under its local
// name, into named, and returns where the closing brace is.
func readBraces(clause []jsToken, j int, named map[string]string) int {
	for ; j < len(clause) && clause[j].text != "}"; j++ {
		name := clause[j].text
		if name == "," || name == "type" && j+1 < len(clause) && clause[j+1].text != "," && clause[j+1].text != "}" && clause[j+1].text != "as" {
			continue
		}

		local := name
		if j+2 < len(clause) && clause[j+1].text == "as" {
			local = clause[j+2].text
			j += 2
		}

		named[local] = name
	}

	return j
}

// withTimezone reports whether the arguments of a call, from its opening
// parenthesis, set withTimezone to true.
func withTimezone(tokens []jsToken) bool {
	depth := 0

	for i, t := range tokens {
		switch {
		case t.string && t.text != "withTimezone":
		case t.text == "(":
			depth++
		case t.text == ")":
			depth--
			if depth == 0 {
				return false
			}
		case t.text == "withTimezone" && i+2 < len(tokens) && tokens[i+1].text == ":" && tokens[i+2].text == "true" && !tokens[i+2].string:
			return true
		}
	}

	return false
}
