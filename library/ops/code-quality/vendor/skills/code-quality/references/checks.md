# Every check

Every check looks at the change only: functions whose lines were touched, and added lines.
Old debt is not a finding, it lives in the baseline and in `check --all`.

| rule | what it catches | how |
|---|---|---|
| `crap` | cc > 10, CRAP > 30 in a changed function; the diagnostic mean; red tests in the full gate | ESLint AST for TS/JS, Radon 6.0.1 for Python, Lizard 1.24.0 for the other languages and as a fallback; LCOV |
| `deps/cycle` | a new import cycle | the adapter's `cycles` command and the shared ratchet; TS keeps `dependency-cruiser@18.3.1` and the layer rules |
| `dead/*` / `knip/unused` | a new unused file, export or dependency | the adapter's `dead` command and the shared ratchet; TS keeps `knip@6.36.0` |
| `form/*` | a new form, complexity or size problem | the adapter's `form` command and the shared ratchet; TS keeps ESLint/SonarJS with an in-memory config |
| `dup/jscpd` | a clone with one side on changed lines | `jscpd@5.2.1 --absolute` on changed sources only |
| `ast/empty-catch` | `catch {}`, a catch with a comment only, Python `except: pass` / `...` | inline rules per language and `rules/sg/*.yml`, ast-grep 0.45.3 |
| `ast/catch-only-logs` | a catch with `console.*`/`logger.*`/`log.*` only | same |
| `ast/textual-test` | in a test, `assert.match`/`.includes`/`toContain`/`toMatch` on a variable holding source text read with `readFileSync(... .ts)` | same |
| `doc/path`, `doc/line` | a repo path in backticks (`agent/x.ts`, `x.ts:12-20`) that does not exist, or a line past the end of the file | the path must resolve from an existing repo folder; bare names (`mcp.json`) and runtime paths are not checked; git-ignored files are skipped |
| `doc/symbol` | a code symbol in backticks (`fooBar`, `name()`) that is absent from the code | `git grep -w` without `*.md` |
| `doc/deleted` | docs referring to a file the change deletes or renames | `git grep` over `[docs] globs` |
| `glossary` | a word from an `_Avoid_:` line in added prose lines (`[glossary] globs`) and in the commit message | an Avoid line with a qualifier ("(this ...)", "for ...", "as ...", "...") is skipped whole: it names a sense, not a word, and the reviewer judges it; `allow` covers project homonyms |

## Thresholds and why

- cc 10 and CRAP 30 are the classic crap4j borders: at 100% coverage CRAP = cc, so a function with
  cc ≤ 10 and tests always passes, while an uncovered function of cc 5 already hits 30. The earlier
  `--max-cc 3 --max-crap 4` failed normal functions and disagreed with the global bar.
- The mean is not a finding: on a real repo flaky tests move the coverage of single functions
  (measured 18.09: `attemptLock` 19 -> 46 with no code change), and one new good function with CRAP 6
  raises the mean. The state "above 5 and rising" is printed in Summary/Drift as `note: crap/mean`;
  the findings are changed functions and ratchet findings.

## How CRAP is computed (method A-exact-2)

`CRAP = cc² × (1 − cov)³ + cc`. `cc` and function ranges come from one analyzer per language: ESLint
AST for TS/JS, Radon 6.0.1 for Python, Lizard 1.24.0 for the other supported languages. Lizard
replaces the native analyzer only for a file that analyzer failed to parse. `cov` = the share of lcov
`DA` lines that fall inside the function's own range; `FN`/`FNDA` are not needed, the signature line
and the bodies of nested functions do not count, duplicate `SF` blocks are summed. No coverage data
means 0%.
