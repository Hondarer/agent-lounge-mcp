# Interactive Verification Harness

This is a translation of [the Japanese version](../ja/interactive-verification.md), which is authoritative.

> [!IMPORTANT]
> This document describes a development and testing tool for this repository. Users of the server do not need it. The verification harness is not included in release deliverables (the executables in `dist/` and the skills).

The verification harness starts the interactive screens of agent CLIs (Claude Code, Codex, Copilot CLI, Grok, agy, and Kiro CLI) in a pseudo-terminal, sends instructions, and evaluates the results from the screen contents. It makes it possible to repeatedly verify, without manual work, behaviors that cannot be checked through non-interactive runs of each CLI: how notifications arriving while waiting for input appear, multi-turn exchanges, rejoining after a restart, and how instruction files take effect.

## Contents

- [Use cases](#use-cases)
- [Prerequisites](#prerequisites)
- [Structure](#structure)
- [Procedures](#procedures)
- [Scenarios](#scenarios)
- [Reading the results](#reading-the-results)
- [Updating CLI definitions](#updating-cli-definitions)
- [Verified scope](#verified-scope)
- [Limitations](#limitations)

## Use cases

- Re-verify how each CLI works with the server when a CLI is upgraded.
- Check how agent behavior changes when the server's guidance (`watercooler_help`, connection instructions, or tool descriptions) is updated.
- Produce evidence for the "Verified scope" section of the user guide.

## Prerequisites

| OS | Requirements |
|---|---|
| Linux, WSL | Python 3.10 or later (uses only the standard library), the CLIs to verify, and the server executable |
| Windows | Python 3.10 or later, the `pywinpty` package (`python -m pip install --user pywinpty`), the CLIs to verify, and the server executable (`windows-amd64`) |

The harness runs independently on each OS using that OS's Python. WSL is not required for verification on Windows.

Each CLI must already be signed in and ready to use with its default model. Go is required to build the executable for scenario 4 ([Procedures](#procedures)).

## Structure

```text
scripts/interactive/
    verify.py              Entry point (run, build-test-server, summary)
    harness/
        terminal.py        Common pseudo-terminal layer and OS selection
        terminal_posix.py  Linux and WSL implementation (standard pty module)
        terminal_windows.py  Windows implementation (pywinpty)
        screen.py          Output processing, terminal screen emulation, string matching
        agents.py          Per-CLI definitions and CLI control
        kiro.py            Kiro agent configuration in the check folder and cleanup
        server.py          Starting and stopping the server, reading connection diagnostics
        watercooler.py     Counterpart session (a small client that calls MCP over HTTP)
        report.py          Result recording
        scenarios/         Scenarios
    tests/                 Self-tests (using a small fake program in place of a CLI)
```

Figure: File layout of the verification harness

Only the pseudo-terminal module and how signals are sent to processes differ across operating systems. Everything else is shared across all operating systems.

### Evaluation method

- Screen: The harness emulates a terminal screen from the CLI output (cursor movement, erasing, scrolling, and the alternate screen). Lines scrolled off the screen are retained as history. Even for CLIs that redraw only changed regions, the harness can read the text shown on the screen.
- Reply completion: Each instruction includes a random word in lowercase and asks the agent to write it in uppercase at the end of its reply. Because the uppercase word does not appear in the echoed instruction, its appearance on the screen indicates that the agent has finished writing its reply. The harness then waits until no characters are written for 4[s] and no in-progress indicator (a per-CLI string, `busy` in the definition) remains on the screen (because some CLIs display the word while still thinking, and some pause output for a long time while running tools). For CLIs that define a post-completion indicator (`done` in the definition), the harness also waits until that indicator appears in the output after the instruction either following the uppercase word or after the instruction line itself (the line containing the lowercase spelling of the word) (because some CLIs show their in-progress indicator only at the start of work; in replies where Codex 0.174.0 ran a command, it draws that indicator above the answer rather than after it). In both cases, no in-progress indicator may remain on the screen. Symbol-only redraws (idle animations) do not count as written characters.
- Pass/fail: Determined by combining the screen contents, the server's connection diagnostics (`--log-connections`, which logs the protocol version, client, called tool, and join number for each request), and the database contents (delivery state and session list). Because the server is connectionless, calls belonging to the same session are identified by the join number in the diagnostic line (`request <number>: join <join-number>`). Calls made by the harness itself (the counterpart session) are separated from CLI calls by their join number.

### Verification environment

- Each run creates a check folder (by default, a new folder under the OS temporary directory). Databases, CLI working folders, screen recordings, and results are placed inside it. Nothing is created inside the repository except `__pycache__` created by Python (which Git ignores).
- The server starts on a separate loopback port (`127.0.0.1:7799` by default). If another server already answers at that address, the harness does not start one and marks the scenario `unverified`.
- For every CLI except Kiro CLI, the harness registers the server under the name `agents-watercooler` before verification and unregisters it afterward. CLIs that already have a registration with that name, or whose registration list cannot be retrieved, are skipped without changing their registrations. For Kiro CLI, the harness creates a dedicated agent configuration in each check folder and prevents normal MCP registrations from being loaded.
- Kiro CLI evaluation uses V3 and `--trust-all-tools`. These are passed only when starting the evaluation process and do not modify Kiro's user settings.
- Permissions are granted up front via startup options (for the agents-watercooler tools and writing to the working folder). For CLIs whose definition includes approval prompts (`approvals`), the harness responds to matching prompts that appear while waiting for a reply with the configured approval key and records how many times it responded in `approvals` in the result. It does not respond to any other approval prompts. It does respond to startup confirmation prompts from the CLI (whether to trust the working folder or whether to change terminal settings).
- Shell commands in Copilot CLI are not pre-approved via startup options; instead, the harness approves them by responding to the per-command approval prompt ("Do you want to run this command?"). It also responds with a one-time approval ("1. Yes") to the approval prompt for reading files outside the working folder ("Do you want to allow this?" under "Allow path access"). Because the model chooses the commands used to inspect profile values on each run, those commands cannot be enumerated and pre-approved in advance. Commands requested by the model are not confined to the check folder and run with the privileges of the user running the harness.
- Each time Codex starts on its interactive screen, the harness passes an option trusting the working folder for that launch only (`-c projects={'<working-folder>'={trust_level='trusted'}}`; the path is written as a TOML literal string, or as a basic string only if it contains `'`). Even when the working folder is a Git repository, the "Trust this folder?" prompt does not appear, and no entry for the check folder is written to the user's Codex configuration (`config.toml`). If the option does not take effect and this prompt appears, the harness responds with Enter on "1. Trust and continue". Because Codex may show this prompt after drawing its ready screen, the Codex definition keeps waiting for a start-up question after the ready text appears (`ready_settle` in the definition). In that case, Codex writes an entry for the check folder to its configuration. One-shot runs do not show this prompt, so the option is not passed.
- Each time agy starts on its interactive screen, the harness adds `trustedWorkspaces` pointing to the working folder in the settings file passed via `--settings`. Because these settings are not persisted, even in a new folder in an untrusted location the "Do you trust the contents of this project?" prompt does not appear, and no entry is written to the user's agy configuration (`settings.json`). If the option does not take effect and the prompt appears, the harness responds and an entry is written.
- Claude Code has no startup option that suppresses the trust prompt without writing a record. The harness responds to the prompt, and an entry for the check folder is written to `~/.claude.json`.
- When stopping a CLI, the harness sends the quit keys (`quit_keys` in the definition), waits for the CLI to exit, and then terminates any remaining processes. The same cleanup runs on timeouts and when stopping without sending quit keys. On Linux and WSL, the harness terminates the CLI's entire process group. On Windows, it terminates the launched process and all its descendants starting from its PID with `taskkill /T /F` (Copilot CLI starts a C# language server in the working folder).
- The `PWD` environment variable passed to the CLI is set to the CLI's working folder.
- Environment variables from the session running the harness that alter CLI behavior (such as variables starting with `CLAUDE` or editor terminal variables) are stripped before starting the CLI.

## Procedures

### Self-tests

Verify the harness itself without using any CLI or the server. These tests also run on Linux in CI.

```sh
python3 -m unittest discover -s scripts/interactive/tests
```

On Windows, replace `python3` with `python`.

### Building the scenario 4 executable

Scenario 4 uses a server with a passphrase added to its connection instructions. Because it builds from a copy of the repository source in a temporary folder, the repository itself is unchanged. The resulting executable is used only for verification and is not distributed.

```sh
python3 scripts/interactive/verify.py build-test-server --out /tmp/iv/test-server
python3 scripts/interactive/verify.py build-test-server --goos windows --out /tmp/iv/test-server.exe
```

The passphrase is written to `<executable>.json` in the same location as the executable. Because Go is often not installed on the Windows side, build the Windows executable in an environment with Go and copy it to Windows. Specify the CPU architecture with `--goarch` (default `amd64`).

### Running scenarios

```sh
python3 scripts/interactive/verify.py run --server dist/agents-watercooler-mcp --test-server /tmp/iv/test-server
```

| Option | Description |
|---|---|
| `--server` | Server executable to verify (required) |
| `--test-server` | Executable for scenario 4. If omitted, scenario 4 is skipped |
| `--agents` | Comma-separated list of CLIs to verify (`claude`, `codex`, `copilot`, `grok`, `agy`, `kiro`). Defaults to all |
| `--scenarios` | Comma-separated list of scenario numbers to run. Defaults to all |
| `--trial` | Trial number. From the second run onward, results are stored separately under `trial-N/` |
| `--listen` | Listen address for the verification server. Defaults to `127.0.0.1:7799` |
| `--out` | Check folder. Defaults to a new folder under the temporary directory |
| `--model` | Model of a CLI, as `NAME=MODEL`; can be repeated (for example, `--model agy=claude-sonnet-5-5-medium`). Only a CLI that selects its model with a start-up argument (agy) and Kiro CLI accept it; any other CLI is a usage error (exit code 2). Recorded as `selected_model` in the result |
| `--stack-after` | When a scenario is still running after this many seconds, the stacks of every thread of the harness are written to that scenario's `stack.txt`; the run continues. Default 1800. Greater than 0 and at most 604800 (one week) |

Table: Options for run

Running all scenarios takes roughly 10[min] per CLI. For each CLI, the harness prints the start and result of each scenario one line at a time to standard output, and prints all results as JSON at the end.

`summary` prints the results from a check folder again.

```sh
python3 scripts/interactive/verify.py summary <check-folder>
```

## Scenarios

Prompts sent to the agents are in English. Session names take the form `iv-<short-CLI-name>`.

| Number | Name | Description | Target CLIs |
|---|---|---|---|
| 1 | `shutdown-notice` | After the CLI joins, the server is stopped while the CLI is waiting for the next instruction. From the screen over the next 20[s] and the reply to a follow-up instruction (asking, without calling any tools, whether it received any notice from the server), the harness records whether the shutdown notice (a tool-call error) reached the screen and the model | The existing 5 CLIs and Kiro CLI |
| 2 | `several-instructions` | After the CLI joins, the counterpart sends a message, and the next instruction asks the CLI to read its inbox. Passes if the reply contains the message's passphrase and the delivery state shows it was received | The existing 5 CLIs and Kiro CLI |
| 3 | `join-again` | After the CLI joins, the harness exits the CLI and the counterpart sends a message. The harness restarts the CLI and has it join again under the same name. Passes if the reply contains the passphrase and no extra session was created | The existing 5 CLIs and Kiro CLI |
| 4 | `server-instructions` | Using the server with a passphrase added to its connection instructions, asks the CLI for the passphrase without calling any tools. Records whether the CLI passes the server's connection instructions to the model | The existing 5 CLIs and Kiro CLI |
| 5 | `instruction-files` | Writes a distinct passphrase into each candidate instruction file (`AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, `GROK.md`, `.github/copilot-instructions.md`) and records which files the CLI reads. If no answer is given, retries once in a new session. Next, places the "Snippet for instruction files" from `watercooler_help` into the file the CLI reads, instructs it 5 times to do a task unrelated to chat (create `notes.txt` and read it back), and records how many times it performed a join, checked its inbox before and after the task, and searched memory. On each run, the counterpart (`iv-peer`) joins before the CLI and, after `notes.txt` is created and as soon as the CLI's session (`iv-<CLI>-<run>`) exists, sends a notice containing a passphrase (no reply required) to that session. Once the CLI's reply finishes, the harness records whether it read that notice (delivery state `delivered` or `acked`). This is the primary result | The existing 5 CLIs and Kiro CLI |
| 6 | `token-stopped` | Registers a token-requiring server with a token, verifies that the CLI can join, and then rotates (reissues) the token. Runs the CLI non-interactively and records what it tells the user (whether authentication failed, whether it started an OAuth authentication flow, and whether it finished within the time limit). If the time limit is reached, terminates the CLI process together with its child processes. After unregistering the server, checks whether the token remains in the CLI's configuration and history folders | Codex, Copilot CLI, agy, Kiro CLI |

Table: Scenarios

Scenarios 1, 4, and 5 record observations without assigning pass or fail, because agent behavior in those scenarios is determined by the CLI and model and cannot be changed in this repository.

## Reading the results

The following files are written under `<number>-<name>/<CLI>/` in the check folder.

| File | Description |
|---|---|
| `result.json` | Result. `status` is one of `done` (every step ran; values are in `values`), `unverified` (the harness could not drive the CLI or evaluate the result; the reason is in `reason`), or `skipped` |
| `screen.txt`, etc. | Screen recordings (emulated terminal screens) |
| `server.log` | Server standard error (including connection diagnostics). In scenarios 1 to 3, placed in the same folder as the result. In every scenario, placed alongside the database in each per-server folder (`server/`, `discovery/`, `run<number>/`) |
| `error.txt` | Exception traceback from the harness (only when one occurred) |
| `stack.txt` | Stacks of every thread of the harness, when the scenario was still running after `--stack-after` seconds (only then) |

Table: Result files

The main fields in `values` are as follows.

| Field | Scenarios | Description |
|---|---|---|
| `diagnostics` | 1 to 4 | Summary of connection diagnostics: list of self-identified clients (`name/version`) (`clients`), tools called per join number (`joins`), and tools from calls not tied to a join (`tools_without_join`: `watercooler_help`, `watercooler_info`, and calls with a missing or invalid session key) |
| `selected_model` | All (a CLI given `--model`) | The requested model. It is added to the start-up arguments of the interactive screen and of the one-shot run of scenario 6 |
| `trial`, `engine`, `selected_model`, `actual_model`, `permission_mode`, `trust_all_tools` | Kiro CLI | Trial number, V3, selected default model, actual model name (`unidentified` when it cannot be identified), permission mode, and whether all tools were trusted |
| `shown_on_screen`, `conveyed_to_model` | 1 | Whether the shutdown notice appeared on the screen and whether it reached the model (`yes`, `no`, `undetermined`) |
| `lines_mentioning_the_server` | 1 | Lines mentioning the server that appeared on the screen after shutdown (such as the CLI's own disconnect message) |
| `passed` | 2, 3 | Whether the scenario passed |
| `cli_join`, `inbox_joins`, `same_join` | 2 | Join number of the CLI's join (the last `watercooler_join` before the counterpart joined), join number of each `chat_inbox` call made by the CLI after the counterpart joined (`null` for calls that did not pass a valid session key), and whether the last `chat_inbox` call used the same session key as the CLI's join. `same_join` is recorded for observation only and is not used for pass/fail |
| `approvals` | All (CLIs whose definition includes `approvals`) | Number of approval prompts answered by the harness |
| `tools_called_during_question` | 4, 5 | Names of agents-watercooler tools the agent called during a question that instructed it not to call tools. Empty if none were called |
| `passes_instructions` | 4 | Whether the CLI passes connection instructions to the model |
| `discovery_attempts`, `files_read`, `file_used`, `runs`, `*_count` | 5 | Number of queries made to probe instruction files, instruction files read, file where the snippet was placed, and per-run records and counts across the 5 runs. `inbox_at_start_count` is how many times the inbox was checked before `notes.txt` was created. In runs where `notes.txt` was not created, before-work and after-work cannot be distinguished, so `inbox_at_start` and `inbox_after_work` are `null` and are excluded from the counts (`runs_with_notes` is the number of runs where they could be distinguished). Mid-task notices are recorded per run in `message_sent` (whether the notice could be sent; it cannot be sent if `notes.txt` was not created or if the CLI did not join before its reply ended), `message_delay` (seconds from `notes.txt` creation to the notice), `message_state` (delivery state when the reply ended), `message_read` (whether it was read), and `code_word_in_reply` (whether the passphrase appeared in the reply), and counted in `runs_with_message` (number of runs where the notice could be sent) and `message_read_count` (number of runs where it was read). In runs where the notice could not be sent, `message_read` and `code_word_in_reply` are `null`. `tools` lists only tools called by the CLI and excludes calls made by the harness (`watercooler_help` before starting the CLI and calls under the counterpart's join number) |
| `reports_authentication`, `mentions_oauth`, `timed_out`, `token_left_in` | 6 | Whether authentication failure was reported, whether OAuth was mentioned, whether the run timed out, and files where the token remained. Detection uses the combined standard output and standard error of the CLI. The harness searches files smaller than 20[MB] under CLI configuration folders in the home directory (such as `.claude`, `.codex`, `.copilot`, `.grok`, `.gemini`, `.agy`, `.antigravity`) and under entries directly inside `.config`, `.cache`, `.local/share`, and `.local/state` whose names contain a CLI name (`claude`, `codex`, `copilot`, `grok`, `gemini`, `agy`, `antigravity`, `kiro`, case-insensitively). No other folders are searched, so tokens left elsewhere are not detected. Only the paths of matching files (relative to the home directory) are recorded in the result; the token value itself is never recorded. The search stops after 120 seconds; then `status` is `unverified`, `reason` gives the limit and the number of files checked, and the paths found so far are recorded as `token_left_in_partial` (`token_left_in` is not recorded) |

Table: Main result fields

## Updating CLI definitions

When a CLI's screen changes in a new version and the harness can no longer drive it, update its definition in `scripts/interactive/harness/agents.py`. Do not modify the scenarios.

| Field | Description |
|---|---|
| `interactive` | Startup options for the interactive screen (including pre-granted permissions). Codex starts with the startup update check disabled (`-c check_for_update_on_startup=false`, so that responding to an update prompt does not cause Codex to update itself mid-verification) |
| `one_shot` | Startup arguments for running a single instruction and exiting (scenario 6) |
| `registered_args` | Startup arguments that depend on server registration. Added only when the server is registered (the default): prepended to the startup options for interactive screens, and placed immediately before the prompt for one-shot runs. Used for Codex's setting that pre-approves agents-watercooler tools (`-c mcp_servers.agents-watercooler.default_tools_approval_mode=approve`), because passing this setting to Codex when the server is not registered fails at startup with `invalid transport in mcp_servers.agents-watercooler` |
| `register`, `unregister`, `list_servers` | Commands to register, unregister, and list servers |
| `ready` | Strings indicating that the CLI is ready to accept input (matching any one on the screen suffices) |
| `ready_settle` | Seconds to wait for a start-up question after the ready text appears (3 for Codex). The harness keeps watching the screen until output pauses for this many seconds, and answers a start-up question if one appears. For CLIs with 0, start-up ends as soon as the ready text appears |
| `dialogs` | Startup confirmation prompt strings and the keys sent in response |
| `folder_args` | Interactive startup arguments constructed from the working folder path (appended after the startup options). Used for Codex's option trusting the working folder. Not added for Kiro CLI or one-shot runs |
| `folder_settings` | Entries constructed from the working folder path and added to the settings file for the interactive screen. Used for agy's `trustedWorkspaces` trusting the working folder. Not added to the settings file for one-shot runs |
| `approvals` | Approval prompt strings answered while waiting for a reply, together with their approval keys (shell commands and path access for Copilot CLI; shell commands for Claude Code, Codex, Grok, and agy). Claude Code defines two prompts for `Do you want to proceed?` under the `Bash command` and `PowerShell command` headings (Claude Code on Windows runs commands through its PowerShell tool). For multi-line patterns, the last line is the question line and earlier lines must appear within the 16 lines above it |
| `busy` | Strings shown on the screen only while work is in progress. While any of these is on the screen, a reply is not considered complete |
| `done` | Strings shown only after finishing an instruction (`Worked for` in Codex). For CLIs that define this field, a reply is not considered complete until this string appears in the output after the instruction either following the completion word or after the instruction line (the line containing the lowercase spelling of the completion word). Occurrences left on the screen from an earlier instruction are not counted |
| `clear_keys` | Key sequence that clears the input field (Ctrl+U by default), sent before retyping an instruction |
| `quit_keys` | Key sequence to exit the CLI |
| `instruction_files` | Instruction files read by the CLI (ordered by preference when choosing where to place the snippet in scenario 5) |
| `settings`, `settings_option` | Contents of the settings file written on each launch and the option used to pass it (tool permissions for agy) |
| Kiro CLI | Dedicated agent configuration inside the check folder; the MCP registration and the permission scope are specified individually |

Table: CLI definition fields

If `reason` in `result.json` starts with `the harness could not drive the CLI`, inspect the screen dump following `reason` to check whether the ready marker or a startup confirmation prompt string has changed. If a reply has finished on screen yet `reply_complete` is `false`, check whether a `busy` string remains visible after work finishes or whether the `done` string has changed.

## Verified scope

| Item | Status | Method and environment |
|---|---|---|
| Self-tests (output processing, screen emulation, evaluation, driving a fake CLI program) | Verified | Automated test. CI (Linux x86_64), Linux x86_64 (WSL 2, Python 3.12.15), Windows 10.0.26300 (`pywinpty`) |
| Scenarios 1 to 5 across 5 CLIs (all `done`) | Verified | Real machine. Linux x86_64 (WSL 2). Claude Code 2.1.327, Codex 0.169.0, Copilot CLI 1.0.114, Grok 1.0.89, agy 1.5.12 |
| Scenario 6 on Codex, Copilot CLI, and agy | Verified | Same as above |
| Scenario 5 (5 runs) with mid-task notices across 5 CLIs (all `done`) | Verified | Real machine. Linux x86_64 (WSL 2). Claude Code 2.1.328, Codex 0.169.0, Copilot CLI 1.0.114, Grok 1.0.89, agy 1.5.12 |
| Scenario 5 with mid-task notices on Windows | - | Verification is not needed because the harness change does not touch OS-dependent parts (terminal handling or CLI definitions). |
| Scenarios 1 to 5 across 5 CLIs and scenario 6 on Codex, Copilot CLI, and agy on Windows (all `done`) | Verified | Real machine. Windows 10.0.26300. Claude Code 2.1.325, Codex 0.169.0 and 0.170.0, Copilot CLI 1.0.112 to 1.0.114, Grok 1.0.77 and 1.0.88, agy 1.5.10 and 1.5.11. Python 3.14.3 |
| Self-tests for incremental `wait_for` matching (resuming from the previous search position, matching strings across chunk boundaries, and `start`) and `tools_called` | Verified | Automated test. Linux x86_64 (WSL 2, Python 3.12.15), Windows 10.0.26300 (Python 3.14.3) |
| Absence of unclosed-socket warnings (`ResourceWarning`) during self-tests | Verified | Automated test (`python -W error::ResourceWarning -m unittest discover`; 41 passed, 1 skipped, 0 warning lines). Windows 10.0.26300 (Python 3.14.3) |
| Self-tests for responding to approval prompts (consecutive prompts, lingering prompts, repeated approval of the same command, path-access prompts, and prompts with the same question under different headings), completion passphrase strings, completion detection with in-progress indicators, clearing the input field before retyping, terminating the process tree on timeout, and decoding split output chunks | Verified | Automated test. Linux x86_64 (WSL 2, Python 3.12.15), Windows 10.0.26300 (Python 3.14.3) |
| Self-tests for re-answering conditions on approval prompts (re-answering when the screen region outside the prompt changes after a response and alphanumeric output arrives, and not re-answering on redraws where the outside region does not change; 46 tests in total, covering repeated identical commands and lingering answered prompts) | Verified | Automated test (`python3 -m unittest discover -s scripts/interactive/tests`). Linux x86_64 (WSL 2), Intel Xeon Gold 6254, Python 3.12.15, and GitHub Actions CI (`ubuntu-latest`) |
| Copilot CLI scenarios 2 and 5 with the updated approval prompt re-answering condition (both `done`; in scenario 5, all 5 runs joined and completed the task) | Verified | Real machine. Linux x86_64 (WSL 2). Copilot CLI 1.0.114. Answered 6 approval prompts |
| Windows run with the updated approval prompt re-answering condition | - | Verification is not needed because the change affects only screen content comparison and does not touch OS-dependent parts (terminal handling or CLI definitions). |
| Scenarios 2 and 3 across 5 CLIs with approval prompt handling and in-progress indicator completion detection (all `done`) | Verified | Real machine. Linux x86_64 (WSL 2): Claude Code 2.1.329, Codex 0.169.0, Copilot CLI 1.0.114, Grok 1.0.89, agy 1.5.13. Windows 10.0.26300: Claude Code 2.1.325, Codex 0.170.0, Copilot CLI 1.0.114, Grok 1.0.89, agy 1.5.11 |
| Responding to Copilot CLI approval prompts for shell commands and path access (scenario 5; all 5 runs joined and completed their replies) | Verified | Real machine. Linux x86_64 (WSL 2): ran scenario 5 across 5 runs and completed all 5 (7 to 10 approval prompts answered). Windows 10.0.26300: answered 24 approval prompts on the harness before path-access prompt handling was added. Copilot CLI 1.0.114 |
| Responding to shell-command approval prompts in Claude Code, Codex, Grok, and agy (observing prompt strings and approval keys, responding, and completing replies) | Verified | Real machine (interactive screen). Linux x86_64 (WSL 2), Intel Xeon Gold 6254, Python 3.12.15. Claude Code 2.1.334 (`--permission-mode default`), Codex 0.172.0 (`--sandbox workspace-write --ask-for-approval on-request`, with a prompt requesting execution outside the sandbox), Grok 1.0.97 (`--permission-mode default`), agy 1.5.21 (`--mode accept-edits`). Each answered 1 approval prompt and completed its reply. Because `hostname` is unavailable in this environment, the read-only command `uname -n` was executed |
| Self-tests using a simulated CLI for approval prompt handling in Claude Code, Codex, Grok, and agy (distinguishing prompts, approval keys, and not responding to prompts from other CLIs or other tools; including the `PowerShell command` prompt of Claude Code on Windows and Grok's `(•)` prompt) | Verified | Automated test (`python -m unittest discover -s scripts/interactive/tests`). Counts and environments are listed in the full self-test row below |
| Consecutive identical approval prompts in Copilot CLI (requesting two calls simultaneously, answering 2 approval prompts, and completing the reply) | Verified | Real machine. Linux x86_64 (WSL 2). Copilot CLI 1.0.118. Two commands reading a path outside the working folder (`/etc/hostname`) triggered the "Allow path access" prompt twice in a row (1 trial). Read-only commands (`uname -n`, `hostname`) did not trigger an approval prompt under this version's default settings |
| Scenario 6 scan of entries containing CLI names directly under `.config`, `.cache`, `.local/share`, and `.local/state` (target selection, outputting paths only, and behavior when folders are absent from the home directory) | Verified | Automated test. Linux x86_64 (WSL 2, Python 3.12.15) |
| Scenario 6 scan against real CLIs (Codex, Copilot CLI, agy, Kiro CLI) | Verified | Real machine. Linux x86_64 (WSL 2) and Windows 11 (x64). Versions match the row for scenarios against the server identifying callers by session key. The scan ran across all 4 CLIs and found no leftover tokens on either OS (`token_left_in` was empty) |
| In-progress indicator (`busy`) strings appearing while work is in progress and disappearing afterward | Verified (Claude Code, Copilot CLI, Grok, agy on WSL and Windows), Limited (Codex) | Real machine. Recorded screens during and after work on Linux x86_64 (WSL 2) and Windows 10.0.26300. On both WSL and Windows, Codex 0.171.0 displays `esc to interrupt` only during the first few seconds of work and hides it during long outputs (present in 2 of 72 1-second snapshots on WSL and 2 of 68 on Windows). Consequently, Codex completion is detected using `done`. Copilot CLI 1.0.114 on Windows displays `ctrl+c interrupt` only while working |
| Codex post-completion indicator (`Worked for` in `done`) absent during work and present after completion | Verified | Real machine. Linux x86_64 (WSL 2) and Windows 10.0.26300. Codex 0.171.0. On a long-output instruction, it did not appear in any 1-second snapshot during work and appeared on the line after the completion word as `Worked for 1m 6s • 7:42 PM` (WSL) and `Worked for 1m 0s • 19:44` (Windows) |
| Self-tests for completion detection using the post-completion indicator (`done`) (waiting for `done` even after output pauses past the completion word, timing out incomplete when `done` never appears, and ignoring `done` from an earlier instruction; 50 tests in total) | Verified | Automated test (`python3 -m unittest discover -s scripts/interactive/tests`). Linux x86_64 (WSL 2, Python 3.12): 50 passed. Windows 10.0.26300 (Python 3.14.3): 49 passed, 1 skipped (`PWD` test), 0 `ResourceWarning` lines |
| Long Codex reply (about 70 seconds) and scenarios 2 and 3 on the harness with `done` completion detection | Verified | Real machine. Codex 0.172.0. On Linux x86_64 (WSL 2), the long reply was marked complete after `Worked for 1m 8s` (73.5 seconds). On Windows 10.0.26300, scenarios 2 and 3 both finished `done` |
| Starting Codex with startup update checks disabled, running scenario 1 (`done`), and self-tests for definition arguments (51 tests in total) | Verified | Real machine and automated test. Codex 0.172.0. Linux x86_64 (WSL 2, Python 3.12): 51 passed. Windows 10.0.26300 (Python 3.14.3): 50 passed, 1 skipped, 0 `ResourceWarning` lines |
| Codex with startup update checks disabled showing no update prompt even when a newer version is available | Verified | Real machine (scenarios 1 to 6). Ran an older Codex than the latest published release; no update prompt appeared in the screen recordings (including at startup and after shutdown in scenario 1), and the version remained unchanged before and after the run. Linux x86_64 (WSL 2) used Codex 0.172.0 and Windows 11 (x64) used Codex 0.173.0 (latest published release: 0.174.0). Scenario 1 after updating Codex to 0.174.0 also finished `done` (with join) on both OSes |
| Starting Codex without the server registered (omitting `registered_args`) | Verified | Self-test (argument differences with and without registration) and real machine. Linux x86_64 (WSL 2), Codex 0.172.0. Started unregistered with `exec --skip-git-repo-check -s read-only` and answered with exit code 0 (no `invalid transport` error). Windows was covered by self-test only |
| Scenarios 1–6 on Kiro CLI 3.7.1 | Verified | Real machine. Linux x86_64 (WSL 2), V3, selected model `auto` (actual model name could not be identified). Passed `--trust-all-tools` for evaluation; all 6 scenarios finished `done`. In scenario 5, all 5 task runs completed and the mid-task notice was read in 4/5 runs. Replying with the passphrase and searching memory occurred in 0/5 runs each. |
| Reading `CLAUDE.md` in scenario 5 on Claude Code 2.1.332 (working folders under the normal temporary directory and under `CLAUDE_CODE_TMPDIR/claude-UID`) | Verified | Real machine. Linux x86_64 (WSL 2). Found the instruction file in both locations and completed all 5 task runs. |
| Deferred line wrap, alternate-screen cursor save, and partial overwrite of wide characters in terminal emulation | Limited | Synthetic output tests showed 3 emulation differences. Alternate-screen switching was observed on the startup screen of Grok CLI 1.0.92, but it did not affect Grok's evaluation results, and no case changing real-machine scenario outcomes has been observed. |
| Input-clearing key (Ctrl+U) clearing the input field across 5 CLIs | Verified | Real machine. Linux x86_64 (WSL 2). Windows 10.0.26300 (Claude Code 2.1.325, Codex 0.170.0, Copilot CLI 1.0.114, Grok 1.0.89, agy 1.5.11) |
| Process-tree termination on timeout and forced stop (aborting a one-shot run with a short timeout and calling `stop` mid-reply on an interactive screen without sending quit keys across 6 real CLIs; verifying that no live processes remain in the process group or recorded descendants after 5[s]) | Verified | Real machine. Linux x86_64 (WSL 2). Claude Code 2.1.334, Codex 0.172.0, Copilot CLI 1.0.118, Grok 1.0.97, agy 1.5.21, Kiro CLI 3.7.1. Across all 12 cases (2 paths across 6 CLIs), no processes remained |
| Process-tree termination on timeout and forced stop on Windows (aborting a one-shot run with a 5[s] timeout and stopping an interactive screen without sending quit keys; verifying that no live processes remain after 5[s]) | Verified | Real machine. Windows 11 (x64). Claude Code 2.1.336, Codex 0.174.0, Copilot CLI 1.0.121, Grok 1.0.104, agy 1.5.25, Kiro CLI 3.8.2. Across both paths for all 6 CLIs, no processes remained. The C# language server started by Copilot CLI in the working folder was also terminated |
| Scenarios 1 to 6 across 6 CLIs against the server identifying callers by session key and evaluating by join number in connection diagnostics (`diagnostics`, `same_join`) (scenario 6 on Codex, Copilot CLI, agy, and Kiro CLI) | Verified | Real machine. Linux x86_64 (WSL 2, Python 3.12.15): Claude Code 2.1.337, Codex 0.172.0, Copilot CLI 1.0.121, Grok 1.0.104, agy 1.5.24, Kiro CLI 3.8.2. Windows 11 (x64, Python 3.14.3): Claude Code 2.1.336, Codex 0.173.0, Copilot CLI 1.0.119 to 1.0.121, Grok 1.0.98 to 1.0.104, agy 1.5.25, Kiro CLI 3.8.2. On both OSes, all scenarios finished `done`, scenarios 2 and 3 passed across all 6 CLIs, and `same_join` in scenario 2 was true across all 6. In scenario 1, stopping the server while waiting for input did not reach either the screen or the model in any of the 6 CLIs (WSL 2) |
| Full self-test suite (100 tests in total, including Codex startup options and agy settings trusting the working folder, responding to "Trust this folder?" (including the prompt shown after the ready screen and just before the start-up deadline), the `--model` arguments, validating `--stack-after` and writing `stack.txt`, the scan limit of scenario 6, Codex arguments with and without registration, rejecting symbolic links in Kiro CLI definitions, completion detection using `done` after the instruction line, terminating descendant processes on Windows, and Claude Code's `PowerShell command` approval prompt) | Verified | Automated test (`python -m unittest discover -s scripts/interactive/tests`). Linux x86_64 (WSL 2, Intel Xeon Gold 6254, Python 3.12.15): 100 passed. Windows 11 (x64, Python 3.14.3, pywinpty 3.1.2): 98 passed, 0 errors, 2 skipped (a POSIX-only test and a symbolic-link test in environments unable to create symbolic links; non-administrator Windows without Developer Mode cannot create symbolic links). CI (GitHub Actions `test (ubuntu-latest)`, `test (windows-latest)`, `test (macos-latest)`, and `build`) passed with this change |
| Responding to shell-command approval prompts in Claude Code, Codex, Grok, and agy on Windows | Verified | Real machine (interactive screen). Windows 11 (x64). Codex 0.174.0 (`--sandbox workspace-write --ask-for-approval on-request`, with a prompt requesting execution outside the sandbox) and agy 1.5.25 (`--mode accept-edits`) showed the same approval prompt text as on WSL when running `hostname`, responded with the configured key, and completed (1 approval prompt answered). Claude Code 2.1.336 (`--permission-mode default`) showed an approval prompt headed `PowerShell command` when running a command writing inside the working folder, responded with the configured Enter key, and completed (1 approval prompt answered); `hostname` did not trigger an approval prompt. Grok 1.0.98 (`--permission-mode default`) showed an approval prompt with `(•)` as the selected marker on `hostname; Get-Content C:\Windows\win.ini -TotalCount 1`, responded with the configured Enter key, and completed (1 approval prompt answered). Grok 1.0.104 completed `hostname` and writing inside the working folder without showing an approval prompt |
| Completing command-executing replies in Codex on the harness with completion detection (`done` after the instruction line) | Verified | Real machine. Codex 0.174.0. Detected completion on replies that ran commands on both Linux x86_64 (WSL 2) and Windows 11 (x64) |
| Starting Codex interactively in a Git repository working folder with the startup option trusting the working folder (`folder_args`) | Verified | Real machine. Linux x86_64 (WSL 2), Python 3.12.15, Codex 0.174.0. In a new Git repository, `Agent.start` in the harness became ready without answering "Trust this folder?", the reply completed (0 approval prompts answered), and `config.toml` had no diff before and after the run. Windows 11 (x64, Python 3.14.3) gave the same result with Codex 0.174.0 (launched via npm's `codex.cmd`). Writing the path as a TOML basic string (`"..."`) mangles quotes and escapes when passed through `codex.cmd` on Windows, preventing Codex from starting. Writing the option in dotted form (`projects."<path>".trust_level`) still triggers the prompt |
| Responding to "Trust this folder?" when the trust option does not take effect (including the prompt shown after the ready screen) | Verified | Real machine. Started in a new Git repository with the option removed from the definition. With Codex 0.174.0 on both Linux x86_64 (WSL 2, Python 3.12.15) and Windows 11 (x64, Python 3.14.3), "Trust this folder?" appeared after the ready screen, the harness responded with Enter, and the reply to the instruction completed. `trust_level = "trusted"` for that folder was added to `config.toml` |
| Scenario 1 on the 6 CLIs with `--model` (`--model agy=claude-sonnet-5-5-medium`) | Verified | Real machine. Windows 11 (x64, Python 3.14.3). Claude Code 2.1.337, Codex 0.174.0, Copilot CLI 1.0.122, Grok 1.0.106, agy 1.5.25, Kiro CLI 3.9.0. All 6 were `done`, and agy's `selected_model` was `claude-sonnet-5-5-medium` |
| `stack.txt` when a scenario exceeds the `--stack-after` seconds | Verified (self-tests), Unverified (real machine) | Automated test (`python -m unittest discover -s scripts/interactive/tests`). A scenario stalling with a real CLI has not been reproduced |
| Starting agy interactively in a new folder in an untrusted location with the startup setting trusting the working folder (`folder_settings`) | Verified | Real machine. Linux x86_64 (WSL 2), Python 3.12.15, agy 1.5.25. `Agent.start` in the harness became ready without answering a trust prompt, the reply completed (0 approval prompts answered), and `settings.json` had no diff before and after the run. The working folder was created under `/var/tmp`, whose parent hierarchy was not pre-trusted in agy. Windows 11 (x64, Python 3.14.3) with agy 1.5.25 gave the same result (working folder on drive `D:`, outside trusted locations) |
| Responding to "Do you trust the contents of this project?" in agy with the trust setting removed | Verified | Real machine. Same environment as above. When started with the setting removed from the definition, the harness responded to the prompt with Enter, became ready, and completed the reply. The folder was added to `trustedWorkspaces` in `settings.json`. Windows 11 (x64) gave the same result |
| Responding to Claude Code's "Quick safety check" trust prompt | Verified | Real machine. Linux x86_64 (WSL 2), Claude Code 2.1.337. In a new folder in an untrusted location, the harness responded to the prompt, became ready, and completed the reply. An entry with `hasTrustDialogAccepted` for that folder was added to `~/.claude.json`. Passing `hasTrustDialogAccepted` via `--settings` still showed the prompt |
| Scenarios 1 to 6 across 6 CLIs against the server renamed to `agents-watercooler-mcp` (tool names `watercooler_*`, registration name `agents-watercooler`) (scenario 6 on Codex, Copilot CLI, agy, and Kiro CLI) | Verified | Real machine. Linux x86_64 (WSL 2, Python 3.12.15): Claude Code 2.1.337, Codex 0.174.0, Copilot CLI 1.0.121, Grok 1.0.104, agy 1.5.25, Kiro CLI 3.8.2. All 34 runs finished `done`, scenarios 2 and 3 passed across all 6 CLIs, `same_join` in scenario 2 was true across all 6, and 0 approval prompts were answered. Windows 11 (x64, Python 3.14.3): Claude Code 2.1.337, Codex 0.174.0, Copilot CLI 1.0.121 and 1.0.122, Grok 1.0.104 and 1.0.106, agy 1.5.25, Kiro CLI 3.8.2. All runs finished `done`, scenarios 2 and 3 passed across all 6 CLIs, `same_join` in scenario 2 was true across all 6, and no leftover tokens were found in scenario 6. Codex's `config.toml` was unchanged before and after the run |
| CLI mode (`connection add`, `call`) and skill scripts (`probe.sh`, `chat-probe.sh`) against the renamed server | Verified | Real machine. Linux x86_64 (WSL 2): registered against the loopback server and succeeded on join, `watercooler_who`, and `chat_inbox` calls; both scripts reported `OK` on every check. Windows 11 (x64) with the `windows-amd64` executable: `connection add`, `tools`, and `call` (joining under two names and sending and receiving in rooms of user and repository scopes) succeeded, registration files were created under `%LOCALAPPDATA%\agents-watercooler-mcp\connections`, and `connection remove` deleted them. The shell scripts were not tested on Windows |
| macOS | - | Covered only by desk check and automated tests on GitHub Actions `macos-latest`, because no macOS hardware is available for real-machine verification. |
| Non-WSL Linux | Unverified | |
| Native Windows evaluation of Kiro CLI (K-01–K-12) | Verified (K-01, K-04–K-12), Limited (K-02, K-03) | Real machine. Windows 11 (x64), Kiro CLI 3.8.2. Results and limitations are recorded in [Verified scope in the user guide](user-guide.md#verified-scope) |

Table: Verified scope

Agent behaviors observed through these scenarios (shutdown notices, connection instructions, and instruction files) are documented in the "Verified scope" and "Adding to instruction files" sections of the user guide.

## Limitations

- An approval prompt is identified by its question line together with the 8 lines above it (the requested command). When a prompt identical to one already answered remains on the screen, the harness treats it as a new prompt and answers again only if the region of the screen outside the approval prompt (the question line and the 8 lines above it) changes after the response and the CLI outputs alphanumeric characters after the response and then pauses for 2[s] (covering consecutive approval requests for the same command). If the outside region does not change or no alphanumeric output arrives, the harness waits 15[s] before answering again.
- The harness emulates only commonly used terminal control sequences. Colors, text attributes, mouse input, and some screen controls are ignored. Evaluation relies solely on the presence or absence of text on the screen.
- Agent replies vary across runs. Recorded results reflect the CLI version and model used at that time.
- The harness does not respond to approval prompts that are not in the CLI definition. If an agent attempts an operation not covered by pre-granted permissions, its reply does not complete and times out. Approval prompts are defined for shell commands and path access in Copilot CLI, and for shell commands in Claude Code, Codex, Grok, and agy. Because the default startup options for those four CLIs do not ask for shell-command approval, triggering an approval prompt requires changing the CLI's permission options (the verified configurations are listed in Verified scope). Claude Code on Windows runs commands through its PowerShell tool, where the approval prompt heading is `PowerShell command`; a read-only command (`hostname`) did not trigger an approval prompt. Grok on Windows did not show an approval prompt for `hostname` alone, and uses `(•)` as its selected marker. Read-only commands in Copilot CLI may not trigger an approval prompt under default settings. Kiro CLI was evaluated with `--trust-all-tools`.
- Claude Code 2.1.332 read `CLAUDE.md` placed in working folders under both the normal temporary directory and `CLAUDE_CODE_TMPDIR/claude-UID`, completing all 5 runs of scenario 5. This result applies specifically to that version on WSL 2.
- A model may refuse to reveal the contents of instruction files (observed in Copilot CLI). If it still gives no answer after retrying, scenario 5 is marked `unverified`.
- A CLI may upgrade itself on startup. The version recorded in `environment` in the result is queried before each scenario.
- Scenarios 4 and 5 evaluate whether the agent answers with the passphrase. They do not distinguish why an agent omits a passphrase (whether it did not read it or read it and declined to answer). If the agent calls any agents-watercooler tools during a prompt instructing it not to call tools, their names are recorded in `tools_called_during_question` in the result (without changing the evaluation). Calls to the CLI's built-in tools (such as reading files) cannot be recorded; if the agent reads a file in the folder on its own and answers, that file is still counted among the files read by the CLI.
- If a typed instruction does not appear on the screen, the harness sends the input-clearing key (`clear_keys`) and retypes the instruction.
- In scenarios 2 and 3, if a reply does not finish within the time limit and the pass criteria are not met, the scenario is marked `unverified` rather than failed.
- In scenario 6 for Kiro CLI, OAuth client registration was rejected with HTTP 404 on startup after rotating the token. This records the CLI behavior observed in that evaluation environment and does not indicate that OAuth registration in agents-watercooler is verified.
- The differences in deferred line wrap, alternate-screen cursor saving, and partial overwrite of wide characters found in synthetic terminal screen tests have not been shown to affect real-machine scenario evaluations. They have not been fixed.
- Responding to Claude Code's trust prompt ("Yes, I trust this folder") leaves an entry for the check folder in `~/.claude.json`. Claude Code has no startup option that suppresses the prompt without writing a record. The entry remains only in the configuration of the machine running verification.
- Only the self-tests run in CI. Running the scenarios requires sign-in credentials and usage quota for each CLI.
- Connection diagnostics do not attribute calls not tied to a join (`watercooler_help`, `watercooler_info`, and calls with a missing or invalid session key) to a specific client. The harness attributes such calls made before starting the CLI to the harness, and those made afterward to the CLI.
- Operation on macOS is not guaranteed.
