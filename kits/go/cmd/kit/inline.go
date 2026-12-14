package main

import (
	"regexp"
	"slices"
	"strings"
)

// awks are the awk programs.
var awks = []string{"awk", "gawk", "mawk", "nawk"}

// awkSystem finds the function that runs a command in an awk program, called
// or named for an indirect call.
var awkSystem = regexp.MustCompile(`\bsystem\b`)

// awkKeywords are the words after which a / opens a regular expression, since
// awk's grammar has an expression start there: print /x/.
var awkKeywords = []string{"print", "printf", "return", "case", "do", "else", "exit", "in"}

// awkRuns says how awk given args runs a command or writes a file, or returns
// "": system() runs one, | pipes to or from one, > redirects print and printf
// to a file, and gawk's @ calls a function a variable names, system included
// (gnu.org/software/gawk/manual/html_node/I_002fO-Functions.html,
// Redirection.html, Getline_002fPipe.html, Indirect-Calls.html). Every word but
// the values of -F and -v is read as program text, since gawk's -e and
// --source, and their abbreviations, give programs too.
func awkRuns(args []string) string {
	values := []string{"-F", "-v", "--field-separator", "--assign"}

	for i := 0; i < len(args); i++ {
		switch arg := args[i]; {
		case !strings.Contains(arg, "=") && slices.ContainsFunc(values, func(option string) bool { return isOption(arg, option) }):
			i++
		case strings.HasPrefix(arg, "-F"), strings.HasPrefix(arg, "-v"), isOption(arg, "--field-separator"), isOption(arg, "--assign"):
		case awkCommand(arg):
			return "and its awk program runs a command with system(), | or @, or writes a file with >"
		}
	}

	return ""
}

// awkCommand says whether awk program text runs a command or writes a file.
// It skips strings, regular expressions and comments: a / opens a regular
// expression where no operand comes before it, as after print or the
// condition of an if, and > redirects inside an action, outside parentheses.
func awkCommand(text string) bool {
	if awkSystem.MatchString(text) || strings.Contains(text, "@") {
		return true
	}

	scan := awkScan{regex: true}

	for i := 0; i < len(text); i++ {
		var runs bool
		if i, runs = scan.next(text, i); runs {
			return true
		}
	}

	return false
}

// awkScan is where a reading of awk program text is.
type awkScan struct {
	// regex says whether a / opens a regular expression, and word is the
	// name or keyword just read.
	regex bool
	word  string
	// braces counts the open braces, and conditions holds the open
	// parentheses, true for the condition of an if, while or for.
	braces     int
	conditions []bool
}

// next reads the token at i and returns where it ends, and whether it runs a
// command or writes a file.
func (s *awkScan) next(text string, i int) (int, bool) {
	c, next := text[i], byte(0)
	if i+1 < len(text) {
		next = text[i+1]
	}

	switch {
	case c == ' ' || c == '\t' || c == '\r':
		return i, false
	case c == '\\' && next == '\n':
		return i + 1, false
	case c == '#':
		return i + strings.IndexByte(text[i:]+"\n", '\n') - 1, false
	case awkWordByte(c):
		end := i + 1
		for end < len(text) && awkWordByte(text[end]) {
			end++
		}

		s.word, s.regex = text[i:end], slices.Contains(awkKeywords, text[i:end])

		return end - 1, false
	case c == '|' && next != '|', c == '>' && s.braces > 0 && len(s.conditions) == 0 && next != '=':
		return i, true
	}

	i = s.punctuation(text, i, next)
	s.word = ""

	return i, false
}

// punctuation reads the string, regular expression or operator at i and
// returns where it ends.
func (s *awkScan) punctuation(text string, i int, next byte) int {
	switch c := text[i]; {
	case c == '"' || c == '/' && s.regex:
		i, s.regex = awkLiteralEnd(text, i), false
	case c == '|' || (c == '+' || c == '-') && next == c:
		i, s.regex = i+1, c == '|'
	case c == '(':
		s.conditions, s.regex = append(s.conditions, slices.Contains([]string{"if", "while", "for"}, s.word)), true
	case c == ')':
		s.regex = len(s.conditions) > 0 && s.conditions[len(s.conditions)-1]
		s.conditions = s.conditions[:max(len(s.conditions)-1, 0)]
	case c == ']':
		s.regex = false
	case c == '{':
		s.braces, s.regex = s.braces+1, true
	case c == '}':
		s.braces, s.regex = max(s.braces-1, 0), true
	default:
		s.regex = true
	}

	return i
}

// awkWordByte says whether a byte is part of an awk name or number.
func awkWordByte(c byte) bool {
	return c == '_' || c == '.' || '0' <= c && c <= '9' || 'a' <= c|0x20 && c|0x20 <= 'z'
}

