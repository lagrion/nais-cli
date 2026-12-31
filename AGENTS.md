# Using nais from an AI agent

`nais` is a demo. Commands are parsed and checked, but nothing is executed: no network, no login, no changes. The one exception is `auth login` in a terminal: it asks how to log in, copies a sample code to the clipboard and opens the public login page. With `--json` or without a terminal it does none of that. Every successful command says `"executed": false`; help, `tree`, `--version` and errors do not carry that field. Never report a demo result as real work.

## Rules

- Add `--json` to every command. Results go to stdout, errors to stderr, both as one JSON object.
- Discover commands with `nais tree --json`, or `nais <command> --help --json` for one command. Do not guess names or flags.
- Never run bare `nais` to do work. It opens a full-screen UI for people. Without a terminal it prints help instead.
- `delete` needs `--yes` when there is no terminal or with `--json`. Ask the user before you add it. In a terminal without `--json`, the demo does not ask.
- `auth login --web` needs a person at a browser. Leave logging in to the user. The demo never reads a token, so do not send it a real one, and never put a token in an argument.
- With `--json` or without a terminal, nothing prompts for input. A missing argument is an error, not a question.
- Put `--` before arguments that start with `-`: `nais dataset upload --json -- -data.csv`.

## Shape

    nais <command> <subcommand> [arguments] [flags]

    nais skill list --scope mine --json
    nais skill publish ./my-skill --dry-run --json
    nais agent view 7 --log --json

By design, `list` finds an ID, `view <id>` shows details and `watch <id>` waits for a run. The demo returns no data and `watch` ends at once.

## Output

    {"ok":true,"demo":true,"executed":false,"command":"skill list","args":[],"flags":{"scope":"mine"}}

    {"ok":false,"error":{"code":"unknown_command","message":"...","suggestions":["list"],"help":"nais skill --help"}}

`suggestions` is left out when there is nothing similar.

| Exit code | Meaning |
|---|---|
| 0 | The command was accepted |
| 1 | Error; read `error.code` |

Error codes: `unknown_command`, `unknown_flag`, `invalid_value`, `missing_argument`, `too_many_arguments`, `confirmation_required`. `cancelled` appears only when a person cancels `auth login` in a terminal, and `internal` when something unexpected fails, such as writing the output.

## Changing this repository

- Commands live in `commands.txt`; the format is described at the top of the file.
- When commands change, update `skills/nais-cli/` too. A test runs every command shown there.
- User-facing text needs both languages: `tr("한국어", "English")`, or `한국어 / English` in labels.
- Run `go vet ./... && go test ./...` before you finish.
- Keep it a demo. Do not add network calls, credentials, or internal names and addresses. The public login page in `browser.go` is the only address allowed.
