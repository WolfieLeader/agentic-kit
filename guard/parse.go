package guard

import "strings"

// splitScript tokenizes a POSIX-like shell command into simple command units
// (splitting on ;, &, |, &&, ||, newlines, and grouping parens) while
// respecting single/double quotes and backslash escapes. Any $(...) or `...`
// command substitutions are returned separately for recursive inspection.
func splitScript(src string) ([]cmdUnit, []string) {
	p := &parser{src: src}
	p.parse()

	return p.units, p.subs
}

type parser struct {
	src   string
	pos   int
	units []cmdUnit
	subs  []string
	cur   cmdUnit
	buf   strings.Builder
	inW   bool
	redir string
}

func (p *parser) parse() {
	for p.pos < len(p.src) {
		ch := p.src[p.pos]
		if p.handleChar(ch) {
			continue
		}

		p.buf.WriteByte(ch)
		p.inW = true
		p.pos++
	}

	p.flushWord()
	p.flushUnit()
}

func (p *parser) handleChar(ch byte) bool {
	switch ch {
	case ' ', '\t', '\r':
		p.flushWord()
		p.pos++

		return true
	case '\n', ';', '(', ')':
		p.flushWord()
		p.flushUnit()
		p.pos++

		return true
	case '#':
		if !p.inW {
			p.skipComment()

			return true
		}
	case '&', '|':
		p.handleOperator(ch)

		return true
	case '>', '<':
		p.handleRedir(ch)

		return true
	case '\'':
		p.readSingleQuote()

		return true
	case '"':
		p.readDoubleQuote()

		return true
	case '\\':
		p.readEscape()

		return true
	case '`':
		p.readBacktick()

		return true
	case '$':
		if p.pos+1 < len(p.src) && p.src[p.pos+1] == '(' {
			p.readDollarSub()

			return true
		}
	}

	return false
}

func (p *parser) handleOperator(ch byte) {
	if ch == '&' && p.pos+1 < len(p.src) && p.src[p.pos+1] == '>' {
		p.flushWord()
		p.redir = "&>"
		p.pos += 2

		return
	}

	p.flushWord()
	p.flushUnit()
	p.pos++

	if p.pos < len(p.src) && p.src[p.pos] == ch {
		p.pos++
	}
}

func (p *parser) handleRedir(ch byte) {
	// Keep numeric fd prefix like 2> out of command words.
	if p.inW && allDigits(p.buf.String()) {
		p.buf.Reset()
		p.inW = false
	} else {
		p.flushWord()
	}

	start := p.pos
	p.pos++

	if p.pos < len(p.src) && (p.src[p.pos] == ch || p.src[p.pos] == '|' || p.src[p.pos] == '&') {
		p.pos++
	}

	// Ignore fd duplication like 2>&1 (not a file path).
	if p.src[start:p.pos] == ">&" || p.src[start:p.pos] == "<&" {
		for p.pos < len(p.src) && (p.src[p.pos] >= '0' && p.src[p.pos] <= '9' || p.src[p.pos] == '-') {
			p.pos++
		}

		return
	}

	p.redir = p.src[start:p.pos]
}

func (p *parser) skipComment() {
	for p.pos < len(p.src) && p.src[p.pos] != '\n' {
		p.pos++
	}
}

func (p *parser) readSingleQuote() {
	p.inW = true
	p.pos++ // skip opening '

	for p.pos < len(p.src) {
		if p.src[p.pos] == '\'' {
			p.pos++

			return
		}

		p.buf.WriteByte(p.src[p.pos])
		p.pos++
	}
}

func (p *parser) readDoubleQuote() {
	p.inW = true
	p.pos++ // skip opening "

	for p.pos < len(p.src) {
		ch := p.src[p.pos]
		switch ch {
		case '"':
			p.pos++

			return
		case '\\':
			p.pos++
			if p.pos < len(p.src) {
				p.buf.WriteByte(p.src[p.pos])
				p.pos++
			}
		case '`':
			p.readBacktick()
		case '$':
			if p.pos+1 < len(p.src) && p.src[p.pos+1] == '(' {
				p.readDollarSub()
			} else {
				p.buf.WriteByte(ch)
				p.pos++
			}
		default:
			p.buf.WriteByte(ch)
			p.pos++
		}
	}
}

func (p *parser) readEscape() {
	p.inW = true
	p.pos++

	if p.pos < len(p.src) {
		if p.src[p.pos] != '\n' {
			p.buf.WriteByte(p.src[p.pos])
		}

		p.pos++
	}
}

func (p *parser) readBacktick() {
	p.inW = true
	p.pos++ // skip opening `

	var sub strings.Builder

	for p.pos < len(p.src) {
		ch := p.src[p.pos]
		if ch == '\\' && p.pos+1 < len(p.src) {
			p.pos++
			sub.WriteByte(p.src[p.pos])
			p.pos++

			continue
		}

		if ch == '`' {
			p.pos++

			break
		}

		sub.WriteByte(ch)
		p.pos++
	}

	if s := strings.TrimSpace(sub.String()); s != "" {
		p.subs = append(p.subs, s)
	}
}

func (p *parser) readDollarSub() {
	p.inW = true
	p.pos += 2 // skip $(

	// Arithmetic expansion $((...)) is not a subshell command.
	if p.pos < len(p.src) && p.src[p.pos] == '(' {
		p.skipArithmetic()

		return
	}

	start := p.pos
	depth := 1
	inSingle := false
	inDouble := false

	for p.pos < len(p.src) && depth > 0 {
		ch := p.src[p.pos]
		switch {
		case ch == '\\' && !inSingle && p.pos+1 < len(p.src):
			p.pos += 2

			continue
		case ch == '\'' && !inDouble:
			inSingle = !inSingle
		case ch == '"' && !inSingle:
			inDouble = !inDouble
		case ch == '(' && !inSingle && !inDouble:
			depth++
		case ch == ')' && !inSingle && !inDouble:
			depth--
			if depth == 0 {
				if s := strings.TrimSpace(p.src[start:p.pos]); s != "" {
					p.subs = append(p.subs, s)
				}

				p.pos++

				return
			}
		}

		p.pos++
	}

	if s := strings.TrimSpace(p.src[start:p.pos]); s != "" {
		p.subs = append(p.subs, s)
	}
}

func (p *parser) skipArithmetic() {
	depth := 2
	p.pos++

	for p.pos < len(p.src) && depth > 0 {
		switch p.src[p.pos] {
		case '(':
			depth++
		case ')':
			depth--
		}

		p.pos++
	}
}

func (p *parser) flushWord() {
	if !p.inW {
		return
	}

	word := p.buf.String()
	p.buf.Reset()
	p.inW = false

	if p.redir != "" {
		p.cur.redirs = append(p.cur.redirs, redir{op: p.redir, target: word})
		p.redir = ""

		return
	}

	p.cur.words = append(p.cur.words, word)
}

func (p *parser) flushUnit() {
	if len(p.cur.words) == 0 && len(p.cur.redirs) == 0 {
		return
	}

	p.units = append(p.units, p.cur)
	p.cur = cmdUnit{}
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}

	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}

	return true
}
