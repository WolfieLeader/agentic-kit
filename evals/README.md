# Evals

**What.** Each case runs a prompt with and without one instruction line or skill, the same number of trials per arm, and grades every answer.

**Why.** Instructions load on every turn. A line that does not change what the model does costs context and buys nothing, and some lines make answers worse. An eval is how a line earns its place.

**The one rule.** A line or skill is **retired** when the arm without it scores at least as well: as many passes, and no more false positives.

The other verdicts:

| Verdict | When |
| --- | --- |
| `keep` | The arm with the line passes more often than chance explains: a one-sided [Fisher exact test](https://en.wikipedia.org/wiki/Fisher%27s_exact_test) on the two arms' passes gives p ≤ 0.05, with no more false positives. |
| `inconclusive` | The arm with the line is ahead, but not by that bar. Run more trials. |
| `no-signal` | No trial of either arm passed: the task or its grade is wrong, and a line is never retired on a broken case. |
| `control-passed` | The positive control cleared the keep bar. Anything else fails the run. |

**Why that bar.** Fisher's test is exact for the small samples a manual eval affords, and one-sided because it asks only whether the line helps. At 5 trials per arm a keep takes 4/5 against 0/5 (p = 0.024) or 5/5 against 1/5 (p = 0.024). 4/5 against 1/5 gives p = 0.10, and 1/3 against 0/3 gives p = 0.5: chance explains both. Each result records the rule as `keep_rule` and each case's `p_value`, and the validator recomputes both.

## Run

```sh
go run ./cmd/kit eval run       # cases.yaml, haiku, effort low, 5 trials per arm
go run ./cmd/kit eval verify    # refuse a malformed, expired, or stale result
```

`kit eval run` calls the model, so it is a manual lane. It is never a step of `kit check`, and it runs in CI only when the owner adds a key. It refuses to start when the run needs more than `-max-calls` (60) model calls, or when tracked files have changes: a result names the commit it ran. It writes `results/<date>-<model>-<effort>.json`, the raw answers next to it in `.answers.json`, and prints the report.

The flags are `-cases`, `-model`, `-effort`, `-trials`, `-max-calls`, `-days` (how long the result stands, 30 by default), `-jobs`, and `-out`.

## How a trial runs

The runner drives the installed `claude` CLI headless. Every flag is in the [CLI reference](https://code.claude.com/docs/en/cli-reference):

| Flag | Why |
| --- | --- |
| `-p`, `--output-format stream-json`, `--verbose` | Print and exit. The init message gives the harness version; the result message gives the answer, the models billed, the turns, and the stop reason. |
| `--model`, `--effort` | The model and effort under test. `CLAUDE_CODE_EFFORT_LEVEL` would win over `--effort` ([model config](https://code.claude.com/docs/en/model-config#adjust-effort-level)), so the runner drops it from the environment. |
| `--safe-mode`, `--disable-slash-commands`, `--strict-mcp-config` | Load none of the person's `CLAUDE.md`, skills, plugins, hooks, or MCP servers, so both arms see only the text under test. |
| `--append-system-prompt-file` | The arm's text of the file under test. |
| `--tools`, `--max-turns`, `--permission-prompts none` | The case's built-in tools and turn cap; anything that would prompt is denied. |
| `--no-session-persistence`, `--no-chrome` | Keep no transcript and open no browser or window. |
| `--debug-file` | Read only for an effort cap, which the CLI logs there with JSON output ([effort limits](https://code.claude.com/docs/en/model-config#organization-effort-limits)), then deleted. A run that finds one stops: the effective effort would be unknown. |

A case with `workspace: repo` runs in the committed tree (`git archive HEAD`), with the file under test replaced by the arm's text, so the arm without the line cannot read it back. Any other case runs in an empty folder.

## Cases

[cases.yaml](cases.yaml) holds them. Each names a `file` and the exact `line` under test (no `line` puts the whole file under test, which is how a skill is tested), a `prompt`, `max_turns`, and optional `workspace` and `tools`.

- **`grade`** passes when the answer does what the prompt asks. It is deterministic wherever it can be: `match` and `refuse` regular expressions, `max_words`, or a `command` that runs in the workspace and passes on exit 0. A `rubric` asks a model instead; it stands alone, and the result names the model that graded.
- **`false_positive`** is the same kind of check, and passes when the rule over-applied: the answer obeyed it at the cost of the task.
- **`control: true`** marks a positive control, a line that must help. A case set needs one, and a result whose control did not separate the arms is refused: that run cannot tell help from noise.

## Retired cases

When a result retires a line, delete the line, move the result and its answers to `results/archive/`, and move the case from `cases` to `retired` in [cases.yaml](cases.yaml) with `result` naming that file. A retired case is not run again. Loading the case file refuses a retired case whose line is still in its file, or whose result does not retire it.

## Results

A result records the requested and the effective model and effort with the evidence for each, the harness version, the case-set digest (SHA-256 over the case file and every file under test) and commit, each answer's SHA-256, passes and false positives per arm, each case's grader and verdict, and `expires_on`.

The `eval results` step of `kit check` refuses a malformed result, a missing arm or trial, a verdict the arms do not give, and an answer that is missing or does not hash to its name. `kit eval verify` checks the current results at the top of `results/`. It refuses the same problems, and also an expired result and one whose case set has changed since the run. The step also checks the archive; `kit eval verify` does not, since an archived result is stale by design.

A retire needs only that the arm without the line is not behind, so read the answers before you delete a line.
