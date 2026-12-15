package sql

import (
	"strings"
	"unicode/utf8"
)

// Statement is one SQL statement of a file.
type Statement struct {
	// Text is the statement as written, from its first word to its
	// semicolon, comments inside it included.
	Text string
	// Line is the line its first word is on, counted from 1.
	Line int
	// Words are its words outside strings, quoted names and comments, in
	// upper case and in order: what the kit reads to tell what it does.
	Words []string
}

// Split cuts SQL into statements the way psql does (src/bin/psql/psqlscan.l):
// a semicolon ends a statement unless it is inside a string, a quoted name,
// a dollar-quoted body, a comment, parentheses, or the BEGIN ... END body of
// a CREATE FUNCTION or CREATE PROCEDURE. A statement with no semicolon at the
// end of the text is kept too. Comments between statements are dropped.
func Split(text string) []Statement {
	var (
		out   []Statement
		lx    = lexer{text: text, line: 1}
		start = -1
		cur   Statement
		paren int
		begin int
	)

	finish := func(end int) {
		if start >= 0 {
			cur.Text = strings.TrimSpace(text[start:end])
			out = append(out, cur)
		}

		start, cur, paren, begin = -1, Statement{}, 0, 0
	}

	for !lx.done() {
		if lx.skipSpaceAndComments() {
			continue
		}

		if start < 0 {
			start, cur.Line = lx.pos, lx.line
		}

		c := lx.text[lx.pos]

		switch {
		case c == ';':
			lx.advance(1)

			if paren == 0 && begin == 0 {
				finish(lx.pos)
			}
		case c == '(':
			paren++

			lx.advance(1)
		case c == ')':
			paren = max(paren-1, 0)

			lx.advance(1)
		case c == '\'':
			lx.quoted('\'', lx.pos > 0 && (lx.text[lx.pos-1] == 'E' || lx.text[lx.pos-1] == 'e') && (lx.pos < 2 || !wordByte(lx.text[lx.pos-2])))
		case c == '"':
			lx.quoted('"', false)
		case c == '$' && lx.dollarQuote():
		case wordByte(c):
			word := strings.ToUpper(lx.word())
			cur.Words = append(cur.Words, word)

			if routine(cur.Words) && paren == 0 {
				switch {
				case word == "BEGIN":
					begin++
				case word == "CASE" && begin > 0:
					begin++
				case word == "END" && begin > 0:
					begin--
				}
			}
		default:
			lx.advance(1)
		}
	}

	finish(len(text))

	return out
}

// routine reports whether the words begin CREATE [OR REPLACE] FUNCTION or
// PROCEDURE, the statements whose BEGIN ATOMIC body holds semicolons.
func routine(words []string) bool {
	if len(words) > 1 && words[0] == "CREATE" {
		rest := words[1:]
		if len(rest) > 2 && rest[0] == "OR" && rest[1] == "REPLACE" {
			rest = rest[2:]
		}

		return rest[0] == "FUNCTION" || rest[0] == "PROCEDURE"
	}

	return false
}

type lexer struct {
	text string
	pos  int
	line int
}

func (l *lexer) done() bool { return l.pos >= len(l.text) }

func (l *lexer) advance(n int) {
	end := min(l.pos+n, len(l.text))
	l.line += strings.Count(l.text[l.pos:end], "\n")
	l.pos = end
}

// skipSpaceAndComments steps over white space or one comment, and reports
// whether it did.
func (l *lexer) skipSpaceAndComments() bool {
	rest := l.text[l.pos:]

	switch {
	case rest[0] == ' ' || rest[0] == '\t' || rest[0] == '\n' || rest[0] == '\r' || rest[0] == '\f':
		l.advance(1)
	case strings.HasPrefix(rest, "--"):
		end := strings.IndexByte(rest, '\n')
		if end < 0 {
			end = len(rest)
		}

		l.advance(end)
	case strings.HasPrefix(rest, "/*"):
		// Block comments nest in PostgreSQL.
		depth, i := 0, 0

		for i < len(rest) {
			switch {
			case strings.HasPrefix(rest[i:], "/*"):
				depth++
				i += 2
			case strings.HasPrefix(rest[i:], "*/"):
				depth--
				i += 2
			default:
				i++
			}

			if depth == 0 {
				break
			}
		}

		l.advance(i)
	default:
		return false
	}

	return true
}

// quoted steps over a string or a quoted name: a doubled quote stays inside,
// and with backslashes a backslash escapes the next byte.
func (l *lexer) quoted(quote byte, backslashes bool) {
	i := l.pos + 1

	for i < len(l.text) {
		switch c := l.text[i]; {
		case backslashes && c == '\\':
			i += 2
		case c == quote && i+1 < len(l.text) && l.text[i+1] == quote:
			i += 2
		case c == quote:
			l.advance(i + 1 - l.pos)

			return
		default:
			i++
		}
	}

	l.advance(len(l.text) - l.pos)
}

// dollarQuote steps over a dollar-quoted body when one starts here, and
// reports whether it did. $1 is a parameter and a$b a name, not a quote.
func (l *lexer) dollarQuote() bool {
	if l.pos > 0 && wordByte(l.text[l.pos-1]) {
		return false
	}

	tag, _, ok := strings.Cut(l.text[l.pos+1:], "$")
	if !ok {
		return false
	}

	if tag != "" && (tag[0] >= '0' && tag[0] <= '9' || strings.IndexFunc(tag, func(r rune) bool { return r > utf8.RuneSelf || !wordByte(byte(r)) }) >= 0) {
		return false
	}

	delimiter := "$" + tag + "$"
	body := strings.Index(l.text[l.pos+len(delimiter):], delimiter)

	if body < 0 {
		l.advance(len(l.text) - l.pos)
	} else {
		l.advance(len(delimiter) + body + len(delimiter))
	}

	return true
}

func (l *lexer) word() string {
	end := l.pos
	for end < len(l.text) && (wordByte(l.text[end]) || l.text[end] == '$') {
		end++
	}

	word := l.text[l.pos:end]
	l.advance(end - l.pos)

	return word
}

// wordByte reports whether c can be part of a word: a letter, a digit, an
// underscore, or a byte of a character beyond ASCII.
func wordByte(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c >= utf8.RuneSelf
}
