# 001 — apply the stagecraftify skill to /home/garym/devel/sheafdb-workspace/ohm-go

- **When:** 2026-11-10 16:38:45 AEDT
- **Branch:** `fixes-from-adl-go`  ·  **HEAD:** `63cc314`
- **Model:** `claude-opus-5`
- **Wall clock:** 14m 48s
- **Tokens:** 52,104 output  ·  ~133,059 peak context
- **Agents:** 0
- **Session:** `c882cd63-9b3c-4de2-b800-0ad608b5533f`

## Phases

| # | Phase | Duration | Assistant steps | Tool calls | Output tokens |
|---|-------|---------:|----------------:|-----------:|--------------:|
| 1 | Researching | 7s | 1 | 1 | 122 |
| 2 | Executing | 59s | 5 | 10 | 3,138 |
| 3 | Tooling | 49s | 1 | 1 | 3,000 |
| 4 | Editing | 10s | 1 | 1 | 1,181 |
| 5 | Researching | 9s | 1 | 2 | 150 |
| 6 | Editing | 8s | 2 | 3 | 1,193 |
| 7 | Researching | 6s | 1 | 1 | 213 |
| 8 | Editing | 14s | 2 | 2 | 1,374 |
| 9 | Executing | 9s | 1 | 2 | 557 |
| 10 | Editing | 6s | 1 | 1 | 393 |
| 11 | Executing | 15s | 2 | 3 | 1,053 |
| 12 | Editing | 8s | 1 | 1 | 470 |
| 13 | Executing | 6s | 1 | 1 | 601 |
| 14 | Researching | 15s | 1 | 1 | 179 |
| 15 | Editing | 24s | 2 | 2 | 2,959 |
| 16 | Researching | 6s | 1 | 1 | 102 |
| 17 | Editing | 40s | 2 | 2 | 3,103 |
| 18 | Executing | 37s | 5 | 6 | 2,275 |
| 19 | Editing | 22s | 1 | 1 | 2,566 |
| 20 | Executing | 35s | 4 | 4 | 720 |
| 21 | Editing | 11s | 1 | 1 | 2,292 |
| 22 | Executing | 10s | 2 | 2 | 541 |
| 23 | Researching | 3s | 1 | 1 | 239 |
| 24 | Editing | 10s | 1 | 1 | 200 |
| 25 | Executing | 1m 14s | 8 | 10 | 4,096 |
| 26 | Editing | 16s | 1 | 1 | 1,319 |
| 27 | Executing | 28s | 2 | 2 | 652 |
| 28 | Editing | 7s | 1 | 1 | 965 |
| 29 | Executing | 1m 50s | 6 | 7 | 3,841 |
| 30 | Researching | 8s | 1 | 1 | 578 |
| 31 | Editing | 6s | 1 | 1 | 560 |
| 32 | Executing | 3m 20s | 9 | 10 | 7,199 |
| 33 | Editing | 18s | 1 | 1 | 2,197 |
| 34 | Thinking | 1s | 1 | 0 | 2,076 |
| | **Total** | **14m 48s** | **72** | **85** | **52,104** |

## Prompt

```
apply the stagecraftify skill to /home/garym/devel/sheafdb-workspace/ohm-go
```

## What was done

**Files written/edited this turn:**

- `.envrc`
- `.gitignore`
- `flake.nix`
- `.claude/settings.json`
- `docs/features/README.md`
- `AGENTS.md`
- `Taskfile.yml`
- `stagecraft.yaml`
- `/home/garym/devel/sheafdb-workspace/.stagecraft.config.yaml`
- `prek.toml`
- `/home/garym/devel/sheafdb-workspace/stagecraft/.prompts/output/20261110-1637__main__stagecraftify-ohm-go.md`

**Commands run:**

