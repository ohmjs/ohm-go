# Agent instructions

## Name no external project

This repository is public. Do not name another project in a code
comment, a doc, a test, a commit message or code. A private project
that uses this repository is the main case: do not name it, its paths,
its files, its commits, its benchmarks or its numbers.

- Say the use case in general terms, as "a host that parses many short
  texts", not as the project that does it.
- Measure on inputs in this repository. Do not copy in a result that
  came from another project.
- A dependency of this repository, or the upstream project it ports,
  can be named where the code depends on it.

Check before a commit. Add the names of the private projects you know
to the pattern:

```sh
git grep -n -i -E '<private-project-names>'   # expect nothing
```

## The git rule

**Do not run `git add` or `git commit` until I say "commit".** Edit,
test and report. When I say "commit", stage only the files you changed
for the task, then commit. One request is one commit; the next commit
needs the next request.

StageCraft follows the same rule: it runs no `git add`, `git commit`,
`git push`, `git tag`, `git worktree remove` or `git branch -d`. It
shows the command with a copy button.

The git hooks are in `prek.toml`, and the dev shell holds the commands
they call. Install them once per clone and per worktree:

```sh
prek install           # writes .git/hooks/pre-commit
prek run               # over what is staged
prek run --all-files
```

## The feature pages

One directory per feature, under `docs/features/`.
[docs/features/AGENTS.md](docs/features/AGENTS.md) holds the rules:
`NNN-<name>`, the pages in it, the status paragraph of `prd.md`, and
the three ticks of `plan.md`.

A bullet is ticked, and the PRD's status paragraph moves, in the
commit that lands the code.

Research into an external source goes to `docs/kb/`. `docs/dev.md`
covers the workspace, the dev shell, the tasks and a release.

## Prompt output

At the end of each prompt, write a copy of your final reply to
`.prompts/output/YYYYMMDD-HHMM__<branch>__<prompt-descr>.md`, relative
to the root of this repository.

Do not write the file when the prompt is a commit and no other work is
done. If the prompt asks for a commit and other work, write the file
as usual.

- `YYYYMMDD-HHMM` is the local time at the end of the prompt. Get it
  with `date +%Y%m%d-%H%M`.
- `<branch>` is the current branch. Get it with
  `git branch --show-current`. Replace each `/` with `-`, so the name
  makes no subdirectory.
- `<prompt-descr>` is the request in 2 to 5 words, in kebab-case. An
  example is `rightmost-failure-column`.
- Copy the reply as it is. Do not summarise it.
- The file is an edit like any other. Do not stage or commit it until
  told "commit".

**End every turn with one line that starts
`YYYYMMDD - HH:MM **Next**:`.** StageCraft puts that line on the
board's row for the branch, so the board says what comes next without
anyone opening the file.

## Markdown style

A page is read in the raw file as often as in a viewer. `gofmt` decides
Go, and nothing decides Markdown, so these rules are written down.

**Align every table.** Pad each cell with spaces to the width of the
widest cell in its column. Fill the separator row with dashes to the
same width. Every row of one table is then the same length.

Three rules follow from it:

- **Keep a cell short.** A cell cannot wrap, so one long cell makes
  every row long. Cut a cell that runs past about 70 characters, or
  split the row.
- **Do not put a pipe in a cell, even as `\|`.** It is two characters
  in the file and one on screen, so no padding lines up in both.
- **Re-align after an edit.** A new row that is wider re-pads the
  whole table.

Do not do this by hand. `repo-tools md-table-fmt` does it, and a prek
hook runs it over the Markdown files a commit stages:

```sh
repo-tools md-table-fmt docs/features/README.md
repo-tools md-table-fmt -n $(git ls-files '*.md')   # report only
```
