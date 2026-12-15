package sql

import "strings"

// jsToken is one token of TypeScript or JavaScript: a word, a string with its
// value, or one punctuation byte. Comments, template literals and regular
// expressions are skipped.
type jsToken struct {
	text   string
	line   int
	string bool
}

// jsTokens reads the tokens the kit's checks need from TypeScript or
// JavaScript. It is no parser: it tells code from comments and strings, so a
// word in a comment or a string is not taken for code.
func jsTokens(src string) []jsToken {
	var (
		out  []jsToken
		line = 1
		i    int
	)

	last := func() string {
		if len(out) == 0 {
			return ""
		}

		return out[len(out)-1].text
	}

	for i < len(src) {
		c := src[i]

		switch {
		case c == '\n':
			line++
			i++
		case c == ' ' || c == '\t' || c == '\r':
			i++
		case strings.HasPrefix(src[i:], "//"):
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case strings.HasPrefix(src[i:], "/*"):
			end := strings.Index(src[i+2:], "*/")
			if end < 0 {
				end = len(src) - i - 4
			}

			line += strings.Count(src[i:i+end+4], "\n")
			i += end + 4
		case c == '\'' || c == '"':
			start := i
			i++

			for i < len(src) && src[i] != c && src[i] != '\n' {
				if src[i] == '\\' {
					i++
				}

				i++
			}

			value := src[start+1 : min(i, len(src))]
			out = append(out, jsToken{text: value, line: line, string: true})
			i++
		case c == '`':
			i = skipTemplate(src, i, &line)
		case c == '/' && regexCanStart(last()):
			i = skipRegex(src, i)
		case jsWordByte(c):
			start := i
			for i < len(src) && jsWordByte(src[i]) {
				i++
			}

			out = append(out, jsToken{text: src[start:i], line: line})
		default:
			out = append(out, jsToken{text: string(c), line: line})
			i++
		}
	}

	return out
}

// skipTemplate steps over a template literal, the code of its ${} parts
// included, and returns the index after it.
func skipTemplate(src string, i int, line *int) int {
	depth := 0
	i++

	for i < len(src) {
		switch c := src[i]; {
		case c == '\n':
			*line++
		case c == '\\':
			i++
		case depth == 0 && c == '`':
			return i + 1
		case strings.HasPrefix(src[i:], "${"):
			depth++
			i++
		case depth > 0 && c == '{':
			depth++
		case depth > 0 && c == '}':
			depth--
		}

		i++
	}

	return i
}

// regexCanStart reports whether a slash after this token starts a regular
// expression rather than a division.
func regexCanStart(prev string) bool {
	switch prev {
	case "", "(", ",", "=", ":", "[", "!", "&", "|", "?", "{", "}", ";", "return", "typeof", "case", "+", "-", "*", "%", "<", ">", "~", "^":
		return true
	}

	return false
}

func skipRegex(src string, i int) int {
	inClass := false
	i++

	for i < len(src) && src[i] != '\n' {
		switch src[i] {
		case '\\':
			i++
		case '[':
			inClass = true
		case ']':
			inClass = false
		case '/':
			if !inClass {
				i++
				for i < len(src) && jsWordByte(src[i]) {
					i++
				}

				return i
			}
		}

		i++
	}

	return i
}

func jsWordByte(c byte) bool {
	return c == '_' || c == '$' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c >= 0x80
}
