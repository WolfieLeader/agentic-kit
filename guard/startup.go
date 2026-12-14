package guard

import (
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

// Startup holds the aliases the user's shell startup files define. Claude
// Code sources ~/.zshrc or ~/.bashrc and applies the aliases it captures to
// each command (https://code.claude.com/docs/en/tools-reference#bash-tool-behavior),
// so a command may call them by name. Functions those files define are not
// kept: a call to one is judged as written, like a script on disk.
type Startup struct {
	aliases map[string]string
	// kind is zsh or bash: the shell that runs the commands.
	kind string
	// cache is the file the table was saved to, which commands may not
	// change, or "".
	cache string
	// err says why the table is empty or was not saved.
	err error
}

// Err says why the shell's aliases could not be loaded or saved, or
// returns nil. Without them, commands are judged as written.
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

// bash reports whether the commands run in bash rather than zsh.
func (s *Startup) bash() bool {
	return s != nil && s.kind == "bash"
}

// cacheRoot is the directory that holds the guard's cache, two levels above
// the file the table was saved to, or "".
func (s *Startup) cacheRoot() string {
	if s == nil || s.cache == "" {
		return ""
	}

	return filepath.Dir(filepath.Dir(s.cache))
}

// startupTimeout bounds how long the user's shell may take to list its
// aliases.
const startupTimeout = 3 * time.Second

// maxStartup bounds the size of the table the shell writes.
const maxStartup = 8 << 20

// tableEnv names the environment variable that holds the path of the file
// the startup script writes the table to.
const tableEnv = "AGENT_GUARD_STARTUP_TABLE"

// startupScripts write each alias as a NUL-separated record to the file
// tableEnv names: "a" name value for zsh, and one "A" record with the output
// of alias -p for bash. Claude Code turns every line zsh's alias builtin
// prints, global aliases included, into a plain alias, so both the aliases
// and galiases parameters are read (zshmodules(1), zsh/parameter). A login
// bash does not read ~/.bashrc, so it is sourced as Claude Code sources it
// (bash(1), INVOCATION).
var startupScripts = map[string]string{
	"zsh": `for k v in "${(@kv)aliases}" "${(@kv)galiases}"; do printf 'a\0%s\0%s\0' "$k" "$v"; done > "$` + tableEnv + `"`,
	"bash": `[ -f ~/.bashrc ] && . ~/.bashrc
{ printf 'A\0'; alias -p; printf '\0'; } > "$` + tableEnv + `"`,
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

// shellDirs are the standard places Claude Code looks for zsh and bash
// when neither CLAUDE_CODE_SHELL nor $SHELL names one.
var shellDirs = []string{"/bin", "/usr/bin", "/usr/local/bin", "/opt/homebrew/bin"}

// Shell returns the shell Claude Code runs Bash tool commands in:
// CLAUDE_CODE_SHELL when it names a working bash or zsh, else $SHELL when
// it is bash or zsh, else the first zsh, then bash, on the PATH or in a
// standard place, so a $SHELL such as fish falls back to zsh
// (https://code.claude.com/docs/en/env-vars, CLAUDE_CODE_SHELL). It returns
// "" when there is none.
func Shell(getenv func(string) string) string {
	for _, sh := range []string{getenv("CLAUDE_CODE_SHELL"), getenv("SHELL")} {
		if startupKind(sh) != "" && executable(sh) {
			return sh
		}
	}

	for _, name := range []string{"zsh", "bash"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}

		for _, dir := range shellDirs {
			if p := filepath.Join(dir, name); executable(p) {
				return p
			}
		}
	}

	return ""
}

// executable reports whether p is a file the user may run.
func executable(p string) bool {
	info, err := os.Stat(p)

	return err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0
}

// LoadStartup runs shell, from Shell, as a login, interactive shell, as
// Claude Code's shell snapshot does, to read the aliases its startup files
// define. It saves the table in cacheDir under session, a hook payload's
// session_id, so a session runs the shell once; an empty session or
// cacheDir loads it every time. A shell other than zsh or bash, one that
// fails, or one that takes longer than three seconds yields an empty
// table, which is not saved, and Err says why.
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
			s := parseStartup(kind, data)
			s.cache = cache

			return s
		}
	}

	data, err := runStartup(ctx, shell, kind)
	if err != nil {
		return &Startup{aliases: map[string]string{}, kind: kind, err: err}
	}

	s := parseStartup(kind, data)
	if cache != "" {
		s.cache = cache
		s.err = saveStartup(cache, []byte(data))
	}

	return s
}

// runStartup runs the shell's startup script and returns the table it
// wrote. The table goes to a file of its own, since startup files may
// print, and the shell's output is discarded. A background job a startup
// file leaves running holds no pipe, so the shell's exit ends the wait.
func runStartup(ctx context.Context, shell, kind string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, startupTimeout)
	defer cancel()

	out, err := os.CreateTemp("", "agent-guard-startup-*")
	if err != nil {
		return "", err
	}

	name := out.Name()

	defer func() {
		if rerr := os.Remove(name); rerr != nil {
			return
		}
	}()

	if err := out.Close(); err != nil {
		return "", err
	}

	cmd := exec.CommandContext(ctx, shell, "-l", "-i", "-c", startupScripts[kind])
	cmd.Env = append(os.Environ(), tableEnv+"="+name)
	cmd.WaitDelay = 100 * time.Millisecond

	if err := cmd.Run(); err != nil && !errors.Is(err, exec.ErrWaitDelay) {
		return "", err
	}

	data, ok := readRegular(name, maxStartup)
	if !ok {
		return "", errors.New("the shell wrote no table of aliases")
	}

	return data, nil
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

// parseStartup reads the records a startup script wrote.
func parseStartup(kind, data string) *Startup {
	s := &Startup{aliases: map[string]string{}, kind: kind}
	recs := strings.Split(data, "\x00")

	for i := 0; i < len(recs); i++ {
		switch {
		case recs[i] == "A" && i+1 < len(recs):
			bashAliases(recs[i+1], s.aliases)
			i++
		case recs[i] == "a" && i+2 < len(recs):
			s.aliases[recs[i+1]] = recs[i+2]
			i += 2
		}
	}

	return s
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
