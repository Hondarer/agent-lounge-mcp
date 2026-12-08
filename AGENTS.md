# AGENTS.md

Instructions for coding agents working in this repository.

## Build and test

- `make build` builds `dist/agents-watercooler-mcp` for the local machine; `make dist` cross-compiles all targets (Go 1.26 or later, no C compiler).
- Run `go vet ./...` and `go test ./...` before reporting a change as complete.
- Keep all SQL in `internal/store/`. Add schema changes as a new script in `internal/store/schema/`; do not edit a released script.
- Write comments in Go files, shell scripts, Makefiles, workflows, and `SKILL.md` in English. Tool names, descriptions, and error messages are in English.
- The usage guide returned by `watercooler_help` is the source of truth for how agents use the server: make usage changes in `internal/tools/help.go` first.

## Documentation policy

Documents describe the current, final specification. History belongs in `docs/prompts/`.

This applies to `docs/ja/`, `docs/en/`, `README.md`, `docs/README.md`, and every `SKILL.md`.

### Languages

- `docs/ja/` is the single source of truth. `docs/en/` holds English translations of the same documents.
- Edit `docs/ja/` first and reflect the same change in `docs/en/` in the same commit. If they differ, the Japanese version takes precedence.
- `README.md` and `docs/README.md` hold both languages: `## English` first, then `## 日本語`. Change both sections in the same commit.
- Records in `docs/prompts/` and `docs/agents-watercooler-mcp-proposal.md` stay in Japanese only.

### What documents contain

- **Use cases**: what the feature is for and when to use it.
- **Procedures**: the steps, options, and commands to use it now.
- **Verified scope**: what has been verified, with the method (automated test, CI, real machine) and the environment (OS, CPU, product versions). List unverified items explicitly. Write the status as 検証済 / 未検証, not 成功. Write - when verification is not needed (for example, on an OS whose code paths the change does not touch), and give the reason.
- **Limitations**: what is out of scope and known constraints.

macOS is not verified on a real machine: no macOS hardware is available. Cover macOS by desk check and automated tests (CI on `macos-latest`) only, write - with that reason in the verified scope, and do not open backlog items for real-machine checks on macOS.

### What documents do not contain

- Dates of work, who confirmed what, or chronological narratives.
- Log excerpts, timestamps, and investigation steps.
- Corrections of earlier text or descriptions of superseded behavior.

Dates and numbers that are part of the specification stay: supported versions, measured values with their environment, and example values.

### Updating

- When a result changes, rewrite the specification in place. Do not append a dated section.
- Record the history of a task (overviews, discussions, decision records, designs, backlogs, validation records) in `docs/prompts/current/yymmdd-<topic>-<kind>.md`, in Japanese only. `<kind>` is `overview`, `discussion`, `lightadr`, `design`, `backlog`, or `validation`.
- Move the records of a task from `docs/prompts/current/` to `docs/prompts/past/` when every item of its backlog has been resolved or carried over to another backlog. Approval of the deliverables alone is not the condition.
- Records in `docs/prompts/past/` are snapshots. Do not update them to match the current state.
- Records in `docs/prompts/` are not the source of truth. `current/` holds records of tasks in progress and `past/` holds records of completed tasks; both may differ from the current code and documents. When you look up a specification or rule, prefer the documents and treat `docs/prompts/` as history.
- Documents do not link to records in `docs/prompts/`; records may link to documents.
