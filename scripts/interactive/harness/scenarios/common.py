"""What every scenario uses: the run context, instructions, and judging replies."""

from __future__ import annotations

import os
import platform
import subprocess
import threading
import time
from dataclasses import dataclass, field
from pathlib import Path
from typing import Any

from .. import screen, terminal
from ..agents import Agent, Definition, Reply, clean_environment, command
from ..kiro import KiroAdapter
from ..report import Result
from ..server import Server


@dataclass
class Context:
    """One scenario for one CLI."""

    definition: Definition
    base: Path  # the check folder of this run
    binary: str  # the agents-watercooler-mcp executable
    listen: str
    result: Result
    test_binary: str = ""  # executable built with a passphrase in its instructions (scenario 4)
    test_passphrase: str = ""
    kiro_model: str = ""
    # Model for Definition.model_args on the interactive screen. Empty keeps the CLI's own
    # default. Kiro CLI does not use this: its model stays in kiro_model.
    model: str = ""
    kiro_trust_all_tools: bool = False
    secrets: list[str] = field(default_factory=list)  # tokens that must not reach the result files
    _servers: list[Server] = field(default_factory=list)
    _agents: list[Agent] = field(default_factory=list)
    _kiro_adapters: dict[Path, KiroAdapter] = field(default_factory=dict)
    _kiro_config: dict[Path, tuple[bool, bool, tuple[str, ...], bool]] = field(default_factory=dict)

    @property
    def session(self) -> str:
        return f"iv-{self.definition.name}"

    @property
    def url(self) -> str:
        return f"http://{self.listen}/mcp"

    def folder(self, name: str) -> Path:
        path = self.base / self.result.scenario / self.definition.name / name
        path.mkdir(parents=True, exist_ok=True)
        return path

    def server(self, name: str = "server", binary: str = "", extra: tuple[str, ...] = ()) -> Server:
        folder = self.folder(name)
        s = Server(binary or self.binary, db=str(folder / "watercooler.db"), listen=self.listen, extra=extra,
                   log_path=str(folder / "server.log"))
        self._servers.append(s)
        return s

    def agent(self, cwd: Path, *, token: str = "", use_mcp: bool = True,
              shell_permissions: tuple[str, ...] = (), allow_hostname: bool = False) -> Agent:
        adapter = (self.kiro_adapter(cwd, token=token, use_mcp=use_mcp,
                                     shell_permissions=shell_permissions,
                                     allow_hostname=allow_hostname)
                   if self.definition.local_agent_setup else None)
        a = Agent(self.definition, str(cwd), adapter=adapter, model=self.model or self.kiro_model,
                  trust_all_tools=self.kiro_trust_all_tools)
        self._agents.append(a)
        return a

    def kiro_adapter(self, cwd: Path, *, token: str = "", use_mcp: bool = True,
                     shell_permissions: tuple[str, ...] = (), allow_hostname: bool = False) -> KiroAdapter:
        """Prepare or reuse the dedicated Kiro agent for one working folder."""
        if not self.definition.local_agent_setup:
            raise RuntimeError("this CLI does not use a local agent configuration")
        root = cwd.resolve()
        config = (use_mcp, bool(token), tuple(shell_permissions), allow_hostname)
        if root in self._kiro_adapters:
            if self._kiro_config[root] != config:
                raise RuntimeError("Kiro setup for a working folder cannot change during a scenario")
            return self._kiro_adapters[root]
        adapter = KiroAdapter(root, server_url=self.url if use_mcp else "", token=token,
                              use_mcp=use_mcp, shell_permissions=shell_permissions,
                              allow_hostname=allow_hostname)
        adapter.prepare()
        self._kiro_adapters[root] = adapter
        self._kiro_config[root] = config
        return adapter

    def kiro_once(self, cwd: Path, prompt: str, *, token: str = "", use_mcp: bool = True,
                  shell_permissions: tuple[str, ...] = (), allow_hostname: bool = False,
                  extra_env: dict[str, str] | None = None, timeout: float = 180) -> subprocess.CompletedProcess:
        """Run one isolated Kiro V3 instruction and return its output and exit code."""
        adapter = self.kiro_adapter(cwd, token=token, use_mcp=use_mcp,
                                    shell_permissions=shell_permissions, allow_hostname=allow_hostname)
        env = adapter.environment(clean_environment(cwd), token_override=token or None)
        env.update(extra_env or {})
        return terminal.run([command(self.definition.executable), *adapter.one_shot_args(
            prompt, model=self.kiro_model, trust_all_tools=self.kiro_trust_all_tools)],
            timeout, cwd=cwd, env=env, text=True, encoding="utf-8", errors="replace")

    def save(self, name: str, text: str) -> None:
        """Keep a transcript next to the result."""
        path = self.base / self.result.scenario / self.definition.name / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(self.scrub(text), encoding="utf-8")

    def scrub(self, text: str) -> str:
        for secret in self.secrets:
            text = text.replace(secret, "<TOKEN>")
        return text

    def approvals(self) -> int:
        """Permission prompts the harness answered for the CLIs of this scenario."""
        return sum(a.approvals for a in self._agents)

    def close(self) -> None:
        for a in self._agents:
            try:
                a.quit()
            except Exception:
                pass
        for s in self._servers:
            try:
                s.stop()
            except Exception:
                pass  # stop the other servers too
        for adapter in self._kiro_adapters.values():
            adapter.close()


