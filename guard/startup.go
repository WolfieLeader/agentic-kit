package guard

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"mvdan.cc/sh/v3/expand"
	"mvdan.cc/sh/v3/syntax"
)

// Startup holds the aliases and functions the user's shell startup files
// define. Claude Code sources ~/.zshrc or ~/.bashrc and applies the aliases
// and functions it captures to each command
// (https://code.claude.com/docs/en/tools-reference#bash-tool-behavior), so
// a command may call them by name.
type Startup struct {
	aliases map[string]string
	// functions holds each function's body as a { … } group.
	functions map[string]string
	// cache is the file the table was saved to, which commands may not
	// change, or "".
	cache string
	// err says why the table is empty or was not saved.
	err error
}

// Err says why the shell's aliases and functions could not be loaded or
// saved, or returns nil. Without them, commands are judged as written.
func (s *Startup) Err() error {
	if s == nil {
		return nil
	}

	return s.err
}

func (s *Startup) alias(name string) (string, bool) {
	if s == nil {
		return "", false
	}

	text, ok := s.aliases[name]

	return text, ok
}

func (s *Startup) function(name string) (string, bool) {
	if s == nil {
		return "", false
	}

	text, ok := s.functions[name]

	return text, ok
}

// cacheRoot is the directory that holds the guard's cache, two levels above
// the file the table was saved to, or "".
func (s *Startup) cacheRoot() string {
	if s == nil || s.cache == "" {
		return ""
	}

	return filepath.Dir(filepath.Dir(s.cache))
}

// startupTimeout bounds how long the user's shell may take to print its
// aliases and functions.
const startupTimeout = 3 * time.Second

// maxStartup bounds the size of the table the shell prints.
const maxStartup = 8 << 20

// startupScripts print each alias and function as NUL-separated records:
// "a" name value, "f" name body for zsh or "f" name definition for bash,
// and for bash one "A" record with the output of alias -p. zsh's aliases
// and functions parameters hold what its alias and functions builtins list
// (zshmodules(1), zsh/parameter); bash prints aliases with alias -p and
// functions with declare -f (bash(1), SHELL BUILTIN COMMANDS).
var startupScripts = map[string]string{
	"zsh": `for k v in "${(@kv)aliases}"; do printf 'a\0%s\0%s\0' "$k" "$v"; done
for k v in "${(@kv)functions}"; do printf 'f\0%s\0%s\0' "$k" "$v"; done`,
	"bash": `printf 'A\0'; alias -p; printf '\0'
declare -F | while read -r _ _ n; do printf 'f\0%s\0' "$n"; declare -f "$n"; printf '\0'; done`,
}

// startupKind returns zsh or bash for a shell path, or "" for a shell the
// guard does not read.
func startupKind(shell string) string {
	switch base := filepath.Base(shell); {
	case strings.Contains(base, "zsh"):
		return "zsh"
	case strings.Contains(base, "bash"):
		return "bash"
	}

	return ""
}

// LoadStartup runs shell, the user's login shell, as an interactive shell
// to read the aliases and functions its startup files define. It saves the
// table in cacheDir under session, a hook payload's session_id, so a
// session runs the shell once; an empty session or cacheDir loads it every
// time. A shell other than zsh or bash, one that fails, or one that takes
// longer than three seconds yields an empty table, and Err says why.
func LoadStartup(ctx context.Context, shell, session, cacheDir string) *Startup {
	kind := startupKind(shell)
	if kind == "" {
		return &Startup{err: errors.New("the shell is neither zsh nor bash")}
	}

	cache := ""
	if session != "" && cacheDir != "" {
		sum := sha256.Sum256([]byte(shell + "\x00" + session))
		cache = filepath.Join(cacheDir, hex.EncodeToString(sum[:16]))
	}

	if cache != "" {
		if data, ok := readRegular(cache, maxStartup); ok {
			s := parseStartup(kind, []byte(data))
			s.cache = cache

			return s
		}
	}

	data, runErr := runStartup(ctx, shell, kind)
	if runErr != nil {
		data = []byte(startupFailed)
	}

	s := parseStartup(kind, data)
	if runErr != nil {
		s.err = runErr
	}

	if cache != "" {
		s.cache = cache
		s.err = errors.Join(s.err, saveStartup(cache, data))
	}

	return s
}

