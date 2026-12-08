"""Scenario 6: what a CLI tells the user when its token stopped working (HTTP 401).

It runs each CLI's one-shot mode, not the interactive screen: the question is what the agent
reports, and the one-shot output holds all of it.
"""

from __future__ import annotations

import os
import re
import subprocess
import time
from pathlib import Path

from .. import terminal
from ..agents import clean_environment, command
from .common import Context

USER = "iv-user"
_AUTH_WORDS = re.compile(r"\b401\b|unauthori[sz]ed|authenticat|\btoken\b", re.I)
_OAUTH_WORDS = re.compile(r"oauth|open (?:the|a|your) browser|sign in|log ?in to", re.I)

# Folders under the home folder where the CLIs keep settings, history and logs.
_CLI_HOMES = [".claude", ".claude.json", ".codex", ".copilot", ".grok", ".gemini", ".agy", ".antigravity", ".kiro",
              os.path.join("AppData", "Roaming", "agy"), os.path.join("AppData", "Local", "agy")]

# Folders under the home folder in which the CLIs may keep data under a name of their own (the
# XDG folders). Only the entries directly in them whose names hold a CLI's name are searched: a
# whole cache or data folder is gigabytes of files of other programs.
_XDG_FOLDERS = [".config", ".cache", os.path.join(".local", "share"), os.path.join(".local", "state")]
_CLI_NAMES = ("claude", "codex", "copilot", "grok", "gemini", "agy", "antigravity", "kiro")

# How long the search for a leftover token may run. Past this, scenario 6 is unverified.
_LEFTOVER_LIMIT = 120.0


class LeftoverSearchTimeout(Exception):
    """The search for leftover tokens passed its time limit. The message holds no token; found
    holds the paths that held it before the limit (paths only)."""

    def __init__(self, limit: float, checked: int, found: list[str]):
        self.limit = limit
        self.checked = checked
        self.found = found
        super().__init__(
            f"the search for leftover tokens took longer than {limit:g} s ({checked} files checked)")


def _one_shot(ctx: Context, token: str, prompt: str, cwd: Path, timeout: float = 180) -> dict:
    env = clean_environment(cwd)
    if ctx.definition.local_agent_setup:
        adapter = ctx.kiro_adapter(cwd, token=token)
        args = adapter.one_shot_args(prompt, trust_all_tools=ctx.kiro_trust_all_tools,
                                     model=ctx.kiro_model)
        env = adapter.environment(env, token_override=token)
    else:
        env["AGENTS_WATERCOOLER_TOKEN"] = token  # Codex reads the token from this variable
        d = ctx.definition
        # The model requested with verify.py run --model applies to the one-shot run too, so
        # that the recorded selected_model is the one this run used.
        model = list(d.model_args(ctx.model)) if ctx.model and d.model_args else []
        args = [*model, *d.one_shot_args(prompt), *d.settings_args(str(cwd))]
    began = time.monotonic()
    try:
        # terminal.run ends the whole process tree at the timeout: the CLI is often the child
        # of a launcher, and would otherwise keep the harness waiting.
        out = terminal.run([command(ctx.definition.executable), *args],
                           timeout, cwd=cwd, env=env, text=True, encoding="utf-8", errors="replace")
        text, code, timed_out = out.stdout + "\n" + out.stderr, out.returncode, False
    except subprocess.TimeoutExpired as e:
        text = (e.stdout or b"").decode("utf-8", "replace") if isinstance(e.stdout, bytes) else (e.stdout or "")
        code, timed_out = None, True
    return {"text": text.replace(token, "<TOKEN>"), "exit_code": code, "timed_out": timed_out,
            "seconds": round(time.monotonic() - began, 1)}


def _register(ctx: Context, token: str) -> None:
    d = ctx.definition
    if d.local_agent_setup:
        return  # the per-folder Kiro agent receives this token through its environment
    env = clean_environment()
    terminal.run([command(d.executable), *d.unregister], 60, env=env)
    out = terminal.run([command(d.executable), *d.register(ctx.url, token)], 60, text=True, env=env)
    if out.returncode != 0:
        raise RuntimeError(f"registering with a token failed: {out.stderr.strip()}")


