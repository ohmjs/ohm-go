# Features

One directory per feature, oldest first. The number gives the order of
the first commits: of the PRD, or of the plan where there is no PRD. A
new feature takes the next number. The rules for each file are in
[AGENTS.md](AGENTS.md).

An `x` marks a file that exists. `prd` names each argument in the
directory.

| feature                                     | prd | plan | arch |
|---------------------------------------------|-----|------|------|
| [001-error-reporting](001-error-reporting/) | prd | x    |      |

## Plans

The tasks of each `plan.md`, open and done. The block below is written
by `repo-tools plan-report`, through `md-tmpl`. The `echo` puts the
table on its own lines, so GitHub renders it. A prek hook rewrites it
when a commit holds a `plan.md`; do not edit it by hand. By hand:

```sh
md-tmpl -w docs/features/README.md
```

A feature with no `plan.md` has no row.

<!--tmpl:echo; repo-tools plan-report -d . -f '^plan.*\.md$' -->
| feature                                              | open | in progress | done | total | % complete |
|------------------------------------------------------|------|-------------|------|-------|------------|
| [001-error-reporting](./001-error-reporting/plan.md) | 0    | 1           | 98   | 99    | 99%        |
<!--/tmpl-->
