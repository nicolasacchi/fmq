# fmq

Query markdown files by their YAML frontmatter: filter, sort and count by field value. No database and no index, fmq reads the files at every run.

## Install

```bash
go install github.com/nicolasacchi/fmq/cmd/fmq@latest
```

## Use

Given `notes/cache.md`:

```markdown
---
type: fix
status: open
date: 2026-03-01
priority: 10
tags: [rails, caching]
---

# Cache fix
```

```bash
fmq query notes --where 'type=fix AND status=open'
fmq query notes --where 'tags contains caching' --sort date:desc
fmq query notes --where 'date >= 2026-03-01 AND priority > 9' --limit 10
fmq query notes --where '(status=open OR status=blocked) AND type!=guide' --format paths
fmq query . --jq '#.path'              # the current directory, gjson filter

fmq show notes/cache.md                # frontmatter of one file
fmq values notes --field status        # values of a field, with counts
fmq tags notes
fmq types notes
fmq stats notes
```

On a terminal the output is a table, in a pipe it is JSON. `--json` forces JSON, `--jq` applies a [gjson](https://github.com/tidwall/gjson) path (not jq syntax), and `query --format table` or `--format paths` choose the other forms. In the JSON of `query` and `show` a date is a timestamp (`2026-03-01T00:00:00Z`).

### Where clauses

| Operator | Matches |
|----------|---------|
| `=` `!=` | equal, without regard to case |
| `>` `>=` `<` `<=` | order |
| `contains` | an element of a list, or a part of a text |
| `exists` `missing` | the field has, or has not, a value |

Join them with `AND`, `OR` and parentheses. Put values with spaces in quotes: `title = "Cache fix"`.

- **Dates** are compared as dates, quoted in the frontmatter or not. A date without a time stands for the whole day: `at = 2026-03-01` matches `2026-03-01T10:30:00Z`.
- **Numbers** are compared as numbers: `10 > 9`. A number in quotes in the frontmatter is text.
- A document without the field matches only `missing`.

`--sort field` or `--sort field:desc` follows the same rules. Documents without the field come last in both directions.

### What is read

Every `.md` file below the path that starts with a `---` block. Hidden directories and `node_modules` are left out, but the path itself can be a hidden directory or a symbolic link. A path that does not exist is an error. A file that cannot be read, or has broken YAML, is named on stderr (`skipped ...`) and the others are still listed.

## Default vault

Without a path, fmq reads the default vault, or the current directory when there is none.

```bash
fmq config add work ~/notes     # the first one becomes the default
fmq config add home ~/home-notes
fmq config default home
fmq config list
fmq query --where 'status=open'
```

The configuration is in `~/.config/fmq/config.toml`.

## License

MIT