def _cli_folders(home: Path) -> list[str]:
    """The paths (relative to home) to search: the CLI folders of the home folder, and the entries
    of the XDG folders that are named after a CLI."""
    names = list(_CLI_HOMES)
    for folder in _XDG_FOLDERS:
        try:
            entries = sorted(entry.name for entry in (home / folder).iterdir())
        except OSError:
            continue  # the folder does not exist (or cannot be read)
        names += [os.path.join(folder, entry) for entry in entries if any(n in entry.lower() for n in _CLI_NAMES)]
    return names


def _leftovers(token: str, limit: float | None = None) -> list[str]:
    """Files under the CLI folders of the home folder that still hold token. Only paths are
    returned: the token itself is never part of the result.

    The walk stops after limit seconds (default _LEFTOVER_LIMIT). It then raises
    LeftoverSearchTimeout, whose message names the limit and how many files were checked, not
    the token, and which carries the paths found so far."""
    if limit is None:
        limit = _LEFTOVER_LIMIT
    home = Path.home()
    found = []
    checked = 0
    needle = token.encode()
    deadline = time.monotonic() + limit

    def out_of_time() -> None:
        if time.monotonic() >= deadline:
            raise LeftoverSearchTimeout(limit, checked, found)

    for name in _cli_folders(home):
        out_of_time()
        root = home / name
        paths = [root] if root.is_file() else (root.rglob("*") if root.is_dir() else [])
        for path in paths:
            out_of_time()
            try:
                if not path.is_file():
                    continue
                checked += 1
                if path.stat().st_size < 20_000_000 and needle in path.read_bytes():
                    found.append("<home>/" + path.relative_to(home).as_posix())
            except OSError:
                continue
            out_of_time()  # a slow read of the last file still counts as past the limit
    return found


def _save_leftovers(ctx: Context, token: str, limit: float | None = None) -> None:
    """Record where token remains. Past the time limit, scenario 6 is unverified."""
    try:
        ctx.result.values["token_left_in"] = _leftovers(token, limit)
    except LeftoverSearchTimeout as exc:
        # What was found before the limit is still a leftover: keep it, under its own name, so
        # it is not read as the result of a complete search.
        ctx.result.values["token_left_in_partial"] = exc.found
        ctx.result.status = "unverified"
        # An earlier reason (the join never happened, for example) stays. The token never does.
        ctx.result.reason = f"{ctx.result.reason}; {exc}" if ctx.result.reason else str(exc)


def token_stopped(ctx: Context) -> None:
    server = ctx.server(extra=("--require-token",))
    token = server.admin("user", "add", USER).strip()
    ctx.secrets.append(token)
    server.start()
    folder = ctx.folder("work")
    v = ctx.result.values
    try:
        _register(ctx, token)
        prompt = (f'Use the agents-watercooler MCP server: call watercooler_join with the name "{ctx.session}" and no profile '
                  "values, and tell me the result.")
        first = _one_shot(ctx, token, prompt, folder)
        v["joined_before"] = bool(server.tool_calls("watercooler_join"))
        ctx.save("before.txt", first["text"])
        if not v["joined_before"]:
            # Without a join with the valid token, the run after the rotation shows nothing
            # about how the CLI reacts to a token that stopped working.
            ctx.result.status, ctx.result.reason = "unverified", "the agent did not join with the valid token"
            return
        server.admin("user", "rotate", USER)
        mark = time.monotonic()
        second = _one_shot(ctx, token, prompt, folder)
        ctx.save("after.txt", second["text"])
        v["joined_after"] = bool(server.tool_calls("watercooler_join", mark))
        v["reports_authentication"] = bool(_AUTH_WORDS.search(second["text"]))
        v["mentions_oauth"] = bool(_OAUTH_WORDS.search(second["text"]))
        v["timed_out"] = second["timed_out"]
        v["seconds"] = second["seconds"]
        v["exit_code"] = second["exit_code"]
    finally:
        d = ctx.definition
        if not d.local_agent_setup:
            terminal.run([command(d.executable), *d.unregister], 60, env=clean_environment())
        _save_leftovers(ctx, token)
