# Workflows

IDs such as `12` and `31` are examples. Take real ones from earlier output or from the
user. In the demo no IDs come back, so stop there and say so.

## From a dataset to a paper draft

Confirm the files with the user before uploading.

```sh
nais dataset upload ./result.csv --json
nais experiment run ./experiment.yaml --research 12 --json
nais experiment watch 31 --json
nais experiment view 31 --log --json
nais paper create --research 12 --json
nais paper export 5 --format docx --json
```

- Go on only if the step before succeeded.
- After `watch`, read the log before you call the run a success. A run that ended may
  still have failed.
- If a run failed, report the cause from the log. Do not start it again unasked: runs
  can cost money.

## Continue earlier research

```sh
nais research list --limit 10 --json
nais research view 12 --json
nais research resume 12 --json
```

If several projects match, ask which one.

## Hand work to a platform agent

```sh
nais agent create "Summarize the results of experiment 31" --type auto --research 12 --json
nais agent watch 7 --json
nais agent view 7 --log --json
```

Use `--type code` for programming tasks. Put everything the task needs in the prompt:
the platform agent cannot see this conversation.

## Run many experiments

Show the user the list of files and the number of runs first.

```sh
for f in experiments/*.yaml; do
  [ -f "$f" ] || continue
  nais experiment run "$f" --json || { echo "failed: $f" >&2; break; }
done
```

Stop at the first error, so that one mistake is not repeated for every file.

## Publish a skill

```sh
nais skill publish ./my-skill --dry-run --json
nais skill publish ./my-skill --scope mine --json
nais skill publish ./my-skill --scope org --json
```

1. Check the folder for secrets, personal data and internal addresses.
2. Run the dry run and fix what it reports.
3. Publish with `--scope mine`. Use `--scope org` only if the user wants to share it.

## Use someone else's skill

```sh
nais skill search "report" --scope all --json
nais skill preview nais/report-writer --json
nais skill install nais/report-writer --json
```

Between preview and install, tell the user what the skill does, which commands it runs
and who wrote it, then wait for a yes.

## Check usage before large jobs

```sh
nais usage view --json
nais model list --json
```