- `cd /home/garym/devel/sheafdb-workspace/ohm-go && echo "=== branch ===" && git branch --show-current `
- `cd /home/garym/devel/sheafdb-workspace/ohm-go && echo "=== docs ===" && find docs doc design -maxdep`
- `cd /home/garym/devel/sheafdb-workspace/ohm-go && echo "=== .envrc ===" && cat .envrc && echo "=== .g`
- `cd /home/garym/devel/sheafdb-workspace/ohm-go && echo "=== Taskfile ===" && cat Taskfile.yml && echo`
- `cd /home/garym/devel/sheafdb-workspace/ohm-go && echo "=== AGENTS.md ===" && cat AGENTS.md && echo "`
- `ls -a /home/garym/devel/sheafdb-workspace/stagecraft/.claude/skills/stagecraftify/assets/ && echo "=`
- `cd /home/garym/devel/sheafdb-workspace/stagecraft/.claude/skills/stagecraftify/assets && for f in en`
- `for f in stagecraft.yaml Taskfile.feature.yml flake.nix; do echo "########## $f ##########"; cat "$f`
- `cd /home/garym/devel/sheafdb-workspace/ohm-go && echo "=== adl files ===" && git ls-files '*.adl' | `
- `cd /home/garym/devel/sheafdb-workspace/ohm-go && echo "=== docs/dev.md ===" && cat docs/dev.md && ec`
- `cp /home/garym/devel/sheafdb-workspace/stagecraft/.claude/skills/stagecraftify/assets/gitshared /hom`
- `cp /home/garym/devel/sheafdb-workspace/stagecraft/.claude/skills/stagecraftify/assets/prek.toml /hom`
- `echo "=== .gitignore ===" && cat .gitignore && echo "=== prompts layout ===" && ls -a .prompts .prom`
- `cd /home/garym/devel/sheafdb-workspace/ohm-go && mkdir -p .prompts/output .prompt-history .bugreport`
- `cd /home/garym/devel/sheafdb-workspace/ohm-go && echo "=== ticks ===" && grep -o -E '^\s*-? ?\[[ ~x]`
- `cd /home/garym/devel/sheafdb-workspace/ohm-go && ls docs/kb/ && echo "=== genadl ===" && cat ohm-cli`
- `(command -v stagecraft || ls bin/ 2>/dev/null || echo "no binary") && GOWORK=off go build -o /tmp/st`
- `stagecraft config check --help 2>&1 | head -40; echo "=== init ==="; stagecraft config init --help 2`
- `direnv exec . stagecraft config check --help 2>&1 | head -40`
- `grep -rl 'package main' --include='*.go' . | head && echo "=== taskfile build ===" && grep -n -A5 'b`
- … and 36 more

**Worktree status after turn:**

```
 M .envrc
 M .gitignore
 M AGENTS.md
 M Taskfile.yml
 M docs/features/README.md
 M flake.lock
 M flake.nix
```

**Summary:**

**Blocker: the `ohm-repo` submodule is not checked out, so `task gate` goes red at `submodule` and `task test` panics.** Run `git submodule update --init ohm-repo` in ohm-go. Everything else is built and verified.

I set ohm-go up so StageCraft can drive it. The change is in the working tree; nothing is staged.

## What landed

| step | file                                   | state                                                   |
|------|----------------------------------------|---------------------------------------------------------|
| 1    | `.envrc`                               | reads `.envrc.local`, adds `.gitshared`, `REPO_TOOLS_DEV` |
| 1    | `.gitshared`                           | new; the git aliases                                     |
| 1    | `flake.nix`                            | `repo-tools` input, `md-tmpl`, four packages             |
| 1    | `flake.lock`                           | `repo-tools` added; nixpkgs bumped                       |
| 1    | `.gitignore`                           | `/.envrc.local`, `/.task/`                               |
| 2    | `prek.toml`                            | new; 8 builtin hooks and 3 local ones                    |
| 2    | `.claude/settings.json`                | new; the `Stop` transcript hook                          |
| 3    | `.prompts/output/`, `.prompt-history/`, `.bugreports/` | new, each with a `.keep`                 |
| 3    | `docs/features/README.md`              | the `md-tmpl` plan block, filled                         |
| 4    | `AGENTS.md`                            | the git rule, the feature pages, prompt output, Markdown |
| 5    | `Taskfile.yml`                         | `gate`, `feature:new`, `feature:refresh`, `plan-report`  |
| 6    | `stagecraft.yaml`                      | new; 32 fields set, 48 at their default                  |
| 7    | `../.stagecraft.config.yaml`           | the `ohm-go` row                                         |