// awkLiteralEnd returns where the string or regular expression that opens at
// i ends: at its closing quote or slash, which a backslash escapes, or at a
// line break, which awk refuses. A slash in a bracket expression is text, as
// gawk reads [/] and [[:alpha:]/].
func awkLiteralEnd(text string, i int) int {
	quote, brackets := text[i], 0

	for i++; i < len(text); i++ {
		switch c := text[i]; {
		case c == '\\':
			i++
		case c == '\n', c == quote && brackets == 0:
			return i
		case quote == '/' && c == '[' && (brackets == 0 || strings.HasPrefix(text[i+1:], ":")):
			brackets++
		case quote == '/' && c == ']' && brackets > 0 && !strings.HasSuffix(text[:i], "[") && !strings.HasSuffix(text[:i], "[^"):
			brackets--
		}
	}

	return i
}

// sedRuns says how sed given args runs a command or writes a file, or returns
// "": GNU sed's e command and the e flag of s run one, and w, W and the w flag
// of s write one (gnu.org/software/sed/manual/sed.html#Extended-Commands,
// #The-_0022s_0022-Command), unless --sandbox refuses them. A script the kit
// cannot read counts as one that does.
func sedRuns(args []string) string {
	scripts, files, sandbox := sedScripts(args)

	switch {
	case sandbox:
		return ""
	case slices.ContainsFunc(files, func(file string) bool { return file == "-" || namesInput(file) }):
		return "and sed reads its script from its input, which a here-document the rule does not match fills with anything"
	case slices.ContainsFunc(scripts, func(script string) bool { return sedCommand(script, false) || sedCommand(script, true) }):
		return "and its sed script runs a command with e, or writes a file with w or W"
	}

	return ""
}

// sedScripts returns the scripts of a sed command, the files it reads scripts
// from, and whether it runs them in --sandbox. A script is an -e value or,
// with no -e or -f before it, the first operand, which BSD sed, stopping
// there, and GNU sed, reading options past it, both take for the script.
func sedScripts(args []string) (scripts, files []string, sandbox bool) {
	operand := true

	for i := 0; i < len(args); i++ {
		kind, value, last := sedOption(args, i)

		switch kind {
		case '-':
			if operand && i+1 < len(args) {
				scripts = append(scripts, args[i+1])
			}

			return scripts, files, sandbox
		case 's':
			sandbox = true
		case 'e':
			scripts, operand = append(scripts, value), false
		case 'f':
			files, operand = append(files, value), false
		case 'o':
			if operand {
				scripts, operand = append(scripts, value), false
			}
		}

		i = last
	}

	return scripts, files, sandbox
}

// sedOption reads the word of a sed command at i and returns what it is: e
// for a script, f for a file of one, s for --sandbox, o for an operand, - for
// the -- that ends the options, or 0 for another option; the script, file or
// operand; and the index of the last word it takes. Short options share a
// word, as -nes/x/y/ is -n -e s/x/y/; -i takes the rest of its word for a
// suffix, and -l is a flag in BSD sed, where GNU sed takes a length.
func sedOption(args []string, i int) (kind byte, value string, last int) {
	arg := args[i]
	long, attached, _ := strings.Cut(arg, "=")

	take := func(rest string) (string, int) {
		if rest != "" || i+1 >= len(args) {
			return rest, i
		}

		return args[i+1], i + 1
	}

	switch {
	case arg == "--":
		return '-', "", i
	case arg == "-" || !strings.HasPrefix(arg, "-"):
		return 'o', arg, i
	case isOption(long, "--sandbox"):
		return 's', "", i
	case isOption(long, "--expression"):
		value, last = take(attached)
		return 'e', value, last
	case isOption(long, "--file"):
		value, last = take(attached)
		return 'f', value, last
	case isOption(long, "--line-length"):
		_, last = take(attached)
		return 0, "", last
	case !strings.HasPrefix(arg, "--"):
		if at := strings.IndexAny(arg, "efiI"); at > 0 && (arg[at] == 'e' || arg[at] == 'f') {
			value, last = take(arg[at+1:])
			return arg[at], value, last
		}
	}

	return 0, "", i
}

// sedCommand says whether a sed script runs a command or writes a file, or is
// one the kit cannot read. With brackets, a delimiter in a bracket expression
// of a regular expression is text, as BSD sed reads it; GNU sed ends the
// expression there.
func sedCommand(script string, brackets bool) bool {
	for i := 0; ; {
		i = skipping(script, i, " \t\n;")

		switch {
		case i >= len(script):
			return false
		case script[i] == '#':
			i += strings.IndexByte(script[i:]+"\n", '\n')

			continue
		}

		var ok bool
		if i, ok = sedAddresses(script, i, brackets); !ok || i >= len(script) {
			return true
		}

		if script[i] == '{' {
			i++

			continue
		}

		if i, ok = sedArguments(script, i+1, script[i], brackets); !ok {
			return true
		}

		if i = skipping(script, i, " \t"); i < len(script) && strings.IndexByte(";\n}#", script[i]) < 0 {
			return true
		}
	}
}

