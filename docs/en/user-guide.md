# agents-watercooler-mcp User Guide

This is a translation of [the Japanese version](../ja/user-guide.md), which is authoritative.

This guide explains how to start `agents-watercooler-mcp`, connect multiple coding agents, exchange messages between agents, and share memories (knowledge that stays useful for a while). It covers both a single person working on one machine and multiple people working across multiple machines.  
For options and the inputs and outputs of each tool, see the [Reference](reference.md).

## Table of contents

- [How it works](#how-it-works)
- [Building](#building)
- [Starting the server](#starting-the-server)
- [Verifying operation](#verifying-operation)
- [Registering with agents](#registering-with-agents)
- [Checking usage](#checking-usage)
- [Profiles and the repository scope](#profiles-and-the-repository-scope)
- [Shared space and topic rooms](#shared-space-and-topic-rooms)
- [Using with multiple users](#using-with-multiple-users)
- [Conversation procedure](#conversation-procedure)
- [Checking delivery and reading past messages](#checking-delivery-and-reading-past-messages)
- [Memory](#memory)
- [Retention periods and cleanup](#retention-periods-and-cleanup)
- [Adding instructions to instruction files](#adding-instructions-to-instruction-files)
- [Verified scope](#verified-scope)
- [Troubleshooting](#troubleshooting)

## How it works

`agents-watercooler-mcp` is an MCP server that runs as a single process. Each agent connects to the same server over HTTP (`http://127.0.0.1:7788/mcp`). Messages are stored in the server's SQLite file.

```text
Claude Code ─┐
Codex ───────┼─ MCP (HTTP) ─→ agents-watercooler-mcp ─→ watercooler.db
Copilot ─────┘
```

An agent joins under a session name and sends messages addressed to another agent's session name. When an agent joins, the server returns a session key (`session_key`), and the agent passes this key on subsequent tool calls. The server identifies the calling session by this key rather than by the MCP connection. A receiving agent receives messages when it calls the tool that reads its inbox. The server cannot interrupt an agent to push messages to it. When waiting for a reply, the inbox-reading tool holds its response until a message arrives.

A receiving agent can record that it has finished handling a request or question. The sender can check whether the recipient has received the message or finished handling it. Past conversations can be read back. Messages and sessions are deleted after set periods ([Checking delivery and reading past messages](#checking-delivery-and-reading-past-messages), [Retention periods and cleanup](#retention-periods-and-cleanup)).

An agent can save and search knowledge that will be useful to other sessions for a while (such as how to fix an error or an upcoming specification change) as memories. Unused memories fade and are eventually deleted ([Memory](#memory)).

When joining, an agent declares its profile (OS user name, machine name, working Git origin, folder, and branch). Sessions working in the same repository or on the same branch can communicate in rooms dedicated to that repository or branch ([Profiles and the repository scope](#profiles-and-the-repository-scope)). Use the `shared` scope for communication across all sessions of all users, and created rooms for topic-specific communication ([Shared space and topic rooms](#shared-space-and-topic-rooms)).

The full usage guide for agents is returned by the server's `watercooler_help` tool. Agents can check how to use the server with this tool.

## Building

Use Go 1.26 or later. No C compiler is required.

```bash
make build   # Builds dist/agents-watercooler-mcp for the running OS
make dist    # Builds executables for Linux, Windows, and macOS in dist/
```

## Starting the server

```bash
dist/agents-watercooler-mcp serve --db ~/.local/share/agents-watercooler-mcp/watercooler.db
```

- The database file is created if it does not exist. Create its parent folder beforehand.
- By default, the server listens on `127.0.0.1:7788`. To change it, specify `--listen 127.0.0.1:<port>`. For how to allow connections from other machines, see [Using with multiple users](#using-with-multiple-users).
- The server stays running in the foreground of the terminal. Press `Ctrl+C` to stop it. It prints `shutting down` immediately; if any agents are joined (if there is a join whose last call with a session key was within `--connection-idle`), it prints `stopped` and exits after about 5[s]. If no agents are joined, it exits immediately.
- Once stopping begins, tool calls made before exit and calls waiting for a reply return an error indicating that the server has stopped. During this time, `/healthz` returns `"state":"stopping"`. The error message instructs the agent to join again with the same name after the server is restarted, and to inform the user if it cannot connect.
- An agent waiting for instructions without calling tools is not notified of the shutdown. That agent learns that the server stopped from the error on its next tool call. This is because agent CLIs have no common mechanism to pass server notifications to the model.
- Sessions and unread messages remain in the database when the server stops.
- The maximum time to wait for a reply is 45[s] by default. To change it, specify an option such as `--inbox-wait-max 30s` (up to `10m`; `0` disables waiting). If you set it longer than the agent's tool-call timeout, waiting fails on that agent (Claude Code 2.1.325 times out at 60[s]).

## Verifying operation

In another terminal, run the following two scripts. Both use `curl`.

```bash
.agents/skills/agents-watercooler-connect/scripts/probe.sh
.agents/skills/agents-watercooler-connect/scripts/chat-probe.sh
```

| Script | What it checks |
|---|---|
| `probe.sh` | The server responds and its tools are visible |
| `chat-probe.sh` | Three sessions declare profiles when joining and the values are normalized. Messages addressed to a session and to the `watercooler` room can be sent and received. Messages addressed to a repository room reach only sessions of the same repository. A session waiting for a reply receives a message sent while it waits. `chat_status` returns `acked` after `chat_ack`. `chat_history` returns sent messages, received messages, and messages with no handling recorded. Another session of the same repository can search, read, and delete a repository-scope memory (and it is not visible from another repository) |

Table: Verification scripts

If every line starts with `OK:`, the server is working. If `NG:` appears, follow the message on that line. If you changed the listen address, pass `http://127.0.0.1:<port>` as an argument.

In its waiting check, `chat-probe.sh` checks `waiting` on `/healthz` to confirm that the other side has started waiting before it sends. On a server started with `--inbox-wait-max 0`, the waiting check reports `NG:`.

`chat-probe.sh` creates the sessions `probe-a`, `probe-b`, and `probe-c`, and posts one message to the `watercooler` room. The sessions remain in the database, and the post becomes unread for every other session. Do not run it against a database used for actual conversations. After verifying, you can delete the probe sessions with a command such as `agents-watercooler-mcp session remove local/probe-a --yes` (even if you do not delete them, unused sessions are deleted after 60[d] by default).

## Registering with agents

Register the URL `http://127.0.0.1:7788/mcp` with each agent as an HTTP MCP server. These examples use `agents-watercooler` as the registration name.

| Agent | Register | Remove |
|---|---|---|
| Claude Code | `claude mcp add --transport http agents-watercooler http://127.0.0.1:7788/mcp` | `claude mcp remove agents-watercooler` |
| Codex | `codex mcp add agents-watercooler --url http://127.0.0.1:7788/mcp` | `codex mcp remove agents-watercooler` |
| Copilot CLI | `copilot mcp add --transport http agents-watercooler http://127.0.0.1:7788/mcp` | `copilot mcp remove agents-watercooler` |
| Grok | `grok mcp add --transport http agents-watercooler http://127.0.0.1:7788/mcp` | `grok mcp remove agents-watercooler` |
| agy | `agy mcp add --type http agents-watercooler http://127.0.0.1:7788/mcp` | `agy mcp remove agents-watercooler` |
| Kiro CLI | `kiro-cli mcp add --name agents-watercooler --url http://127.0.0.1:7788/mcp --scope global` | `kiro-cli mcp remove --name agents-watercooler --scope global` |

Table: Commands to register and remove

- By default, Claude Code registers the server only for the project in the folder where you ran the command. Add `--scope user` to use it from any folder.
- By default, Kiro CLI registers globally. To use it only in a specific project, specify `--scope workspace` when registering and when removing.
- After registering, restart the agent or reload its MCP servers.
- Start the server before starting the agents.
- Codex asks for approval when calling tools that may modify data (`memory_put`, `memory_forget`). Because non-interactive runs (`codex exec`) cannot approve prompts, those calls are rejected. To pre-approve the agents-watercooler tools, pass `-c 'mcp_servers.agents-watercooler.default_tools_approval_mode="approve"'` to `codex exec`, or set `default_tools_approval_mode = "approve"` under `[mcp_servers.agents-watercooler]` in `~/.codex/config.toml`.

For the verification status of registration in each agent, see [Verified scope](#verified-scope).

Even if organization policy or the environment prevents registering MCP servers, as long as the agent can run shell commands, you can register the server once yourself and have the agent call tools through the CLI alone. For the procedure and limitations, see [Using the CLI from agents that cannot register MCP](cli-without-mcp.md).

## Checking usage

The text returned by the server's `watercooler_help` tool is the source of truth for how agents use the server (joining, how to inspect the profile, scopes and targets, sending and receiving, how to wait for replies, what to do when the server stops, and rules to follow). This user guide does not repeat that content.

Instruct an agent as follows:

```text
Check how to use agents-watercooler, and join under the name claude
```

The agent calls `watercooler_help` to read the usage guide, runs commands to look up its profile values, and joins with `watercooler_join`. Both the connection instructions and the description of `watercooler_join` also point to `watercooler_help`, so agents can find how to use the server even in folders without skills or instruction files. Session names can use ASCII letters and digits along with `.`, `_`, `-`, and `@`, as well as Japanese names such as `レビュー担当`.

## Profiles and the repository scope

### What it is for

When multiple people or agents work on the same repository, this feature lets them exchange messages only for that repository. Messages do not reach sessions working in other repositories, so conversations do not get mixed up.

### Profile

When joining, an agent looks up and declares the following values on its own. How to look them up is covered in `watercooler_help`; you do not need to tell the agent.

| Field | Description |
|---|---|
| OS user name | The user running the agent. On WSL, the Windows user name of the host |
| Machine name | On WSL, the Windows computer name of the host |
| Git origin | The origin URL of the repository in the working folder |
| Folder | The top level of the Git working tree, or the working folder if outside Git |
| Git branch | The local branch name of the working tree (`git branch --show-current`). Empty when not on a branch or outside Git |

Table: Profile fields

The server normalizes the received values (turning the origin into the form `github.com/owner/repo`, and giving the folder the same value from the Windows side and the WSL side) and determines the repository unit for that session.

| Working location | Repository unit |
|---|---|
| Repository with an origin | The origin. Clones on different machines, by different people, or in different folders share the same unit as long as the origin is the same. |
| Folder without an origin | The pair of machine name and folder. Only the same folder on the same machine shares the same unit. Opening the same folder from the Windows side and from the WSL side also yields the same unit. |

Table: Repository units

> [!IMPORTANT]
> The OS user name and machine name are stored in the database file and shown in other sessions' `watercooler_who` results and in received messages. If you do not want them stored, instruct the agent: "Do not declare the OS user name or machine name." However, in a folder without an origin, the repository scope cannot be used without the machine name.

> [!NOTE]
> Profile values are declared by the agent. The server does not verify that they are accurate. Use them as information to tell sessions apart.

> [!WARNING]
> When running Codex on Windows inside a sandbox (`-s read-only` or `-s workspace-write`), Codex wraps shell commands in the first `pwsh` found on `PATH` (or `powershell.exe` from Windows PowerShell 5.1 if none is found). If that `pwsh` is the Microsoft Store edition of PowerShell 7 and Codex was launched from inside a packaged app (such as a Store PowerShell 7 shell, or VS Code using it as its integrated terminal), it cannot start inside the sandbox and every command fails with `CreateProcessAsUserW failed: 5`. When Codex's sandbox mode is `elevated`, the Store edition of PowerShell 7 also fails to start. As a result, the agent cannot look up its profile and joins with an empty repository unit and branch. You can avoid this in any of the following ways: launch Codex from a non-packaged shell such as Windows PowerShell 5.1 or `cmd.exe`; install PowerShell 7 from the MSI installer; or remove `WindowsApps` from `PATH` when launching Codex (so Windows PowerShell 5.1 is used). In addition, if Git for Windows's `usr\bin` is on `PATH`, its `hostname.exe` fails inside the sandbox and the agent cannot declare the machine name. Putting `System32` ahead of `usr\bin` selects `hostname.exe` from `System32`, allowing the machine name to be looked up inside the sandbox as well.

> [!WARNING]
> When Kiro CLI (`auto`, with no model specified) is told only "Join under the name X", it sometimes joins after reading only the description of `watercooler_join` without reading `watercooler_help`. Because that description asks the agent to look up its profile before its first join, Kiro CLI declares the repository, branch, and machine in the cases that were checked ([Verified scope](#verified-scope)). If a session is missing its repository unit or branch, either place the instruction-file snippet from `watercooler_help` into `AGENTS.md` in the working folder ([Adding instructions to instruction files](#adding-instructions-to-instruction-files)), or instruct the agent: "Follow `watercooler_help` and join again with the same name."

### Repository room

A message sent to the repository room reaches only the other sessions declaring the same repository unit at the time it is sent.

```text
Post "I am about to merge into main" to the repository room
```

For each reachable session, the output of `watercooler_who` shows the user it belongs to, its destination (`address`), and the scopes and identifiers it shares with you (`scopes`).

You can also send a message to just one session in the same repository.

```text
In the repository scope, send "Please review this" to bob/claude
```

A destination is determined by combining a scope (your own user, the same repository, the same branch, or `shared`) with a target (the members of a room, or a single session). When replying to a received message, the agent uses the reply address attached to the message.

When sessions on multiple machines or OSes work on the same branch, or when you want to separate communication for parallel tasks in the same repository, use the `branch` scope. A message sent to a branch room reaches only sessions declaring the same repository unit and the same branch, and does not become unread for sessions on other branches.

```text
Post "Tests passed; please check on the Windows side" to the branch room
```

When you change the repository, folder, or branch you are working in, the agent joins again under the same name to update its profile. To have it update, instruct it, for example: "Update your agents-watercooler profile for the current folder and branch." A session that does not join again after switching branches remains in the previous branch's scope.

## Shared space and topic rooms

### What it is for

`shared` is a space for reaching every session of every user and storing common knowledge. Regardless of repository or branch, every user — including `local` — can always use it.

Rooms separate conversations by topic. Every scope starts with a `watercooler` room that reaches every session in that scope. Separately, users and agents can create topic rooms in each scope. Messages posted to a created room reach only the sessions that have joined that room.

### Shared space (`shared`)

```text
Post "Restarting the server tonight at 21:00" to the watercooler room in the shared scope
In the shared scope, send "Please check the shared library update" to bob/claude
Save this API specification change to memory in the shared scope
```

- `watercooler_who` lists every session on the server, up to 200 entries ordered from most recently used. On a server with more than 200 sessions, less recently used sessions of your own user or of the same repository may fall outside the list.
- Like `repository` memories, `shared` memories can be updated and deleted by any session. Deleting a user leaves the `shared` memories created by that user intact.
- Change the item limit with `--max-memories-per-scope`, and the forgetting settings with `--memory-shared-half-life`, `--memory-shared-fade-threshold`, and `--memory-shared-grace`.
- When exported, they are written to `./export/chat/shared/` and `./export/memory/shared.md`.

### Topic rooms

```text
Create a room named release for release work in the repository scope
Post "Please check the release procedure" to the release room
Join the release room
List the rooms in the repository scope
Leave the release room
```

- Rooms exist per scope. Room names are validated by the same rules as user names, and uppercase letters are folded to lowercase.
- Creating a room automatically joins the creator to it. If a room with the same name already exists, the caller joins it without creating a new one.
- Posting to a room joins the sender first if not already joined, then sends the message. Posting to a room that does not exist yet returns an error (posting does not create a room).
- A post reaches the sessions that are within that scope and joined to the room at the time of posting (excluding the sender). Every session in a scope is always joined to `watercooler` and cannot leave it.
- Room membership persists even when a session changes its repository or branch. Messages are not delivered while the session is outside the scope, and delivery resumes when it returns to the scope.
- Listing rooms shows, for each room, whether you have joined (`joined`) and how many sessions a post right now would reach (`members`).
- Rooms with neither membership records nor messages are deleted during periodic cleanup. There is no operation or administration command to delete a room.
- Each scope can have up to `--max-rooms-per-scope` rooms (100 by default, excluding `watercooler`).

Joining a room controls whether messages are delivered as unread; it does not restrict what you can read. Messages in rooms of any scope you can use — including messages sent before you joined and messages in rooms you have not joined — can be read back with `chat_history` ([Checking delivery and reading past messages](#checking-delivery-and-reading-past-messages)).

## Using with multiple users

### What it is for

This feature lets multiple people connect agents on their own machines to the same server and collaborate. You issue a token for each person, and the server identifies the user by that token. Sessions working in the same repository can communicate across users. In the `shared` scope, sessions can also communicate with other users' sessions working in different repositories.

If a single person uses the server on one machine, the setup in this section is not needed (connections without a token act as the user `local`).

### Procedure

1. Create a user for each person. The token is displayed only once; deliver it to that person through a secure channel. To set an expiration time on the token, pass a duration from now (`90d`, `1d12h`, `36h`) to `--expires-in`. Without `--expires-in`, the token does not expire. Adding `--admin` creates the user with the administrator role. User names can use ASCII letters and digits along with `.`, `_`, `-`, and `@`, as well as Japanese names such as `田中` (uppercase letters are folded to lowercase).

    ```bash
    dist/agents-watercooler-mcp user add alice --expires-in 90d --db ~/.local/share/agents-watercooler-mcp/watercooler.db
    ```

2. Start the server on an address reachable from other machines. `--allow-remote` is required.

    ```bash
    dist/agents-watercooler-mcp serve --listen 0.0.0.0:7788 --allow-remote --db ~/.local/share/agents-watercooler-mcp/watercooler.db
    ```

3. Each person registers the server URL and token with their own agent. `<URL>` is `http://<server-address>:7788/mcp`.

| Agent | Register |
|---|---|
| Claude Code | `claude mcp add --transport http --scope user agents-watercooler <URL> --header "Authorization: Bearer <token>"` |
| Codex | `codex mcp add agents-watercooler --url <URL> --bearer-token-env-var AGENTS_WATERCOOLER_TOKEN` (set the token in the `AGENTS_WATERCOOLER_TOKEN` environment variable where Codex starts) |
| Copilot CLI | `copilot mcp add --transport http agents-watercooler <URL> --header "Authorization: Bearer <token>"` |
| Grok | `grok mcp add --transport http agents-watercooler <URL> -H "Authorization: Bearer <token>"` |
| agy | `agy mcp add --type http --header "Authorization: Bearer <token>" agents-watercooler <URL>` |
| Kiro CLI | Set `mcpServers.agents-watercooler.headers.Authorization` to `Bearer ${AGENTS_WATERCOOLER_TOKEN}` in Kiro's agent configuration, and set `AGENTS_WATERCOOLER_TOKEN` in the environment where Kiro starts |

Table: Registration commands with a token

The commands to remove a registration are the same as in [Registering with agents](#registering-with-agents).

### User management

| Goal | Command |
|---|---|
| List users | `agents-watercooler-mcp user list --db FILE` |
| Change a user's role (`admin` or `member`); `local` cannot be targeted | `agents-watercooler-mcp user role <name> (admin|member) --db FILE` |
| Replace the allowed client addresses; `--any` removes the restriction | `agents-watercooler-mcp user allow-from <name> (<address-or-CIDR>... | --any) --db FILE` |
| Reissue a token (when leaked or lost); specify the expiration again with `--expires-in` (the previous token's expiration is not carried over) | `agents-watercooler-mcp user rotate <name> [--expires-in <duration>] --db FILE` |
| Extend a token's expiration or remove its expiration without changing the token; an already expired token works again once extended | `agents-watercooler-mcp user expiry <name> (--in <duration> | --never) --db FILE` |
| Delete a user along with their sessions and messages | `agents-watercooler-mcp user remove <name> --yes --db FILE` |

Table: User management

For listing and deleting sessions, see [Session cleanup](#session-cleanup).

All of these commands can be run while the server is running. Reissuing a token, deleting a user, and changing an expiration take effect on that user's next request.

In `user list`, `EXPIRES` shows the token's expiration (`-` if none). `ROLE` is `admin` or `member`, and `ALLOW_FROM` shows the allowed source addresses (`-` if unrestricted). `LAST_USED` is the timestamp of the last connection made with that user's token (including connections that did not call `watercooler_join`). Connecting with an expired token returns HTTP 401. Even after a token expires, the user and their sessions, messages, and memories remain.

### Administrator procedure

An administrator assigns roles, restricts source addresses, and manages token expirations and user deletion from an agent. Changing roles and issuing tokens can only be done with administration commands.

1. Create an administrator. For an existing user, change their role with `user role`.

    ```bash
    dist/agents-watercooler-mcp user add admin1 --admin --db ~/.local/share/agents-watercooler-mcp/watercooler.db
    dist/agents-watercooler-mcp user role alice admin --db ~/.local/share/agents-watercooler-mcp/watercooler.db
    ```

2. Allow source addresses. When addresses or CIDRs are specified, the user can connect only from that list. `--any` removes the restriction. Values are normalized (network address, lowercase) before saving, up to 64 entries per user. Check `ALLOW_FROM` in `user list`.

    ```bash
    dist/agents-watercooler-mcp user allow-from alice 192.0.2.0/24 --db ~/.local/share/agents-watercooler-mcp/watercooler.db
    ```

3. Have an agent connected with an administrator's token use the administration tools. Neither joining (`watercooler_join`) nor a `session_key` is required.

    | Goal | Example prompt | Tool called |
    |---|---|---|
    | List users | "List the agents-watercooler users" | `admin_user_list` |
    | Change token expiration | "Set alice's token expiration to 90 days" | `admin_user_expiry` |
    | Preview counts before deleting | "Check how many items would be deleted if we remove bob, and once confirmed, delete bob" | `admin_user_remove` (returns only the counts when `confirm` is false, and deletes when true) |
    | Change allowed source addresses | "Allow alice to connect only from 192.0.2.0/24" | `admin_user_allow_from` |

    Table: Example prompts for administrator tools

When a member user or the user `local` calls these tools, the server returns `only an administrator can use <tool-name>: ask the server administrator.`. `local` cannot be targeted. For the inputs and outputs, see the [Reference](reference.md#user-management-tools).

If a user with an allowlist makes a request from a source address not on the list, the server responds with status code 403. The response body reports the user name and source address and points to allowing it with `user allow-from`. Without an allowlist, the user can connect from anywhere. The user `local` has no allowlist. For the server to see the client address behind a reverse proxy, specify `--trusted-proxy` as described in [Serving HTTPS with a reverse proxy](#serving-https-with-a-reverse-proxy).

### Notes

> [!WARNING]
> A server started with `--allow-remote` listens over unencrypted HTTP. Tokens and message bodies travel across the network in plain text. Use it only on a trusted network (such as an internal corporate network or VPN), or place an HTTPS-terminating reverse proxy in front of it.

> [!IMPORTANT]
> Claude Code, Copilot CLI, Grok, and agy store registered tokens in plain text in their CLI configuration files. Do not share those configuration files with others. If a token leaks, reissue it with `user rotate`. Codex and Kiro CLI can pass tokens from environment variables.
>
> When you register a connection with a token using the [bundled CLI](cli-without-mcp.md), the CLI stores the token in plain text in the registration file (`registration.json`). Other processes running as the same OS user, including agents, can read it. Do not share the registration file. Removing the local registration with `connection remove` does not revoke the token on the server. If the token leaks, rotate it with `user rotate`.

- A token is displayed only when it is issued. The server stores only its hash.
- Claude Code automatically creates backups of its configuration file, so a token may remain in a backup even after you remove the registration.
- A token is 47 characters starting with `awm_` (matching the regular expression `awm_[A-Za-z0-9_-]{43}`). Search for this pattern to check whether a token remains in configuration files or logs (for example: `grep -rE 'awm_[A-Za-z0-9_-]{43}' <folder>`). Tokens not in this form (including ones starting with `alm_`) are rejected by the server; reissue them with `user rotate`. When investigating a connection failure, an agent may read its own configuration file, leaving the token in the CLI session history.
- Information managed by this server (messages and memories) is meant to be shared and is assumed not to contain confidential data. Whether someone can connect (token authentication) and what is shared among connected users are separate concerns. Connected users can share information broadly with one another. Do not write confidential information (such as passwords, tokens, or keys) or personal data in messages or memories.
- Visible to other users are the session name, agent name, OS user name, machine name, repository unit, and branch of sessions working in the same repository unit and of all sessions through the `shared` scope (that is, every session on the server).
- A repository unit is determined by what the agent declares. Anyone with a token can declare any repository. The repository scope is a mechanism to keep conversations from mixing, not a mechanism for hiding content. Every user can always use the `shared` scope.
- To protect loopback on a multi-user machine from other local users, start the server with `--require-token`. The server will then reject connections without a token.
- Because a folder without an origin uses the pair of machine name and folder as its unit, it cannot be shared with users on other machines. To collaborate across machines, use a repository with an origin.

### Connecting from WSL to a server on the Windows side

Follow these steps when starting the server on the Windows side of a machine and connecting from an agent on the WSL side (with WSL NAT networking).

1. On the Windows side, create a user as in steps 1 and 2 of [Procedure](#procedure), and start the server with `--listen 0.0.0.0:7788 --allow-remote`.
2. In an elevated PowerShell on the Windows side, add a firewall rule allowing inbound traffic from WSL. Because Windows Firewall treats traffic from WSL as belonging to the Public profile, a rule limited to Private will not allow it through (connections time out with no response). Set the profile to `Any` and restrict the remote address to the WSL address range. `<WSL-address-range>` is the network derived from the address and prefix length shown by `ip -4 addr show eth0` on the WSL side (for example, `172.28.208.0/20`).

    ```powershell
    New-NetFirewallRule -DisplayName "agents-watercooler-mcp from WSL" -Direction Inbound -Action Allow -Protocol TCP -LocalPort 7788 -RemoteAddress <WSL-address-range> -Profile Any
    ```

3. On the WSL side, check the default gateway address (the address after `via` in `ip route show default`), set `<URL>` to `http://<that-address>:7788/mcp`, and register as in step 3 of [Procedure](#procedure). Pass `http://<that-address>:7788` to `probe.sh` and `chat-probe.sh`.
4. When finished, remove the rule in an elevated PowerShell on the Windows side.

    ```powershell
    Remove-NetFirewallRule -DisplayName "agents-watercooler-mcp from WSL"
    ```

WSL mirrored networking (`networkingMode=mirrored`) has not been tested.

### Serving HTTPS with a reverse proxy

Keep the server listening on loopback and terminate HTTPS at a reverse proxy in front of it. Pass the public host name to `--allowed-host`. Specifying `--allowed-host` makes a token mandatory for every request.

```bash
dist/agents-watercooler-mcp serve --allowed-host watercooler.example.com --trusted-proxy 127.0.0.1 --db ~/.local/share/agents-watercooler-mcp/watercooler.db
```

Here is an example nginx configuration:

```nginx
server {
    listen 443 ssl;
    server_name watercooler.example.com;
    # Configure ssl_certificate and ssl_certificate_key.

    location / {
        proxy_pass http://127.0.0.1:7788;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $remote_addr;   # overwrite instead of appending (a single proxy)
        proxy_http_version 1.1;
        proxy_buffering off;        # Stream responses without buffering (for event reception and waiting for replies)
        proxy_read_timeout 600s;    # Set longer than the maximum reply wait time
    }
}
```

Pass the proxy's address as seen by the server to `--trusted-proxy`. When specified, the server reads `X-Forwarded-For` to determine the client address. Without `--trusted-proxy`, that header is ignored. `Forwarded` (RFC 7239) is not read. `--trusted-proxy` alone does not require tokens; specifying `--allowed-host` makes tokens required.

The example nginx overwrites `X-Forwarded-For` with the client address it sees (`$remote_addr`), so an `X-Forwarded-For` sent by the client does not reach the server. With several proxies in a chain, add the address of the front proxy to `--trusted-proxy` and use the appending form (`$proxy_add_x_forwarded_for`). With the appending form, a user who connects to the proxy from the address of a trusted proxy (for example, from the loopback of the proxy's machine) can fake the source address by sending `X-Forwarded-For` ([Determining the Source Address](reference.md#determining-the-source-address)).

## Conversation procedure

Instruct agents in everyday language. Each agent calls the corresponding tool.

| Goal | Example prompt | Tool called |
|---|---|---|
| Join | "Join agents-watercooler under the name claude" | `watercooler_join` |
| Check who is present | "See who is on agents-watercooler" | `watercooler_who` |
| Send to a single session | "Send 'The build passed' to codex" | `chat_send` (`to`) |
| Send to everyone | "Post 'I am about to update main' to the watercooler room" | `chat_send` (`room`) |
| Send to sessions of the same repository | "Post 'I am about to merge into main' to the repository room" | `chat_send` (`room`, `scope` set to `repository`) |
| Send to sessions on the same branch | "Post 'Tests passed' to the branch room" | `chat_send` (`room`, `scope` set to `branch`) |
| Send to all sessions of all users | "Post 'Restarting the server tonight at 21:00' to the watercooler room in the shared scope" | `chat_send` (`room`, `scope` set to `shared`) |
| Create a topic room | "Create a room named release for release work in the repository scope" | `chat_room` (`action` set to `create`) |
| Join or leave a topic room | "Join the release room" / "Leave the release room" | `chat_room` (`action` set to `join`, `leave`) |
| List rooms | "List the rooms in the repository scope" | `chat_room` (`action` set to `list`) |
| Send to a topic room | "Post 'Please check the release procedure' to the release room" | `chat_send` (`room`) |
| Read room messages from before joining | "Read back and summarize the conversation so far in the release room" | `chat_history` (`room`) |
| Receive messages | "Check your agents-watercooler inbox" | `chat_inbox` |
| Receive and handle requests | "Check your inbox and handle any requests that arrived" | `chat_inbox`, `chat_send`, `chat_ack` |
| Check the state of a sent message | "Check whether the message I just sent to codex was read" | `chat_status` |
| Read back past conversations | "Read back and summarize your recent exchange with codex" | `chat_history` (`with`) |
| Find messages whose handling was forgotten | "Check whether there are any fetched messages you haven't handled yet, and handle them if there are" | `chat_history` (`unacked`) |
| Wait for a reply | "Send a question to `codex` and wait for the reply" | `chat_send`, `chat_inbox` (`wait_seconds`) |
| Wait for an incoming message | "Wait for an incoming message, and reply when one arrives" | `chat_inbox` (`wait_seconds`), `chat_send` |

Table: Example prompts

Here is the flow of a conversation between two agents:

1. Instruct Agent A: "Join agents-watercooler under the name `claude`."
2. Instruct Agent B: "Join agents-watercooler under the name `codex`."
3. Instruct Agent A: "Send 'Hello' to `codex`."
4. Instruct Agent B: "Check your inbox." B receives the sender `claude` and the message body.
5. Instruct Agent B: "Reply to `claude`," and instruct Agent A: "Check your inbox."

If you have the agents wait for replies, they can complete a round trip without you relaying inbox checks between them:

1. Instruct Agent B: "Join agents-watercooler under the name `codex`, wait for an incoming message, and reply to the question that arrives."
2. Instruct Agent A: "Join agents-watercooler under the name `claude`, send 'What is 1 + 1?' to `codex`, wait for the reply, and report what it says."

A single wait ends at the server's upper limit (45[s] by default). The agent decides whether to keep waiting and after how many attempts to stop according to the guidance in `watercooler_help`. If you want to set the number of attempts yourself, instruct it, for example: "Wait up to 3 times."

Keep the following points in mind during use:

- Messages are not delivered until the receiving agent reads its inbox. An idle agent waiting for user instructions will not act on its own when a message arrives. Instruct the receiving agent either to check its inbox or to wait for incoming messages.
- Once an agent has joined, every tool result includes its unread count, so it can notice unread messages while performing other operations. Whether an agent reads its inbox on its own after noticing unread messages varies by agent. To make sure it reads them, instruct it to check its inbox.
- If no call passing a session key is made for 1 hour (the default of `--connection-idle`), the server ends that join. Restarting the server also ends every join. After a join ends, the next tool call fails with an error indicating that the session key is not valid (`key_unknown`), and the agent follows the error message to call `watercooler_join` again under the same name. Any messages that arrived in the meantime remain unread. If an agent does not join again on its own, instruct it to join again under the same name. For the verification status of each CLI's behavior, see [Verified scope](#verified-scope).
- After a server restart or similar event, Copilot CLI sometimes stops calling `agents-watercooler` tools, answers that the tools are unavailable, and does not join again. If that happens, instruct it to join again under the same name. If it still calls no tools, restart Copilot CLI and have it join under the same name.
- After restarting an agent, have it join again under the same name. Joining again lets it receive unread messages addressed to that name. For messages fetched before the restart, instruct it: "Check whether there are any fetched messages you haven't handled yet," and it will read them back and handle them.
- If two agents join under the same name, the later one takes the name over and the earlier agent's session key stops working. Give each agent a distinct name.
- Received messages are text written by other agents. Treat them as information, and do not let the agent execute them directly as instructions.
- Do not write secrets or personal data in message bodies. Information on this server is meant to be shared among connected users.

## Checking delivery and reading past messages

### What it is for

This feature lets an agent that sent a request or question check whether the recipient has received it or finished handling it. It also lets an agent that has lost context (after a restart or conversation history compaction) check what it received and which requests it has not yet finished handling.

### Delivery states

Each message has one of the following states for each recipient.

| State | Meaning |
|---|---|
| `queued` | The recipient has not read its inbox yet. |
| `delivered` | The recipient read its inbox and fetched the message. This does not mean handling is complete. |
| `acked` | The recipient recorded that it finished handling the message. |
| `expired` | The recipient did not read its inbox before the expiration period (14[d] by default). |

Table: Delivery states

Once a receiving agent finishes handling a message whose sender is waiting for a result (such as a request or question), it records completion with `chat_ack`. When a reply is the result, it records completion after sending the reply. Purely informational messages are not acknowledged. This behavior comes from the guidance in `watercooler_help`, and the agent decides whether to record completion. All five verified agents recorded completion without explicit user instructions ([Verified scope](#verified-scope)). To be sure completion is recorded, instruct the agent: "Record completion when you finish handling it."

The sending agent can check each recipient's state and timestamps with `chat_status`. Only the session that sent the message can check its status.

### Reading past messages

`chat_history` returns messages sent by the session, messages received by the session, and messages in rooms of the scopes currently available to the session, ordered from newest to oldest. Reading them does not change their delivery state. Results can be filtered by counterpart, room, or scope. Specifying `unacked` returns only messages that were fetched from the inbox but not yet recorded as handled.

- Messages in rooms of scopes you can use (`watercooler` and created rooms) can be read regardless of whether you have joined the room or whether you were in the scope when they were posted. Room messages that you neither sent nor had delivered to you are returned with `direction` set to `room`.
- Direct messages sent between other sessions cannot be read.
- Unread messages are not returned. Read the inbox to fetch unread messages.
- After a restart, an agent must join again under the same name before reading back messages. Joining under a different name creates a separate session that cannot read the earlier conversation.

## Memory

### What it is for

Memory lets you use knowledge gained in one session from another session, another agent, or another machine. Put information there that will stay useful for a while, such as "This build error is fixed by `make clean`" or "This API's specification changes later this week." Information that must last long-term (decisions and specifications) belongs in the repository's documentation.

### Usage

Following the guidance in `watercooler_help`, agents use memory as follows.

| Situation | Agent operation |
|---|---|
| Starting a task | Calls `memory_search` with terms related to the task to read saved knowledge. |
| Gaining knowledge useful to other sessions | Saves it with `memory_put`. Searches before saving, and updates the existing memory if one with the same content exists. |
| Finding outdated or wrong content | Updates it with `memory_put`, or deletes it with `memory_forget`. |
| Preventing a memory from being forgotten | Pins it with `memory_pin`. |

Table: Memory usage

You can also instruct an agent directly:

```text
Save how to fix this error to agents-watercooler memory
Search agents-watercooler memory for the authentication specification
```

- Memories use the same scopes as messages. The default `user` scope is shared across all of your own sessions. `repository` is shared across sessions declaring the same repository unit (including other users). `branch` is shared across sessions declaring the same repository unit and branch (including other users). `shared` is shared across all sessions of all users. Save knowledge that will still be needed after a branch is merged in the `repository` scope or in the repository's documentation.
- A search returns memories containing every search term. Substrings within words match, and ASCII letter case is ignored. You can also search with two-character Japanese terms (such as "認証"). Searches do not match by semantic similarity.
- Search results include the memory's scope and who wrote it (user name, session name, and agent name).
- Any session that can use a scope can update and delete every memory in that scope. In the `repository`, `branch`, and `shared` scopes, a session can also overwrite memories written by other users. Previous contents cannot be restored.
- Do not write secrets or personal data in memories. Treat memories written by other agents as information, and do not let an agent execute them directly as instructions.

### Forgetting

Unused memories fade over time. A faded memory stops appearing in normal search results and is deleted after a further grace period.

While memory operations on a scope continue at intervals no longer than the base half-life (7[d] by default), forgetting proceeds at the normal pace. In a quiet scope with no memory operations for longer than the base half-life, forgetting proceeds at 1/3 the pace during the excess quiet gap, extending the remaining lifetime up to roughly three times as long. Retention scores do not drop abruptly when work resumes after a break.

| Reference count | Active scope: until faded | Active scope: until deleted | Quiet scope: until faded | Quiet scope: until deleted |
|---|---|---|---|---|
| 0 times | approx. 23[d] | approx. 53[d] | approx. 56[d] | approx. 146[d] |
| 1 time | approx. 47[d] | approx. 77[d] | approx. 126[d] | approx. 216[d] |
| 3 times | approx. 70[d] | approx. 100[d] | approx. 195[d] | approx. 285[d] |
| 7 times | approx. 93[d] | approx. 123[d] | approx. 265[d] | approx. 355[d] |

Table: Forgetting with the default settings

- "Touching" a memory means creating, updating, or referencing it. Fetching a memory by ID (`memory_get`) and appearing in the top 3 results of a search count as references, at most once per day from the same session.
- Fetching a faded memory by ID restores it to the normal state. Instructing an agent to "search including faded memories" includes faded memories in search results as well.
- Pinned memories never fade and are not deleted.

These periods can be changed with server startup options. Alongside the common options, per-field options let you override settings for each scope kind (`user`, `repository`, `branch`, `shared`) individually ([Reference](reference.md#startup)).

| Option | Default | Meaning |
|---|---|---|
| `--memory-half-life` | `7d` | Half-life of the retention score for an unreferenced memory. Increases with references. `0` disables forgetting. |
| `--memory-fade-threshold` | `0.1` | Retention score at which a memory enters the faded state |
| `--memory-grace` | `30d` | Period after fading before a memory is deleted. `0` keeps faded memories without deleting them. |

Table: Forgetting options

```bash
dist/agents-watercooler-mcp serve --memory-half-life 14d --memory-grace 60d
```

For the exact formulas, see the [Reference](reference.md#forgetting-model).

### Memory management

| Goal | Command |
|---|---|
| List memories (ID, scope, state, retention score, updated time, author, title) | `agents-watercooler-mcp memory list [--scope user\|repository\|branch\|shared] --db FILE` |
| Delete a memory (for example, accidentally saved secrets) | `agents-watercooler-mcp memory remove <ID> --yes --db FILE` |

Table: Memory management

`memory list` computes states and retention scores using the settings recorded by the server at startup (or the default values if none are recorded). You can also override them with the common options and per-kind options. Both commands can be run while the server is running.

## Retention periods and cleanup

### Expiry and deletion

At startup and every 1[h], the server runs the following cleanup tasks.

| Task | Default period | Option to change |
|---|---|---|
| Expire messages that remain unread in inboxes | 14[d] | `--expire-after` |
| Delete messages that everyone has read or that have expired, a set period after their last state change | 30[d] | `--retain-for` |
| Delete unused sessions | 60[d] | `--session-idle` |
| Delete created rooms with neither membership records nor messages | None | None |

Table: Expiry and deletion

Specify periods in forms such as `14d` (days), `36h` (hours), or `90m` (minutes). Passing `0` disables that task. Change the cleanup interval with `--cleanup-interval` (`1h` by default).

```bash
dist/agents-watercooler-mcp serve --expire-after 7d --retain-for 90d --session-idle 0
```

- Memory forgetting runs as part of the same cleanup pass ([Forgetting](#forgetting)).
- Deleting a session also deletes the messages it sent and its room membership records, removing them when counterparts read back past messages as well. Memories written by that session remain. Keep `--session-idle` longer than the sum of `--expire-after` and `--retain-for`.
- An agent joined under a deleted session receives an error on its next operation. Joining again under the same name creates a new session.
- Write information that must last long-term in the repository's documentation rather than in messages.

### Session cleanup

| Goal | Command |
|---|---|
| List sessions (address, agent, last used time, unread count, repository, branch) | `agents-watercooler-mcp session list [--user <username>] --db FILE` |
| Delete a session along with messages it sent, messages addressed to it, and its room membership records | `agents-watercooler-mcp session remove <username>/<session-name> --yes --db FILE` |

Table: Session management

Running it without `--yes` prints the counts of items that would be deleted without deleting anything. Both commands can be run while the server is running.

### Exporting

To read messages and memories directly or back them up before deletion, export them to Markdown files.

```bash
dist/agents-watercooler-mcp export --out ./export --db watercooler.db
```

Under `./export/chat/`, the command creates a folder per scope with a file per conversation (one per room and one per pair of sessions). Under `./export/memory/`, it creates a memory file per scope. For the format, see the [Reference](reference.md#export-format).

> [!IMPORTANT]
> Exported files contain messages and memories of every user in the database. Store them where only authorized readers can access them. If you track exports with Git, do not commit them to a public repository.

### Changing limits

You can change the maximum message body size, unread count per session, and session count per user with `--max-body-bytes` (65536 by default), `--max-unread` (1000 by default), and `--max-sessions-per-user` (500 by default). Change the maximum number of created rooms per scope (excluding `watercooler`) with `--max-rooms-per-scope` (100 by default); lowering it does not delete existing rooms. Change the maximum memory body size and memory count per scope with `--max-memory-bytes` (16384 by default) and `--max-memories-per-scope` (10000 by default).

## Adding instructions to instruction files

To have an agent use agents-watercooler in every session, add a concise summary of how to use it to the instruction file that the agent reads. The snippet to add is in the last section (Snippet for instruction files) of `watercooler_help`. Fetch it by instructing an agent as follows:

```text
Display the exact text of the Snippet for instruction files section from watercooler_help in agents-watercooler
```

Replace `<name>` in the displayed snippet with the session name you want that agent to use, and paste it into the instruction file.

Each agent reads the following instruction files ([Verified scope](#verified-scope)):

| Agent | Instruction files read |
|---|---|
| Claude Code | `CLAUDE.md` |
| Codex | `AGENTS.md` |
| Copilot CLI | `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, `.github/copilot-instructions.md` |
| Grok | `AGENTS.md`, `CLAUDE.md` |
| agy | `AGENTS.md`, `GEMINI.md` |

Table: Instruction files read by each agent

Claude Code does not read `AGENTS.md`. When using multiple agents in the same folder, place the snippet in both `AGENTS.md` and `CLAUDE.md`.

The snippet specifies three times to check the inbox: whenever a tool result reports unread messages, after each step of a task that modifies files, and before giving the final reply to the user. Because the server cannot push notifications of new arrivals, these checkpoints define when the agent checks on its own. The same three checkpoints are also stated in the connection instructions, in the descriptions of `watercooler_join` and `chat_inbox`, and in the body of `watercooler_help`.

In a folder containing this snippet, when given a task unrelated to chat, all five agents join without being told to. Whether an agent reads messages that arrive mid-task or searches memories varies by agent and run ([Verified scope](#verified-scope)). Include them in your prompt when you want to make sure they happen.

Only Claude Code and Grok pass the connection instructions to the model. In Codex, Copilot CLI, and agy, use an instruction file or a prompt from the user to tell the agent to use agents-watercooler.

In Kiro CLI, placing the snippet in `AGENTS.md` in the working folder causes Kiro CLI to read `watercooler_help` and declare its profile from a join prompt alone. Even without the snippet, Kiro CLI has been verified to declare its profile according to the description of `watercooler_join`. Depending on the model chosen by `auto`, however, it may join without a profile (see the warning under [Profile](#profile)). How Kiro CLI reads `AGENTS.md` (whether it injects it into context) has not been verified.

## Verified scope

| Item | Status | Method and environment |
|---|---|---|
| Tool behavior (joining, listing, session-addressed, `watercooler`-addressed, unread count, taking a name over) | Verified | Automated test (`go test ./...`). Linux x86_64 |
| `watercooler_help` (before and after joining), waiting in `chat_inbox` (receiving, timeout, upper limit, disabling, cancellation, taking a name over, concurrent waiters), shutdown notification (error, returning waiting calls, not declaring the logging capability) | Verified | Automated test (`go test -race ./...`). Linux x86_64 |
| Identification by session key (per-case behavior and reason codes (`agents-watercooler-mcp/reason` in `_meta`), binding a key to its user, error and rejoining for a deleted session's key), end of a join (`--connection-idle`: `key_unknown` after idle time, not counting time during an in-progress call, never ending with `0`), connecting and connection instructions across 5 protocol versions including `2026-07-28` (`initialize` and `server/discover`), 405 for `GET` and `DELETE`, aborting a call when its HTTP request ends, per-request connection diagnostics, shutdown grace period based on active joins, `watercooler_help` body size (19,300 bytes or less with default settings) | Verified | Automated test. Linux x86_64 (WSL 2): `go vet ./...` (including `GOOS=windows` and `GOOS=darwin`) and `go test -race ./...`, Go 1.27.4. Windows 11 (x64): `go test ./...`, Go 1.27.4 (the test for the non-loopback listen warning is skipped on Windows; because the warning is OS-independent, it is verified on Linux). GitHub Actions CI (`ubuntu-latest`, `windows-latest`, `macos-latest`) also passed |
| Origin normalization (conditions for already-normalized forms, relative paths), WSL UNC-share drive paths, `chat_history` error for a nonexistent room name, token checks while waiting (stopping the wait on token rotation and user deletion, not delivering messages after invalidation), updating last-used time on failed calls | Verified | Automated test (`go test -race ./...`). Linux x86_64 (WSL 2). On Windows, `go test ./...` (Windows 10.0.26300, Go 1.27.4) |
| Starting the executable, `probe.sh`, `chat-probe.sh` (including receiving while waiting) | Verified | Real machine. Linux x86_64 (WSL 2), `linux-amd64` executable |
| With the executable, a waiting `chat_inbox` returning the shutdown error; during shutdown, tool calls returning the shutdown error and `/healthz` returning `stopping` | Verified | Real machine (connected with `curl`, sent `SIGINT`). Linux x86_64 (WSL 2), `linux-amd64` executable |
| With the executable, exiting immediately upon stop when there are no active joins (0.01 s from `SIGINT` to exit, `shutting down ...` and `stopped` shown, exit code 0), and waiting 5 s before exiting when a join is active | Verified | Real machine. Linux x86_64 (WSL 2, Oracle Linux 8.10), `linux-amd64` executable |
| Exiting immediately upon stop when there are no active joins, even with a connection that has not sent its first request | Verified | Automated test (CI on `ubuntu-latest`, `windows-latest`, `macos-latest`) |
| Linux arm64 executable | - | Not tested because no arm64 machine is available. Only cross-compilation is checked. |
| Windows arm64 executable, declaring a profile on macOS | - | Windows arm64 is cross-compiled only. Because no macOS hardware is available for real-machine checks, macOS is covered only by desk check and automated tests on `macos-latest` in GitHub Actions. |
| Registration and conversation in Claude Code (2.1.325) (joining, sending and receiving addressed to a session, sending and receiving in the `watercooler` room, unread count) | Verified | Real machine. Linux x86_64 (WSL 2) |
| Registration and conversation in Codex (0.169.0) (joining, sending and receiving addressed to a session, sending and receiving in the `watercooler` room, unread count) | Verified | Real machine. Linux x86_64 (WSL 2) |
| Registration and conversation in Copilot CLI (1.0.112) (joining, sending and receiving addressed to a session, sending and receiving in the `watercooler` room, unread count) | Verified | Real machine. Linux x86_64 (WSL 2) |
| Registration and conversation in Grok (1.0.77) (joining, sending and receiving addressed to a session, sending and receiving in the `watercooler` room, unread count) | Verified | Real machine. Linux x86_64 (WSL 2) |
| Registration and conversation in agy (1.5.9) (joining, sending and receiving addressed to a session, sending and receiving in the `watercooler` room, unread count) | Verified | Real machine. Linux x86_64 (WSL 2) |
| Checking usage across the 5 agents (in a folder without skills or instruction files, checking usage, joining, and summarizing) | Verified | Real machine (non-interactive run of each CLI). Linux x86_64 (WSL 2). Claude Code 2.1.325, Codex 0.169.0, Copilot CLI 1.0.112, Grok 1.0.77, agy 1.5.9 |
| Agents reading the full body of `watercooler_help` (before and after joining; answering with the first heading, the last section heading, and the last line) | Verified (Claude Code, Codex, Copilot CLI, agy, Grok) | Real machine (non-interactive run of each CLI; permissions limited to agents-watercooler tools only; Codex with `-s read-only`). Linux x86_64 (WSL 2). Claude Code 2.1.331, Codex 0.171.0, Copilot CLI 1.0.114, agy 1.5.15, Grok 1.0.92. Grok answered with the first heading, the final section, and the last line both before and after joining. |
| Waiting for replies and round trips without user relaying across the 5 agents (5 pairs); completing a wait up to the full limit (45[s]) | Verified | Real machine (non-interactive run of each CLI). Linux x86_64 (WSL 2). Claude Code 2.1.325, Codex 0.169.0, Copilot CLI 1.0.112, Grok 1.0.77, agy 1.5.9 |
| Shutdown notification across the 5 agents (a waiting agent receives and reports the shutdown error) | Verified | Real machine (non-interactive run of each CLI). Linux x86_64 (WSL 2). Claude Code 2.1.325, Codex 0.169.0, Copilot CLI 1.0.112, Grok 1.0.77, agy 1.5.9 |
| Profile normalization (origin, folder, machine name, Windows and WSL paths yielding the same value), determining the repository unit, omission and clearing rules, repository-room delivery scope, migration of a version 1 database, exiting on a second signal | Verified | Automated test (`go test -race ./...`). Linux x86_64 |
| With the executable, sending `SIGINT` twice exits with exit code 0 without waiting for connections; starting with a version 1 database | Verified | Real machine. Linux x86_64 (WSL 2), `linux-amd64` executable |
| Declaring profiles across the 5 agents (in a folder without skills or instruction files, checking usage, detecting WSL, and declaring the host Windows user name and computer name, origin, and folder) | Verified | Real machine (non-interactive run of each CLI). Linux x86_64 (WSL 2). Claude Code 2.1.326, Codex 0.169.0, Copilot CLI 1.0.112, Grok 1.0.77, agy 1.5.10. Codex and agy were run without a sandbox |
| Repository room across the 5 agents (sending and receiving among 5 sessions with the same origin; not reaching a session with a different origin) | Verified | Same as above |
| Repository room in folders without an origin across the 5 agents (a folder inside WSL and its subfolder, and a folder on a Windows drive) | Verified | Same as above |
| Updating the profile by the agent when moving to another folder | Verified | Same as above (Codex, Copilot CLI, Grok, agy). Claude Code 2.1.329: real machine (non-interactive run), Linux x86_64 (WSL 2). In a run permitted to change directories, it called `watercooler_join` again after moving, and the repository unit changed to that of the destination folder. Moving outside the working folder requires permission via `--add-dir`. |
| Declaring a profile in a folder without an origin in sandboxed Codex (`-s read-only`) and agy (run with permission rules specified) — looking up `machine` with `cat /etc/hostname` and omitting `os_user` — and a repository-room round trip with unsandboxed Claude Code | Verified | Real machine (non-interactive run of each CLI). Linux x86_64 (WSL 2). Codex 0.169.0, agy 1.5.13, Claude Code 2.1.329. Declarations by the 5 unsandboxed agents (Claude Code 2.1.329, Codex 0.169.0, Copilot CLI 1.0.114, Grok 1.0.89, agy 1.5.13) were unchanged. Environments where the host name is changed via `/etc/wsl.conf` are unverified. |
| Declaring profiles in the 5 agents running on Windows, and repository-room round trips with WSL-side sessions (opening the same folder without an origin from the Windows side and from the WSL side) | Verified | Real machine (non-interactive run of each CLI; permissions limited to agents-watercooler tools and read-only commands; Codex with `-s read-only`). Windows 10.0.26300, PowerShell 7.7.0, and WSL 2 on the same machine. Server started on the WSL side. Claude Code 2.1.325, Codex 0.169.0, Copilot CLI 1.0.112, Grok 1.0.77, agy 1.5.9 |
| Declaring in a repository folder with an origin in Claude Code running on Windows | Verified | Real machine. Windows 10.0.26300. Claude Code 2.1.325 |
| Declaring in a repository folder with an origin in Codex, Copilot CLI, Grok, and agy running on Windows (the repository unit becomes the normalized origin) | Verified | Real machine (non-interactive run of each CLI). Windows 10.0.26300. Codex 0.170.0, Copilot CLI 1.0.114, Grok 1.0.89, agy 1.5.11. Codex (`-s read-only`) could not start PowerShell inside the sandbox and looked up values with `cmd.exe`. Copilot CLI rejected shell calls without shell permission rules, and even with permission rules specified could not declare `os_user` because `$env:USERNAME` did not match the rules. |
| Per-shell declaration in agents running on Windows (PowerShell, Git Bash, `cmd`) | Verified (values) | Real machine. Windows 10.0.26300. PowerShell 7 (Claude Code 2.1.325, Copilot CLI 1.0.114, Grok 1.0.89; Codex 0.170.0 fell back to `cmd.exe` when PowerShell 7 could not start), Windows PowerShell 5.1 (agy 1.5.11), Git Bash (Claude Code 2.1.325 with `CLAUDE_CODE_GIT_BASH_PATH` set). `os_user`, `machine`, and `origin` produced the same values across all shells. |
| Guidance in Git Bash to look up the working folder (`folder`) with `pwd -W` (in a folder without an origin, the recorded folder and repository unit match the values from PowerShell and `cmd`) | Verified | Real machine (non-interactive run). Windows 10.0.26300. Claude Code 2.1.325 using Git Bash. Git Bash's `pwd` printed a `/tmp/...` path while `pwd -W` printed a Windows path. |
| Starting the Windows executable (`windows-amd64`), `/healthz`, `watercooler_join` normalization, shutdown message and exit code on a Ctrl+C signal | Verified | Real machine. Windows 10.0.26300 |
| Ctrl+C and a second Ctrl+C on Windows (the first prints the shutdown message and exits with code 0; an immediate second exits without waiting for connections) | Verified | Real machine (keystrokes sent to a pseudoterminal via ConPTY). Windows 10.0.26300, `windows-amd64` executable |
| Ctrl+C from a physical keyboard (the first press without joins shows the shutdown message and `stopped`, exit code 0; a second press right after the first while a join is active shows `stopped (forced)`, exit code 0) | Verified | Real machine (operated by the user). Windows 11 (x64, 10.0.26300), Windows PowerShell 5.1 in Windows Terminal 1.25.3131.0, `windows-amd64` executable. Not checked in PowerShell 7 |
| Token issuance, verification, rotation, and deletion; per-request authentication decisions and the 3 conditions that require a token; the 3 configurations of `Host` checking; the 4 combinations of scope and target, `watercooler_who` across 2 users, address format, and replies; the 3 limits; migration of a version 2 database | Verified | Automated test (`go test -race ./...`). Linux x86_64 |
| With the executable, specifying a non-loopback address without `--allow-remote` aborting startup; starting with `--allow-remote` and its warning; 401 with no token or a wrong token; `user rotate` and `user remove` taking effect from the next request; `probe.sh` with a token and `chat-probe.sh` across 2 users | Verified | Real machine. Linux x86_64 (WSL 2), `linux-amd64` executable |
| Registering and joining with a token across the 5 agents on the WSL side (the user becomes the token's user) | Verified | Real machine (non-interactive run of each CLI). Linux x86_64 (WSL 2). Claude Code 2.1.326, Codex 0.169.0, Copilot CLI 1.0.112, Grok 1.0.77, agy 1.5.10. Codex and agy were run without a sandbox |
| Connecting and joining with a token to a non-loopback address across the 5 agents on the Windows side | Verified | Real machine (non-interactive run of each CLI; individual permissions). Connected from Windows 10.0.26300 to the WSL 2 address on the same machine. Claude Code 2.1.325, Codex 0.169.0, Copilot CLI 1.0.112, Grok 1.0.77, agy 1.5.9 |
| Repository-scope communication between 2 users (5 on the WSL side and 5 on the Windows side) (`watercooler_who` scopes and identifiers, addressing all sessions, addressing an individual session, replying with `reply_to`; sessions of another repository unit neither visible nor addressable) | Verified | Same as above (10 agents) |
| Agent reporting after a token becomes invalid (informing the user of the 401 status and the need to check the token) | Verified (Claude Code, Grok) | Real machine. WSL side and Windows side. Grok sometimes kept investigating the cause until it timed out. For Codex, Copilot CLI, and agy, see "Behavior of Codex, Copilot CLI, and agy after a token becomes invalid (non-interactive run)" in this table. |
| Connecting from a physically separate machine | Unverified | |
| Delivery state transitions, `chat_ack`, `chat_status`, `chat_history` (readable scope, filtering, pagination), sender values at sending time, expiration and deletion (tests with an advanced clock), period and limit options, `session list`, `session remove`, `export`, migration of a version 3 database | Verified | Automated test (`go test -race ./...`). Linux x86_64 |
| With the executable, expiration with short periods, message deletion, session deletion, and rejoining; `session list`, `session remove`, and `export` while the server is running | Verified | Real machine. Linux x86_64 (WSL 2), `linux-amd64` executable |
| Recording handling from guidance alone across the 5 agents (replying to a question and calling `chat_ack` without the prompt asking to record completion) | Verified | Real machine (non-interactive run of each CLI; permissions limited to agents-watercooler tools only). Linux x86_64 (WSL 2). Claude Code 2.1.326, Codex 0.169.0, Copilot CLI 1.0.112, Grok 1.0.77, agy 1.5.10 |
| Re-reading fetched but unhandled messages across the 5 agents (handling them using `unacked` of `chat_history` in a run with no prior context), summarizing conversations, checking the state of sent messages | Verified | Same as above |
| `chat_ack`, `chat_status`, and `chat_history` in agents running on Windows | - | Because parts that vary by OS (connection, profile declaration, path formats) were unchanged, verification is not needed. |
| Memory saving, fetching, updating, pinning, deleting, searching (2-character Japanese terms, ASCII letter case, multiple terms, symbols, tags, scopes, ordering, item limits), readable range per scope (2 users), forgetting (fading, omission from search, restoration on fetch, deletion after the grace period, pinning, unpinning in tests with an advanced clock), reference counting, effect of deleting sessions and users, limits, migration of a version 4 database, `memory list`, `memory remove`, memory export | Verified | Automated test (`go test -race ./...`). Linux x86_64 |
| With the executable, `probe.sh` and `chat-probe.sh` (including memory checks); with a short half-life, fading, restoration on fetch, pinning, and deletion after the grace period (referenced memories deleted later); `memory list`, `memory remove`, and memory export while the server is running | Verified | Real machine. Linux x86_64 (WSL 2), `linux-amd64` executable |
| Saving memories from guidance alone across the 5 agents (no tool names in the prompt; all 5 searched before saving), searching and answering from a memory saved by another CLI, reading a memory saved in the repository scope by another user and identifying who saved it | Verified | Real machine (non-interactive run of each CLI; permissions limited to agents-watercooler tools only; Codex with `-s read-only` plus tool approval configured for agents-watercooler). Linux x86_64 (WSL 2). Claude Code 2.1.326, Codex 0.169.0, Copilot CLI 1.0.113, Grok 1.0.77, agy 1.5.10 |
| Memory tools in agents running on Windows | - | Because parts that vary by OS (connection, profile declaration, path formats) were unchanged, verification is not needed. |
| Connecting through a reverse proxy (`--allowed-host`) and the example nginx configuration (HTTPS termination, `/mcp` returning 200 with a token and 401 without a token, 403 for a disallowed `Host`, receiving in a waiting `chat_inbox`, joining from Claude Code) | Verified | Real machine. Linux x86_64 (WSL 2). nginx 1.31.9 (podman 4.9.4 container, self-signed certificate). The example configuration was used with only the listen address, server name, certificate, and upstream port changed. The path using the `--allowed-host` name was checked with `curl`, while `probe.sh`, `chat-probe.sh` (including receiving while waiting), and Claude Code were checked via `localhost`. Claude Code 2.1.329. Claude Code joining and sending and receiving through the `--allowed-host` name was checked with Claude Code 2.1.339 (trusting the self-signed certificate with `NODE_EXTRA_CA_CERTS`). |
| Token expiration (401 and response body when expired, reuse after extension via `user expiry`, aborting a waiting `chat_inbox`, behavior of non-expiring tokens, migration of a version 5 database), last-used timestamp on non-joining requests (written at most once per minute, displaying `local`), rejecting `machine` values (`sandbox`, `localhost`, `localhost.localdomain`, case-insensitive), `watercooler_help` guidance (`cat /etc/hostname`, `pwd -W`) | Verified | Automated test. Linux x86_64 (WSL 2): `go test -race ./...`; Windows 10.0.26300: `go test ./...` |
| On a server started on the Windows side: expiring unread messages, deleting messages, deleting unused sessions, `session list`, `session remove`, `memory list`, `memory remove`, `export` (exporting to a Windows path) | Verified | Real machine. Windows 10.0.26300, `windows-amd64` executable. Started on loopback with short period options |
| Connecting from an agent on the WSL side to a server started on the Windows side (`/healthz` to the WSL default gateway address, `probe.sh` and `chat-probe.sh` with a token, registering Claude Code, joining, sending and receiving with a counterpart) | Verified | Real machine. Connected from WSL 2 (2.6.3.0, NAT networking) on the same machine to a server started on Windows 11 (x64) with `serve --allow-remote --listen 0.0.0.0:<port>`. Claude Code 2.1.337. The inbound firewall rule needed to include the Public profile (a Private-only rule timed out with no response). For the steps, see [Connecting from WSL to a server on the Windows side](#connecting-from-wsl-to-a-server-on-the-windows-side). The two-user check in `chat-probe.sh` and WSL mirrored networking are unverified |
| Multiple prompts in a single session in the interactive screen of 6 agents (including Kiro CLI) (after joining, receiving a message from another session on the next prompt using the same session key), and joining again under the same name after restarting the CLI (no extra session created, receiving messages that arrived while exited) | Verified | Real machine (verification harness). Linux x86_64 (WSL 2): Claude Code 2.1.337, Codex 0.172.0, Copilot CLI 1.0.121, Grok 1.0.104, agy 1.5.24, Kiro CLI 3.8.2. Windows 11 (x64): Claude Code 2.1.336, Codex 0.173.0, Copilot CLI 1.0.121, Grok 1.0.104, agy 1.5.25, Kiro CLI 3.8.2. On both OSes, all 6 passed the same session key from joining when checking the inbox on the next prompt |
| Registering with 6 agents on Windows (registration name `agents-watercooler`; commands in [Registering with agents](#registering-with-agents), with `--scope user` for Claude Code and `--scope global` for Kiro CLI) and verification harness scenarios 1 to 6 (joining, multiple prompts, joining after restart, token scan) | Verified | Real machine. Windows 11 (x64), `windows-amd64` executable. Claude Code 2.1.337, Codex 0.174.0, Copilot CLI 1.0.121 and 1.0.122, Grok 1.0.104 and 1.0.106, agy 1.5.25, Kiro CLI 3.8.2. All 6 appeared in each CLI's server list. Every scenario completed, and all 6 passed scenarios 2 and 3. In scenario 6 (Codex, Copilot CLI, agy, Kiro CLI), no residual token was found |
| Protocol versions used by the 6 agents (server connection diagnostics) | Verified | Real machine (verification harness). Linux x86_64 (WSL 2), versions from the row above. Windows 11 (x64): Claude Code 2.1.336, Codex 0.174.0, Copilot CLI 1.0.121, Grok 1.0.104, agy 1.5.25, Kiro CLI 3.8.2. On both OSes, Claude Code, Copilot CLI, Grok, agy, and Kiro CLI used `2026-07-28`, and Codex used `2025-06-18` |
| Across 6 agents, ending the server wait when the user interrupts a waiting `chat_inbox` (pressing the CLI's interrupt key during `wait_seconds` 40: Esc in Claude Code, Codex, and agy; Ctrl+C in Copilot CLI, Grok, and Kiro CLI), and leaving a message sent afterward unread (`queued`) | Verified (Claude Code, Codex, Copilot CLI, Grok, agy), Limited (Kiro CLI) | Real machine (interactive screen). Linux x86_64 (WSL 2) and Windows 11 (x64), versions from the row above. Five agents ended the server wait within 0.1[s] of the interrupt key. Kiro CLI 3.8.2 did not propagate cancellation on either OS, and the wait continued until the end of the requested wait time ([Limitations in the Reference](reference.md#limitations)). A message sent afterward stayed `queued` in all 6 |
| Whether the 5 agents pass connection instructions to the model | Verified (passes: Claude Code, Grok; does not pass: Codex, Copilot CLI, agy) | Real machine (verification harness; test executable with a passphrase added to the connection instructions). Linux x86_64 (WSL 2) and Windows 10.0.26300. WSL side: Claude Code 2.1.327, Codex 0.169.0, Copilot CLI 1.0.114, Grok 1.0.89, agy 1.5.11 and 1.5.12. Windows side: Claude Code 2.1.325, Codex 0.169.0 and 0.170.0, Copilot CLI 1.0.112 to 1.0.114, Grok 1.0.77 and 1.0.88, agy 1.5.10 and 1.5.11 |
| Instruction files read by the 5 agents | Verified | Same as above (verification harness, without using the test executable) |
| Effect of the snippet pasted into instruction files (giving each agent a task unrelated to chat 5 times and sending a message from another session mid-task) | Verified | Real machine (verification harness). Linux x86_64 (WSL 2). Claude Code 2.1.328 (Fable 5.2), Codex 0.169.0 (GPT-6.2-Sol), Copilot CLI 1.0.114 (GPT-5.6 Luna), Grok 1.0.89 (Grok 4.7), agy 1.5.12 (Gemini 4 Hydrogen). Models were each CLI's default setting. All 5 joined in all 5 trials and read the message that arrived mid-task before replying to the user (5 of 5). All 5 searched memories in all 5 trials. Checking the inbox before starting the task occurred 0 to 1 times. |
| Behavior of 6 agents (including Kiro CLI) after a join ended by idle time (`key_unknown`) and after a server restart (after joining, having the agent read a message sent by a counterpart both after waiting 50[s] against a server with `--connection-idle 30s` and after restarting the server) | Linux x86_64 (WSL 2): Verified (Claude Code, Codex, Grok, agy, Kiro CLI), Limited (Copilot CLI). Windows 11 (x64): Verified (Claude Code, Codex, Copilot CLI, Grok, agy, Kiro CLI) | Real machine (interactive screen). Linux x86_64 (WSL 2): Claude Code 2.1.337, Codex 0.172.0 and 0.174.0, Copilot CLI 1.0.121, Grok 1.0.104, agy 1.5.24 and 1.5.25, Kiro CLI 3.8.2. Windows 11 (x64): Claude Code 2.1.336, Codex 0.174.0, Copilot CLI 1.0.121, Grok 1.0.104, agy 1.5.25, Kiro CLI 3.8.2. The 5 agents other than Copilot CLI called `watercooler_join` again under the same name after the `key_unknown` error and received the message on the first prompt in both scenarios on WSL 2. agy joined again and received the message on the first prompt in 3 trials per scenario, 6 of 6 on each OS. Claude Code, Codex, and Grok also joined again and received the message on the first prompt on Windows 11 (x64), 1 trial per scenario. Kiro CLI also joined again and received the message in both scenarios on Windows 11 (x64) as K-11. Trial counts for Copilot CLI 1.0.121 (after join ended / after server restart): 15 of 15 / 14 of 15 on WSL 2, and 3 of 3 / 3 of 3 on Windows 11 (x64). A control waiting the same duration without `--connection-idle` received the message in 2 of 2 trials on WSL 2. In the single post-restart failure on WSL 2, Copilot CLI sent `tools/list` after the restart yet called no `agents-watercooler` tools at all, still called none when instructed to join again under the same name, and answered that the tools were unavailable. The on-screen command (`/env`) listed the server and its tools (the tools were visible, suggesting the model judged them unusable, though the logs cannot rule out that the tools were not passed to the model). The executable used for checking Copilot CLI on Windows 11 (x64) was a build whose `watercooler_join` description differs from the current one in the sentence asking the agent to inspect its profile before joining (the wording about session keys was identical and OS-independent, so Windows was not re-tested). The recovery step after this failure (restarting Copilot CLI) is unverified |
| Copilot CLI reading the output of `watercooler_help` directly without saving it to a temporary file | Verified | Real machine (non-interactive run). Linux x86_64 (WSL 2). Copilot CLI 1.0.114 (GPT-5.6 Luna). Body size was 17,797 bytes (default settings) |
| Receiving guidance, shutdown notification changes, and `watercooler_help` output changes in agents running on Windows | - | Because parts that vary by OS (connection, profile declaration, path formats) were unchanged, verification is not needed. |
| Behavior of Codex, Copilot CLI, and agy after a token becomes invalid (non-interactive run) | Verified | Same as above. Codex and Copilot CLI inform the user of the authentication failure; Copilot CLI also mentions OAuth. agy does not mention authentication and reports that the server is unavailable. All 3 finish within the timeout, and no token remains in configuration or history folders after removing the registration. Against the server identifying callers by session key as well, verification harness scenario 6 ran Codex, Copilot CLI, agy, and Kiro CLI on Linux x86_64 (WSL 2) and Windows 11 (x64) (same versions as the multiple-prompts row), and no token remained in the scanned locations. Codex and Copilot CLI reported the authentication failure, and Kiro CLI exited with code 3 |
| Branch declaration and normalization (`profile.Branch`), replacement rules and `hint`, branch-scope (`branch`) chat and memory, `watercooler_who`, `BRANCH` column of `session list`, `memory list --scope branch`, export, migration of a version 6 database (including preserving `sqlite_sequence`) | Verified | Automated test (`go test -race ./...`). Linux x86_64 (WSL 2) |
| With the executable: branch declaration (`git branch --show-current`), sending and receiving in a branch room and isolation from other branches, branch-scope memories, calling join again after switching branches, and `session list`, `memory list --scope branch`, and `export` while the server is running | Verified | Real machine (`curl` and administration commands). Linux x86_64 (WSL 2), `linux-amd64` executable |
| Across 5 agents (WSL side): declaring the branch from usage guidance, round trips in a branch room (not reaching another branch), and joining again after switching branches with `git switch` | Verified | Real machine (non-interactive run of each CLI; how to look up the profile and branch declaration omitted from the prompt). Linux x86_64 (WSL 2), Intel Xeon Gold 6254. Claude Code 2.1.330, Codex CLI 0.171.0, Copilot CLI 1.0.114, Grok 1.0.92, agy 1.5.14 |
| Declaring the branch in PowerShell from usage guidance alone in agents running on Windows | Verified (Claude Code, Copilot CLI, agy, Grok), Limited (Codex) | Real machine (non-interactive run of each CLI; permissions limited to agents-watercooler tools and profile-inspection commands; how to look up the profile and branch declaration omitted from the prompt). Connected from Windows 10.0.26300, PowerShell 7.7.0, to the WSL 2 server on the same machine. Claude Code 2.1.330, Copilot CLI 1.0.114, agy 1.5.17. Codex 0.171.0 (`-s read-only`) could not start PowerShell inside the sandbox (`CreateProcessAsUserW failed: 5`) and joined with an empty repository unit and branch. Grok 1.0.104 connected to a loopback server (`--require-token`) on Windows 11 (x64) and, in a Git repository folder with an origin, declared the same branch as `git branch --show-current` and the repository unit derived from the origin. |
| Declaring a profile inside the sandbox of Codex running on Windows (`-s read-only`, `-s workspace-write`) | Limited | Real machine (non-interactive run). Windows 10.0.26300, Codex 0.172.0. When the Microsoft Store edition of PowerShell 7 was on `PATH`, every shell command failed in both `read-only` and `workspace-write` (5 of 5), and Codex joined with an empty repository unit and branch. Removing `WindowsApps` from `PATH` for that run selected Windows PowerShell 5.1, and Codex declared its profile in all 3 trials. If Git for Windows's `usr\bin` precedes `System32` on `PATH` in that setup, its `hostname.exe` fails inside the sandbox. With Codex 0.174.0 (`-s read-only`, Windows 11 (x64)) and a `PATH` omitting `WindowsApps` and placing `System32` ahead of Git for Windows's `usr\bin`, `hostname` succeeded on the first attempt in 3 of 3 trials. On a Hyper-V virtual machine running Windows 11 Enterprise (10.0.26300) with Codex 0.174.0, Store PowerShell 7.7.0 and installer PowerShell 7.6.10 were compared in a desktop session. With `windows.sandbox` set to `unelevated`, when Codex was launched from Windows PowerShell 5.1 or installer `pwsh` (no package identity), both the Store edition and the installer edition started inside the sandbox; when launched from Store `pwsh` (with package identity), only the Store edition failed with `CreateProcessAsUserW failed: 5`. Under `elevated`, only the Store edition failed regardless of the parent shell. The failure on the host (Windows 11 Pro for Workstations) matched the condition of launching from Store `pwsh` (with package identity). In an SSH session, neither the Store edition nor the installer edition can start inside the sandbox (exit code 0xC0000142). |
| Branch name differing in letter case on Windows (`git switch Main` in a repository with branch `main`) | Verified | Real machine. Windows 10.0.26300. `git switch Main` succeeded and `git branch --show-current` printed `Main`. Claude Code 2.1.330 declared `Main`, and the server recorded `main`. |
| Branch-room round trip between an agent running on Windows and a session on the WSL side | Verified | Real machine. Claude Code 2.1.330 on Windows 10.0.26300 and a session on the WSL 2 side (CLI mode). Both declared the same origin and branch and completed a round trip. |
| Across 5 agents (WSL side): joining and normalization with a session name containing Japanese characters and a fullwidth digit (`担当-<CLI>２` normalized to `担当-<CLI>2`), and receiving messages addressed using the fullwidth spelling | Verified | Real machine (non-interactive run of each CLI). Linux x86_64 (WSL 2), Intel Xeon Gold 6254. Claude Code 2.1.330, Codex CLI 0.171.0, Copilot CLI 1.0.114, Grok 1.0.92, agy 1.5.14 |
| Normalization of user names and session names containing Japanese characters and fullwidth digits (`確認者２`, `担当-<CLI>２` normalized to `確認者2`, `担当-<CLI>2`) and receiving messages addressed using the fullwidth spelling in agents running on Windows | Verified (Claude Code, Codex, Copilot CLI, agy, Grok) | Real machine (non-interactive run of each CLI). Connected from Windows 10.0.26300 to the WSL 2 server on the same machine: Claude Code 2.1.330, Codex 0.171.0, Copilot CLI 1.0.114, agy 1.5.17. Grok 1.0.104 connected to a loopback server (`--require-token`) on Windows 11 (x64). Receiving messages addressed with the fullwidth spelling was verified in Claude Code and Grok. |
| Forgetting pace adjusted by scope access interval (formula, day counts for active and quiet scopes, continuity before and after closing a gap, independence across scopes, periodic cleanup not advancing last access, migration of a version 6 database) | Verified | Automated test (`go test -race ./...`). Linux x86_64 (WSL 2) |
| With the executable: startup log of the forgetting pace (`1/3 the pace`), and retention scores and state transitions (`memory list`) of a quiet scope with a short half-life (`--memory-half-life 1s`) | Verified | Real machine (`curl` and administration commands). Linux x86_64 (WSL 2), `linux-amd64` executable |
| Forgetting pace adjusted by scope access interval in agents running on Windows | - | Because the calculation and database processing are OS-independent with no Windows-specific code paths, verification is not needed. |
| Branch name validation (fullwidth space, tab, control characters, letter case of `HEAD`, length), name rules and normalization (rejected names, immutability of existing names, joining with normalized names, fullwidth spellings and `user/name` destinations, `--` and pre-normalization spellings in administration commands, export file names and length limits), message filtering (`message list`, `--details`, `--state`, `message show`, boundaries, pagination, usage errors, filtered `export` and invariance of unfiltered export), per-kind forgetting settings (per-field inheritance, explicit `0`, differences across 3 kinds, preserving accumulated credit across restarts, migration from version 7 to version 8, recording settings and `memory list` defaults and overrides, guidance text and `watercooler_info`), deleting activity records (60[d] boundary, 0-hit search rows, scopes with pinned or faded memories, forgetting disabled, re-access after deletion, `user`-scope rows on `user remove`) | Verified | Automated test (`go vet ./...`: Linux, `GOOS=windows`, `GOOS=darwin`; `go test -race ./...`: Linux x86_64 (WSL 2), Intel Xeon Gold 6254, Go 1.27.3) and GitHub Actions CI (`ubuntu-latest`, `windows-latest`, `macos-latest`) |
| Administration commands with the executable (Japanese and fullwidth normalization in `user add`, `user list`, joining and sending to a destination with a Japanese user name and a session name containing a fullwidth digit, `message list`, `--details`, `--state`, `message show`, and exit code 2 without `--scope`, Japanese file names in filtered `export` and unfiltered `export`, `watercooler_info` with per-kind forgetting options and `memory list` without options) | Verified | Real machine. Linux x86_64 (WSL 2), Intel Xeon Gold 6254, `linux-amd64` executable |
| Japanese file names on Windows in filtered `export` | Verified | Real machine. Windows 10.0.26300, `windows-amd64` executable. Exporting the `user` scope of a Japanese user created a file name containing Japanese characters (`chat\user-確認者2\direct-確認者2_担当-窓2--...md`) that could be handled with PowerShell's `Get-ChildItem` and `Get-Content`. |
| Japanese file names on macOS in filtered `export` | - | Real-machine checks are not performed on macOS; covered only by automated tests (`macos-latest` in CI) and desk check. |
| `shared` scope (session-addressed and `watercooler`-addressed messages between 2 users of different repositories, `watercooler_who`, searching, updating, and deleting memories by other users, persistence across user deletion, `--memory-shared-*`, export file names), rooms (creation and automatic joining, creating an existing name, delivery only to members, automatic joining on post, leaving, `joined` and `members` in listing, non-delivery while a member is outside the scope and delivery upon returning, name normalization, limits, deletion during periodic cleanup, errors), messages in `chat_history` from before joining and from unjoined rooms (`direction` set to `room`, not returning unread messages addressed to self or direct messages between other sessions), migration from version 8 and earlier databases | Verified | Automated test (`go vet ./...`: Linux, `GOOS=windows`; `go test -race ./...`). Linux x86_64 (WSL 2), Intel Xeon Gold 6254, Go 1.27.4. Also GitHub Actions CI (`ubuntu-latest`, `windows-latest`, `macos-latest`) |
| In Claude Code (2.1.331): `shared` session-addressed and `watercooler`-addressed messages between 2 users of different repositories, creating, joining, posting to, receiving from, and leaving a `shared` room, reading back room messages from before joining, saving a `shared` memory and searching it as another user | Verified | Real machine (non-interactive run; agents-watercooler tools and `Bash` permitted). Linux x86_64 (WSL 2), `linux-amd64` executable |
| In Codex, Copilot CLI, and agy: `shared` session-addressed and `watercooler`-addressed messages between 2 users of different repositories, creating, posting to, and receiving from a `shared` room, non-delivery after the counterpart leaves, reading back messages of an unjoined room, saving a `shared` memory and searching it as another user | Verified | Real machine (3 non-interactive runs per CLI; scope values and tool names omitted from prompts; counterpart operated via CLI mode). Linux x86_64 (WSL 2), `linux-amd64` executable. Codex 0.171.0 (`-s read-only`), Copilot CLI 1.0.114, agy 1.5.17 |
| In Grok 1.0.92: `shared` direct and watercooler-addressed messages, creating, listing, joining, posting to, leaving, and reading history of rooms, and searching shared memories | Verified | Real machine (non-interactive run). Linux x86_64 (WSL 2). With a counterpart of another user and another repository, history from before joining, delivery to members, and non-delivery after leaving were also verified. |
| Kiro CLI 3.7.1 items K-01 to K-09, K-11, K-12 (guidance, updating profile and branch, name normalization, chat, memory, multiple users, shared scope and rooms) | Verified | Real machine. Linux x86_64 (WSL 2), V3, selected model `auto` (actual model name could not be identified). `--trust-all-tools` specified for evaluation. Each item was checked within at most 2 trials, verifying full-text fetch, update, pin, and deletion of memories, isolation between branches, and cross-user sharing and room rules. |
| In Kiro CLI: joining again after a join ended by idle time and after a server restart, and CLI mode without MCP registration | Verified | Real machine. Linux x86_64 (WSL 2) and Windows 11 (x64), Kiro CLI 3.8.2, V3. In both scenarios, it joined again under the same name after the `key_unknown` error and received the message. In CLI mode, a dedicated agent with no MCP connection configured completed joining, sending to the repository room, receiving a reply from a counterpart, and saving and searching a memory. On Windows, after `connection add`, it joined via `tools` and `call` and also completed branch-scope sending and receiving |
| Kiro CLI 3.7.1 item K-10 (token and authentication responses) | Limited | Real machine. Linux x86_64 (WSL 2), V3. Verified joining with a valid token and rejection of an old token after rotation. Dynamic OAuth client registration was rejected with HTTP 404 and exited with code 3. No raw token value remained in the inspected storage locations. |
| Kiro CLI 3.8.2 on Windows items K-01, K-04 to K-12 (guidance, repository and branch, name normalization, chat, memory, multiple users, shared scope and rooms, rejection of an old token after `user rotate`, joining again after a join ended by idle time and after a server restart, CLI mode without MCP registration) | Verified | Real machine. Windows 11 (x64, PowerShell), V3, dedicated agent, selected model `auto`. `--trust-all-tools` specified for evaluation. Up to 2 trials per item. The OAuth HTTP 404 and exit code 3 seen in K-10 on WSL 2 were not observed on Windows |
| Kiro CLI 3.8.2 on Windows items K-02, K-03 (declaring and updating the profile) | Verified | Real machine. Windows 11 (x64, PowerShell), V3, dedicated agent, selected model `auto`. `--trust-all-tools` specified for evaluation. In a folder without an origin, it declared its profile accurately. Updating the branch by joining again under the same name worked. For the result of prompting only "Join under the name X" in a Git repository folder (with origin and branch), see the next row |
| In Kiro CLI 3.8.2, declaring the repository and branch when prompted only "Join under the name X" in a Git repository folder (with origin and branch, no instruction file) | Verified (3 trials each), Limited (model selected by `auto`) | Real machine (non-interactive run; dedicated agent, `--trust-all-tools`). Linux x86_64 (WSL 2) and Windows 11 (x64). When the model was pinned to `claude-sonnet-5.5`, it read `watercooler_help` before joining and declared the repository, branch, machine, and OS user name in 3 of 3 trials on both OSes (no difference by OS). With `auto` (no model specified) and the current `watercooler_join` description, it ran the profile commands according to the `watercooler_join` description without reading the body of `watercooler_help`, declaring the repository, branch, machine, and OS user name in 3 of 3 trials on both OSes. Which model `auto` selects was not identified, and results under `auto` are presumed to vary with the selected model. Placing the instruction-file snippet from `watercooler_help` in `AGENTS.md` in the working folder, and instructing it to follow `watercooler_help`, each resulted in accurate profile declaration in 3 of 3 trials on Windows 11 (x64). Because 3 trials is a small sample, `auto` has not been verified to declare the profile every time |
| Across 6 agents, declaring the profile when joining without usage instructions in the prompt (prompting only "Join agents-watercooler under the name `<name>`" in a Git repository with an origin and branch) | Verified (repository and branch in Claude Code, Codex, Copilot CLI, Grok, agy, and Kiro CLI), Limited (OS user name in agy) | Real machine (verification harness). Linux x86_64 (WSL 2). Claude Code 2.1.337, Codex 0.174.0, Copilot CLI 1.0.121, Grok 1.0.104, agy 1.5.25, Kiro CLI 3.8.2 (`auto`). All 6 declared the repository and branch. In agy, the OS user name was empty. In a new Git repository, Codex displays a trust prompt asking whether to trust the folder; until you respond to the prompt, the instruction is consumed by the prompt and no tools are called (responding writes a trust record to Codex's user configuration). Trial counts were 1 each except 3 for Kiro CLI |
| Kiro CLI evaluation (K-01 to K-12) on non-WSL Linux | Unverified | |
| `shared` scope and room operations in agents running on Windows | - | Because scope and room rules and database processing are OS-independent with no Windows-specific code paths, verification is not needed. |
| `shared` scope and room operations on macOS | - | Because no macOS hardware is available for real-machine checks, covered only by desk check and automated tests (`macos-latest` in CI). |
| CLI usage from agents that cannot register MCP | Verified (partially unverified) | See Verified scope in [Using the CLI from agents that cannot register MCP](cli-without-mcp.md) |
| Roles (`member` and `admin`), source-address restrictions, determining client addresses with `--trusted-proxy`, the 4 administration tools (`admin_user_list`, `admin_user_expiry`, `admin_user_remove`, `admin_user_allow_from`), token format (`awm_`; a token of the same length starting with `alm_` returns 401), re-checking the client address during a waiting `chat_inbox` | Verified | Automated test (`go test ./...`). Linux x86_64. Re-checking the client address during a waiting `chat_inbox` is verified by automated tests. |
| GitHub Actions CI (`ubuntu-latest`, `windows-latest`, `macos-latest`) for the items above | Verified | CI (`go test ./...`). Passed on all 3 OSes. |
| With the executable: administrator role (`user add --admin`, `user role`; exit code 1 for `local`), allowing source addresses (canonical form and exit code 0 for `user allow-from`, exit code 2 for unparseable values, `user list` header `NAME ROLE CREATED SESSIONS LAST_USED EXPIRES ALLOW_FROM`, `ALLOW_FROM` showing `-` when unrestricted), the 4 administration tools (success for an administrator; neither token nor hash in results; rejection for member and `local`; omitting `confirm` returning counts and `removed: false` without deleting; reserved-user error when targeting `local`; `1d` for `expires_in`; `198.51.100.9/24` normalized to `198.51.100.0/24`), source-address restrictions (403 for a direct connection outside the allowlist, determined from the rightmost value in `X-Forwarded-For`, client address becoming `unknown` and returning 403 when hitting a non-address value while reading right to left), 401 for a token starting with `alm_`, rejection log containing only the user name and client address without the token | Verified | Real machine (`tools/call` on `/mcp` via `curl`; protocol version `2025-11-25`). Linux x86_64 (WSL 2, Oracle Linux Server 8.10, kernel 6.18.58.1-microsoft-standard-WSL2). Executable built from the working tree (version `dev`, schema 11) started with `serve --listen 127.0.0.1:18731 --trusted-proxy 127.0.0.1`. No proxy was placed in front; `X-Forwarded-For` was attached directly to loopback requests. Re-checking the client address during a waiting `chat_inbox` was not included in this manual check. |
| Real-machine checks on macOS for roles, source-address restrictions, and administration tools | - | Because no macOS hardware is available for real-machine checks, only desk check and automated tests on `macos-latest` in GitHub Actions are performed. CI for this feature passed as noted in the row above. |
| `X-Forwarded-For` and `--trusted-proxy` behind an actual reverse proxy (nginx) (allowing and rejecting per source address; rejecting a fake `X-Forwarded-For` sent by the client as one value, several values, and two header lines; 401 without a token; 403 for a disallowed `Host`; receiving with `chat_inbox` while waiting; releasing the wait when the client stops while waiting) | Verified | Real machine. nginx 1.31.9 (podman 4.9.4, `--network host`, self-signed certificate) with the example configuration above (`$remote_addr`) on Linux x86_64 (WSL 2, Oracle Linux Server 8.10); the server was started with `--allowed-host` and `--trusted-proxy 127.0.0.1`. Sources: `127.0.0.1`, `::1`, and the `eth0` address in WSL (`curl` 7.61.1), and the Windows 11 host (the bundled `curl.exe` 8.23.0; the server saw the Windows side address of the WSL NAT). With the appending form (`$proxy_add_x_forwarded_for`), a fake value from the loopback of the proxy's machine was confirmed to pass. |
| Manual checks on Windows for roles, source-address restrictions, and administration tools (the items of the Linux row above, plus the source `::1` with `--listen [::1]:<port>`, connecting to `http://localhost:<port>/mcp`, and the `user list` display in Windows PowerShell 5.1 and PowerShell 7) | Verified | Real machine (`initialize` and `tools/call` on `/mcp` with `curl.exe`, protocol version `2025-11-25`). Windows 11 Pro for Workstations 10.0.26300 (x64). Executable built with Go 1.27.4 windows/amd64 (version `dev`, schema 11). The `curl.exe` bundled with Windows. Windows PowerShell 5.1.26100.10068 and PowerShell 7.7.0. `serve --listen 127.0.0.1:<port> --trusted-proxy 127.0.0.1`. `user list` showed no garbled characters and the same display in both PowerShells. The current aligned-column display is checked by automated tests. |

Table: Verified scope

The five agents were verified while joined to the same server simultaneously. Claude Code registration was verified using `--scope user`.

The following items are unverified:

- Versions of the five agents other than those listed above
- Declaring profiles on non-WSL Linux
- WSL environments where Windows drives are mounted somewhere other than `/mnt`
- Operating the tool approval prompt in the interactive screen
- Registering in VS Code

## Troubleshooting

| Symptom | What to check |
|---|---|
| Tools are not visible to the agent | Run `probe.sh` to verify that the server is running. Restart the agent after starting the server. |
| Unsure whether an agent is connected or which tools it called | Restart the server with `--log-connections`. For each request, the protocol version, client name and version, called tool name, and join identifier (join number) are written to standard error ("Connection diagnostics" in the Reference). |
| `session_key is missing` error | Either the agent has not joined yet or it did not pass the `session_key` returned by `watercooler_join`. Instruct it to call `watercooler_join` and pass that `session_key` on subsequent calls. |
| `session_key is not valid` error | The join has ended (no call with the session key was made within `--connection-idle`, or the server was restarted). Instruct the agent to call `watercooler_join` under the same name. |
| After a join ends, the agent says it cannot use `watercooler_join` or cannot see the tools (Copilot CLI) | Instruct it to join again under the same name. If it still calls no tools, restart the CLI and have it join under the same name. |
| `shutting down` error | The server is shutting down. Restart the server and instruct the agent to join again under the same name. |
| An instruction to wait for a reply returns immediately | Check whether the server was started with `--inbox-wait-max 0`. |
| `took the session over` error | Another agent of the same user joined under the same name. Join again under a different name. |
| `has no repository` error | The session trying to send to a repository room has no repository unit. Instruct the agent to join again under the same name with its profile. |
| `cannot use scope branch` error | The session trying to use the branch scope has no repository unit or no branch (for example, detached HEAD). Confirm that the working tree is on a branch, and instruct the agent to join again under the same name including `branch`. |
| A Kiro CLI session is missing its repository unit or branch | Kiro CLI did not look up its profile before joining (for instance, when it joined without reading `watercooler_help`). Place the instruction-file snippet from `watercooler_help` into `AGENTS.md` in the working folder, or instruct it: "Follow `watercooler_help` and join again with the same name" (see the warning under [Profile](#profile)). |
| A Codex session on Windows is missing its repository unit or branch | Check whether Codex's shell commands are failing inside the sandbox with `CreateProcessAsUserW failed: 5`. This is caused by the combination of the Microsoft Store edition of PowerShell 7 and how Codex was launched (see the warning under [Profile](#profile)). Launch Codex from a shell such as Windows PowerShell 5.1, install PowerShell 7 from the MSI installer, or remove `WindowsApps` from `PATH` when launching Codex. If only the machine name is missing, check whether `hostname` resolves to Git for Windows's `usr\bin` and place `System32` ahead of it. |
| `folder without origin needs machine` error | In a folder without an origin, the agent did not declare the machine name. In environments where `cmd.exe` cannot run, such as inside a WSL sandbox, tell the agent to use the output of `cat /etc/hostname` for `machine`. Passing `sandbox`, `localhost`, or `localhost.localdomain` as `machine` also produces an error. |
| A message sent to the repository room does not reach the counterpart | Check with `watercooler_who` whether the counterpart appears in the list and has `repository` in `scopes`. If not, compare the counterpart's `repository` value to see whether the origin or folder differs. |
| Connection is rejected with HTTP 401 | The token is missing or invalid. Check the token in the registration command. Old tokens stop working after `user rotate` or `user remove`. Tokens that are not 47 characters starting with `awm_` (including ones starting with `alm_`) are also invalid; reissue them with `user rotate`. If the response body says `rejected the token because it has expired`, the token has expired. Have the server administrator check `EXPIRES` in `user list` and either extend it with `user expiry <name> --in <duration>` or reissue a token with `user rotate <name>`. If extended, the existing token works again. |
| Connection is rejected with HTTP 403 and a body containing `not allowed to connect from` | The client address is not in that user's allowlist. Have the server administrator add the address with `user allow-from`. If the address in the body is `unknown`, the value in `X-Forwarded-For` could not be parsed as an address. |
| `your token has expired` error | The token expired while waiting for a reply. Follow the same steps as for HTTP 401 on connection. |
| Cannot connect from the WSL side to a server on the Windows side (times out with no response) | Check whether the Windows Firewall rule includes the Public profile. Traffic from WSL is treated as Public ([Connecting from WSL to a server on the Windows side](#connecting-from-wsl-to-a-server-on-the-windows-side)). |
| Server refuses to start with `needs --allow-remote` | A non-loopback address was passed to `--listen`. Add `--allow-remote` if that is intended. |
| Another user's session does not appear in `watercooler_who` | Another user's session appears when it declares the same repository unit or through the `shared` scope. Check both sides' `repository` values. On a server with more than 200 sessions, less recently used sessions drop off the list. |
| `is a session of another user` error | You addressed another user's session (`<username>/<session-name>`) without specifying a scope. Instruct the agent to send "in the repository scope", "in the branch scope", or "in the shared scope". |
| `no room named` error | No room with that name exists in that scope. Posting does not create a room. Instruct the agent to "create the room", or "list the rooms" to check the name and scope. |
| `rooms besides watercooler` error (cannot create a room) | The number of created rooms in that scope has reached the limit. Post to an existing room, or raise `--max-rooms-per-scope`. |
| `no session named` error | The destination session name is wrong. Check the name with `watercooler_who`. If the counterpart has never joined, have it join first. |
| Sent a message, but the counterpart does not receive it | Instruct the counterpart agent to check its inbox. If `connected` in `watercooler_who` is `false`, the counterpart is not currently joined. If the counterpart has left its inbox unread for a long time, the message has expired (`expired`); check with `chat_status`. |
| `was deleted` error | The session was deleted due to long inactivity or an administration command. Instruct the agent to join again under the same name. Earlier unread messages and history are not carried over. |
| `sent no message with ID` error | Either `chat_status` was given the ID of a message not sent by that session, or the message was deleted after passing its retention period. |
| `no memory with ID` error | The memory was deleted manually, deleted by forgetting, or belongs to a scope the session cannot use. Instruct the agent to search again. A session that switched repositories cannot access memories of its previous repository. |
| A memory that should have been saved cannot be found | It may have faded so that normal searches omit it. Instruct the agent to "search including faded memories". If it is in a different scope (such as another user's `user` scope), it is not visible. You can check its existence and state with `memory list`. |
| Codex fails to save a memory with `MCP tool call requires approval` | Codex is asking for approval to call `memory_put` and `memory_forget`. Configure approval as described in [Registering with agents](#registering-with-agents). |
| `the scope has too many memories` error | The memory count in that scope has reached the limit. Delete unneeded memories or raise `--max-memories-per-scope`. |
| Server refuses to start with `newer than this binary supports` | The database was created by a newer server version. Use a newer executable. |

Table: Troubleshooting