**Step 3 is mostly skipped.** ohm-go already had `docs/features/` with `AGENTS.md`, `README.md` and `001-error-reporting`, and `docs/kb/`. All four shapes StageCraft reads already match its defaults: `- [ ]`, `[~]`, `[x]`, `**Status`, `Decisions at a glance` and `**Next**:`. So `stagecraft.yaml` has no `conventions` block.

## What I verified

- The dev shell builds: go 1.27.1, `task`, `prek`, `direnv`, `md-tmpl`, `repo-tools`, `adlc`.
- `task --list-all` names every new task.
- `task gate` runs generate, build and vet green over `ohm`, `ohm-cli` and `examples`, then names `submodule` as the red step.
- `prek run` passes every hook over the new files, and leaves the tree clean.
- `stagecraft config check -d .` refuses no field and warns on none.
- The new files name no closed-source project.

I did not run `task test` to green, `task feature:new`, `direnv allow` or `prek install`.

## Five calls I made

**The nixpkgs bump was forced, and it fixes a stale shell.** ohm-go pinned nixpkgs at 2026-06-01, which gives go 1.26.3, but `go.work` asks for go 1.27.1. So the dev shell could not build the repo before this work. `repo-tools` needs `buildGo127Module`, which that pin also lacks. One bump to 2026-11-06 fixes both.

**The gate gained two steps the template does not have.** `examples/` builds only after its `go:generate` runs, because `my-grammar.wasm` is gitignored; that step also regenerates the tracked `arith_visitor/`, so the gate now catches a visitor that drifted from its grammar. The `submodule` step turns an opaque panic into a named step with the fix.

**The gate's clean-tree step ignores the three StageCraft directories.** An agent writes a reply and a transcript on every turn, and neither is a change to the code.

**`prek.toml` excludes the txtar fixtures from the two whitespace hooks.** A fixture holds the grammar a test parses and the output it expects, so a trailing space is data. `prek run --all-files` stripped them before I added the exclude; I reverted all 28 files it touched.

**`paths.spec` is `ohm-cli`.** It is a one-prefix allow-list for the file reader, and ohm-go's spec files are split: `ohm-cli/ruleast.adl` generates Go, and the `.ohm` files are sample inputs under `examples/`. So the only spec kind is `adl`, at `ohm-cli/*.adl`. Give `ohm` its own kind the day `ohm-cli` holds a grammar of its own.

## Three things to know

**`prek run --all-files` is not clean on ohm-go today.** `md-table-fmt` refuses two files that hold an escaped pipe in a table cell: `docs/kb/ohm-failure-recording.md:48` and `ohm-cli/docs/visitors.md:132`. A commit that touches either is refused until the cell is rewritten. It would also realign about fifteen tracked Markdown files. That is pre-existing debt, so I left it.

**One field is read by no built part:** `commands.fixtures`, which is `task test`. PRD section 19.1, the spec page's fixtures, will read it. No button waits on it.

**The workspace `AGENTS.md` still lists StageCraft as closed-source**, in the grep pattern beside sheafdb. `stagecraft/AGENTS.md` says the directory becomes the public `wxio/stagecraft`, and ohm-go is public, so `stagecraft.yaml` naming it is fine. That word wants dropping from the workspace pattern.

## Your four commands

```sh
cd ../ohm-go
git submodule update --init ohm-repo   # then task gate goes green
direnv allow
prek install
```

20261110 - 16:37 **Next**: run `git submodule update --init ohm-repo` in ohm-go, then `task gate` to see it green; say "commit" when you want the change staged.