// sedArguments returns where the arguments of a sed command, which start at
// i, end, and false when the command runs a command or writes a file, or is
// one the kit does not know: e, w and W.
func sedArguments(script string, i int, command byte, brackets bool) (int, bool) {
	upTo := func(stops string) int {
		if end := strings.IndexAny(script[i:], stops); end >= 0 {
			return i + end
		}

		return len(script)
	}

	switch {
	case strings.IndexByte("}=dDFgGhHnNpPxz", command) >= 0:
		return i, true
	case strings.IndexByte("lLqQ", command) >= 0:
		return skipping(script, i, " \t0123456789"), true
	case strings.IndexByte("aic", command) >= 0:
		// The text runs to the end of the line, which a backslash continues.
		for ; i < len(script) && script[i] != '\n'; i++ {
			if script[i] == '\\' {
				i++
			}
		}

		return i, true
	case command == 'r' || command == 'R':
		return upTo("\n"), true
	case strings.IndexByte("btT:v", command) >= 0:
		return upTo(";\n"), true
	case command == 's' || command == 'y':
		return sedReplace(script, i, command, brackets)
	}

	return i, false
}

// sedAddresses returns where the addresses of a command, which start at i,
// end, past the ! after them, and false when it cannot read them: one, or two
// with a comma between.
func sedAddresses(script string, i int, brackets bool) (int, bool) {
	i, ok := sedAddress(script, i, brackets)
	if i = skipping(script, i, " \t"); ok && i < len(script) && script[i] == ',' {
		i, ok = sedAddress(script, skipping(script, i+1, " \t"), brackets)
	}

	return skipping(script, i, " \t!"), ok
}

// sedAddress returns where the address at i ends, if there is one, and false
// when it cannot read it: a line number, first~step, $, +N, ~N, /regex/ or
// \cregexc, with GNU sed's I and M flags.
func sedAddress(script string, i int, brackets bool) (int, bool) {
	if i >= len(script) {
		return i, false
	}

	switch c := script[i]; {
	case c == '$':
		return i + 1, true
	case c == '+' || c == '~' || '0' <= c && c <= '9':
		return skipping(script, i+1, "~0123456789"), true
	case c == '/' || c == '\\':
		if c == '\\' {
			i++
		}

		if i >= len(script) {
			return i, false
		}

		if i = sedDelimited(script, i+1, script[i], brackets); i < 0 {
			return i, false
		}

		return skipping(script, i, "IM"), true
	}

	return i, true
}

// skipping returns where the bytes of set that start at i in text end.
func skipping(text string, i int, set string) int {
	return len(text) - len(strings.TrimLeft(text[i:], set))
}

// sedReplace returns where the s or y command whose delimiter is at i ends,
// past the flags of s, and false when it cannot read it.
func sedReplace(script string, i int, command byte, brackets bool) (int, bool) {
	if i >= len(script) || script[i] == '\\' || script[i] == '\n' {
		return i, false
	}

	delimiter := script[i]

	if i = sedDelimited(script, i+1, delimiter, brackets); i < 0 {
		return i, false
	}

	// BSD sed reads brackets in both parts of y, and in neither the
	// replacement of s.
	if i = sedDelimited(script, i, delimiter, brackets && command == 'y'); i < 0 {
		return i, false
	}

	for command == 's' && i < len(script) && strings.IndexByte("gpiImM0123456789", script[i]) >= 0 {
		i++
	}

	return i, true
}

// sedDelimited returns where the text from i up to a delimiter no backslash
// escapes ends, past the delimiter, or -1 when a line break or the end comes
// first. With brackets, a bracket expression is skipped as BSD sed's
// compile_ccl reads it.
func sedDelimited(script string, i int, delimiter byte, brackets bool) int {
	for ; i < len(script); i++ {
		switch c := script[i]; {
		case c == '\\':
			i++
		case c == delimiter:
			return i + 1
		case c == '\n':
			return -1
		case brackets && c == '[' && delimiter != '[':
			if i = bracketEnd(script, i); i < 0 {
				return -1
			}
		}
	}

	return -1
}

// bracketEnd returns where the bracket expression that opens at i ends, at
// its ], as BSD sed reads it: a ] first is text, [: :], [. .] and [= =] hold
// a class, and a backslash is text but in \n. It returns -1 when no ] ends it.
func bracketEnd(script string, i int) int {
	i++
	if strings.HasPrefix(script[i:], "^") {
		i++
	}

	if strings.HasPrefix(script[i:], "]") {
		i++
	}

	for ; i < len(script) && script[i] != ']'; i++ {
		switch {
		case script[i] == '[' && i+1 < len(script) && strings.IndexByte(".:=", script[i+1]) >= 0:
			end := strings.Index(script[i+2:], string(script[i+1])+"]")
			if end < 0 {
				return -1
			}

			i += end + 3
		case strings.HasPrefix(script[i:], `\n`):
			i++
		}
	}

	if i >= len(script) {
		return -1
	}

	return i
}