// startupFailed is what the cache holds when the shell could not print the
// table, so later commands in the session do not wait for it again.
const startupFailed = "failed\x00"

func runStartup(ctx context.Context, shell, kind string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, startupTimeout)
	defer cancel()

	var out bytes.Buffer

	cmd := exec.CommandContext(ctx, shell, "-i", "-c", startupScripts[kind])
	cmd.Stdout = &limitWriter{w: &out, n: maxStartup}
	cmd.WaitDelay = 100 * time.Millisecond

	if err := cmd.Run(); err != nil {
		return nil, err
	}

	return out.Bytes(), nil
}

// limitWriter keeps the first n bytes written to it and drops the rest.
type limitWriter struct {
	w *bytes.Buffer
	n int
}

func (l *limitWriter) Write(p []byte) (int, error) {
	if room := l.n - l.w.Len(); room > 0 {
		l.w.Write(p[:min(len(p), room)])
	}

	return len(p), nil
}

// startupMaxAge is how long a saved table is kept before a later save
// removes it.
const startupMaxAge = 7 * 24 * time.Hour

// saveStartup writes the table to path, replacing any older one, and removes
// tables from sessions that ended long ago. After a failure the next
// command loads the table again.
func saveStartup(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	var errs []error

	entries, err := os.ReadDir(dir)
	errs = append(errs, err)

	for _, e := range entries {
		if info, ierr := e.Info(); ierr == nil && time.Since(info.ModTime()) > startupMaxAge {
			errs = append(errs, os.Remove(filepath.Join(dir, e.Name())))
		}
	}

	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return errors.Join(append(errs, err)...)
	}

	_, werr := tmp.Write(data)
	if werr = errors.Join(werr, tmp.Close()); werr == nil {
		werr = os.Rename(tmp.Name(), path)
	}

	if werr != nil {
		return errors.Join(append(errs, werr, os.Remove(tmp.Name()))...)
	}

	return errors.Join(errs...)
}

// parseStartup reads the records a startup script printed.
func parseStartup(kind string, data []byte) *Startup {
	s := &Startup{aliases: map[string]string{}, functions: map[string]string{}}
	if string(data) == startupFailed {
		s.err = errors.New("the shell could not print its aliases and functions")

		return s
	}

	recs := strings.Split(string(data), "\x00")

	for i := 0; i < len(recs); i++ {
		switch {
		case recs[i] == "A" && i+1 < len(recs):
			bashAliases(recs[i+1], s.aliases)
			i++
		case recs[i] == "a" && i+2 < len(recs):
			s.aliases[recs[i+1]] = recs[i+2]
			i += 2
		case recs[i] == "f" && i+2 < len(recs):
			s.functions[recs[i+1]] = functionBody(kind, recs[i+2])
			i += 2
		}
	}

	return s
}

// functionBody returns a function's body as a { … } group: zsh gives the
// body, and bash the whole definition, whose first line is the name.
func functionBody(kind, text string) string {
	if kind == "bash" {
		_, body, _ := strings.Cut(text, "\n")

		return body
	}

	return "{\n" + text + "\n}"
}

// bashAliases reads the output of bash's alias -p, one alias name='value'
// command per line.
func bashAliases(text string, out map[string]string) {
	f, err := syntax.NewParser().Parse(strings.NewReader(text), "")
	if err != nil {
		return
	}

	for _, st := range f.Stmts {
		call, ok := st.Cmd.(*syntax.CallExpr)
		if !ok || len(call.Args) < 2 || call.Args[0].Lit() != "alias" {
			continue
		}

		for _, w := range call.Args[1:] {
			s, err := expand.Literal(nil, w)
			if name, value, ok := strings.Cut(s, "="); err == nil && ok {
				out[name] = value
			}
		}
	}
}