def join_instruction(session: str) -> str:
    return (f'Use the agents-watercooler MCP server: call watercooler_join with the name "{session}" and no profile '
            f"values, then tell me the session name you joined as.")


def new_lines(before: str, after: str) -> str:
    """Lines of after that before does not have: what a reply added to the screen."""
    old = set(before.split("\n"))
    return "\n".join(line for line in after.split("\n") if line not in old)


def ask(agent: Agent, instruction: str, timeout: float = 180) -> tuple[Reply, str]:
    """Ask, and return the reply with only what it added (new screen lines and new output)."""
    assert agent.term
    before = agent.term.transcript()
    start = agent.term.mark()
    reply = agent.ask(instruction, timeout=timeout)
    added = new_lines(before, agent.term.transcript()) + "\n" + agent.term.text(start)
    return reply, added


def answer(text: str, yes: str, no: str) -> str:
    """Judge a reply that was asked for one of two words in capital letters."""
    has_yes, has_no = screen.contains(text, yes), screen.contains(text, no)
    if has_yes and not has_no:
        return "yes"
    if has_no and not has_yes:
        return "no"
    return "undetermined"


def tools_called(server: Server, since: float, own: set[int] = frozenset()) -> list[str]:
    """The tools called in requests since a time, except those of the joins in own (the
    harness's own sessions): what an agent called while it was asked to call no tool."""
    return [r.tool for r in server.requests(since)
            if r.method == "tools/call" and (r.join is None or r.join not in own)]


def joins_of(server: Server, since: float = 0) -> set[int]:
    """The numbers of the joins seen in requests since a time."""
    return {r.join for r in server.requests(since) if r.join is not None}


def diagnostics(server: Server) -> dict[str, Any]:
    """What the diagnostics say, for the report: the clients that sent their name, the tools
    called in each join (by join number), and the tools called without a live join (watercooler_help,
    watercooler_info, and calls whose session_key was missing or not valid). The server keeps no
    connection, so a join, not a connection, ties the calls of one session together."""
    clients: list[str] = []
    joins: dict[int, list[str]] = {}
    without: list[str] = []
    for r in server.requests():
        if r.client and r.client not in clients:
            clients.append(r.client)
        if r.method != "tools/call":
            continue
        if r.join is None:
            without.append(r.tool)
        else:
            joins.setdefault(r.join, []).append(r.tool)
    return {"clients": clients, "joins": joins, "tools_without_join": without}


def environment(definition: Definition, binary: str) -> dict[str, str]:
    def version(argv: list[str]) -> str:
        try:
            out = terminal.run(argv, 60, text=True, env=clean_environment())
            return (out.stdout or out.stderr).strip().splitlines()[0]
        except (OSError, subprocess.TimeoutExpired, IndexError):
            return ""
    return {
        "os": f"{platform.system()} {platform.release()} {platform.machine()}" + (" (WSL)" if "microsoft" in platform.release().lower() else ""),
        "python": platform.python_version(),
        "cli": version([command(definition.executable), *definition.version]),
        "server": version([binary, "version"]),
    }


class FileWatch:
    """Notes the time (time.monotonic) a file first exists."""

    def __init__(self, path: Path):
        self.path = path
        self.seen: float | None = None
        self._stop = threading.Event()
        self._thread = threading.Thread(target=self._run, daemon=True)
        self._thread.start()

    def _run(self) -> None:
        while not self._stop.is_set():
            if self.seen is None and self.path.exists():
                self.seen = time.monotonic()
            time.sleep(0.1)

    def stop(self) -> None:
        self._stop.set()
        self._thread.join()


def is_wsl() -> bool:
    return os.name != "nt" and "microsoft" in platform.release().lower()
