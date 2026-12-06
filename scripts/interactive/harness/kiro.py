"""Prepare an isolated Kiro custom agent for an interactive verification folder.

The adapter writes only ``.kiro/agents/agents-watercooler-verify.json`` under the selected check
folder. Authentication stays in the child process environment; it is never embedded in the
agent file or command arguments.
"""

from __future__ import annotations

import hashlib
import json
import os
import stat
from pathlib import Path
from typing import Iterable, Mapping
from urllib.parse import urlsplit

AGENT_NAME = "agents-watercooler-verify"
SERVER_NAME = "agents-watercooler"
TOKEN_ENV = "AGENTS_WATERCOOLER_TOKEN"
AGENT_RELATIVE_PATH = Path(".kiro") / "agents" / f"{AGENT_NAME}.json"

# Keep shell permissions to the commands named by the verification design. In particular,
# never grant the broad shell capability or wildcard command access.
SHELL_COMMANDS = frozenset({
    "pwd",
    "whoami",
    "id -un",
    "hostname",
    "cat /etc/hostname",
    "echo $WSL_DISTRO_NAME",
    "wslpath -w *",
    "git remote get-url origin",
    "git rev-parse --show-toplevel",
    "git branch --show-current",
    "git switch *",
    'cmd.exe /c "echo %USERNAME%" </dev/null',
    "cmd.exe /c echo %USERNAME%",
    "cmd.exe /c hostname </dev/null",
    "cmd.exe /c hostname",
    "cmd.exe /c echo %COMPUTERNAME%",
    "powershell -NoProfile -Command Get-Location",
    "agents-watercooler-mcp tools *",
    "agents-watercooler-mcp tools",
    "agents-watercooler-mcp call *",
})


class KiroPreparationError(RuntimeError):
    """The dedicated Kiro agent could not be safely prepared or cleaned up."""


class KiroAdapter:
    """Create a per-check Kiro agent and build its V3 invocation.

    ``shell_permissions`` accepts only exact command prefixes from ``SHELL_COMMANDS``. The
    caller should include only the commands needed for the current scenario. ``allow_hostname``
    is for WSL profile checks that need to read ``/etc/hostname``.
    """

    def __init__(
        self,
        check_root: str | os.PathLike[str],
        *,
        server_url: str = "",
        token: str = "",
        use_mcp: bool = True,
        shell_permissions: Iterable[str] = (),
        allow_hostname: bool = False,
    ) -> None:
        self._root_arg = Path(check_root)
        self.server_url = server_url
        self._token = token
        self.use_mcp = use_mcp
        self.shell_permissions = tuple(dict.fromkeys(shell_permissions))
        self.allow_hostname = allow_hostname
        self.check_root: Path | None = None
        self.agent_file: Path | None = None
        self._owned_file: tuple[int, int, str] | None = None
        self._write_complete = False
        self._owned_directories: list[tuple[Path, tuple[int, int]]] = []

        if not use_mcp and token:
            raise ValueError("a token cannot be supplied when MCP is disabled")
        unknown = [item for item in self.shell_permissions if item not in SHELL_COMMANDS]
        if unknown:
            raise ValueError("shell permission is outside the verification allowlist")

    @staticmethod
    def _identity(path: Path) -> tuple[int, int]:
        info = path.lstat()
        return info.st_dev, info.st_ino

    @staticmethod
    def _is_plain_directory(path: Path) -> bool:
        try:
            info = path.lstat()
        except FileNotFoundError:
            return False
        return stat.S_ISDIR(info.st_mode) and not stat.S_ISLNK(info.st_mode)

    def _make_directory(self, path: Path) -> None:
        try:
            os.mkdir(path, 0o700)
        except FileExistsError:
            if not self._is_plain_directory(path):
                raise KiroPreparationError("Kiro agent directory is not a real directory")
        else:
            self._owned_directories.append((path, self._identity(path)))

    def _owns_file(self) -> bool:
        if self.agent_file is None or self._owned_file is None:
            return False
        try:
            flags = os.O_RDONLY | getattr(os, "O_NOFOLLOW", 0)
            fd = os.open(self.agent_file, flags)
            with os.fdopen(fd, "rb") as stream:
                info = os.fstat(stream.fileno())
                if not stat.S_ISREG(info.st_mode) or (info.st_dev, info.st_ino) != self._owned_file[:2]:
                    return False
                if not self._write_complete:
                    return True
                return hashlib.sha256(stream.read()).hexdigest() == self._owned_file[2]
        except OSError:
            return False

    def _validate_server_url(self) -> None:
        parts = urlsplit(self.server_url)
        if (parts.scheme not in {"http", "https"} or not parts.netloc
                or parts.username is not None or parts.password is not None
                or parts.query or parts.fragment):
            raise ValueError("server_url must be an HTTP(S) URL without credentials, query, or fragment")

    def _payload(self) -> dict:
        root = self.check_root
        assert root is not None
        tools = ["read", "write", "shell"]
        rules: list[dict] = []
        servers: dict = {}

        if self.use_mcp:
            tools.append("@mcp")
            server = {"url": self.server_url}
            if self._token:
                server["headers"] = {"Authorization": f"Bearer ${{{TOKEN_ENV}}}"}
            servers[SERVER_NAME] = server
            rules.append({"capability": "mcp", "match": [f"{SERVER_NAME}/*"], "effect": "allow"})

        root_match = str(root).rstrip("/\\") + "/**"
        rules.extend([
            {"capability": "fs_read", "match": [root_match], "effect": "allow"},
            {"capability": "fs_write", "match": [root_match], "effect": "allow"},
        ])
        if self.allow_hostname:
            rules.append({"capability": "fs_read", "match": ["/etc/hostname"], "effect": "allow"})
        if self.shell_permissions:
            rules.append({"capability": "shell", "match": list(self.shell_permissions), "effect": "allow"})

        return {
            "name": AGENT_NAME,
            "description": "Verify agents-watercooler-mcp in a dedicated working folder.",
            "tools": tools,
            "includeMcpJson": False,
            "includePowers": False,
            "mcpServers": servers,
            "permissions": {"rules": rules},
        }

    def prepare(self) -> Path:
        """Create the agent file exclusively and return its path.

        Existing files are never overwritten. Parent directories are checked without following
        symlinks, and cleanup records filesystem identities so it will not remove a replacement.
        """
        if self._owned_file is not None and self.agent_file is not None:
            if self._owns_file():
                return self.agent_file
            raise KiroPreparationError("the owned Kiro agent file changed after preparation")

        try:
            root = self._root_arg.expanduser().resolve(strict=True)
        except OSError as exc:
            raise KiroPreparationError("check folder does not exist") from exc
        if not root.is_dir():
            raise KiroPreparationError("check folder is not a directory")
        self.check_root = root
        self.agent_file = root / AGENT_RELATIVE_PATH

        if self.use_mcp:
            self._validate_server_url()

        try:
            kiro_dir = root / ".kiro"
            agents_dir = kiro_dir / "agents"
            self._make_directory(kiro_dir)
            self._make_directory(agents_dir)
            payload = self._payload()
            serialized = json.dumps(payload, ensure_ascii=False, indent=2) + "\n"
            # The token is only represented by Kiro's supported environment placeholder.
            fd = os.open(self.agent_file, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
            info = os.fstat(fd)
            digest = hashlib.sha256(serialized.encode("utf-8")).hexdigest()
            self._owned_file = (info.st_dev, info.st_ino, digest)
            with os.fdopen(fd, "w", encoding="utf-8", newline="\n") as stream:
                stream.write(serialized)
                stream.flush()
            self._write_complete = True
            return self.agent_file
        except FileExistsError as exc:
            self.close()
            raise KiroPreparationError("the dedicated Kiro agent file already exists") from exc
        except Exception:
            self.close()
            raise

    def environment(
        self,
        base: Mapping[str, str] | None = None,
        *,
        token_override: str | None = None,
    ) -> dict[str, str]:
        """Return a child-process environment with the token supplied only as an env value."""
        result = dict(os.environ if base is None else base)
        # Do not accidentally reuse a stale token when this run has no authentication token.
        result.pop(TOKEN_ENV, None)
        token = self._token if token_override is None else token_override
        if token:
            result[TOKEN_ENV] = token
        return result

    def interactive_args(self, *, trust_all_tools: bool = False, model: str = "") -> list[str]:
        """Return arguments for Kiro's interactive V3 chat."""
        args = ["chat", "--v3", "--agent", AGENT_NAME, "--trust-workspace"]
        if model:
            args.extend(["--model", model])
        if self.use_mcp:
            args.append("--require-mcp-startup")
        if trust_all_tools:
            args.append("--trust-all-tools")
        return args

    def one_shot_args(
        self,
        prompt: str,
        *,
        trust_all_tools: bool = False,
        model: str = "",
    ) -> list[str]:
        """Return arguments for one non-interactive V3 chat."""
        if not isinstance(prompt, str) or not prompt:
            raise ValueError("prompt must be a non-empty string")
        return self.interactive_args(trust_all_tools=trust_all_tools, model=model) + [
            "--no-interactive", prompt,
        ]

    def close(self) -> None:
        """Remove only the file and empty directories created by this adapter."""
        if self.agent_file is not None and self._owned_file is not None:
            parents_match = True
            for path, identity in self._owned_directories:
                try:
                    if self._identity(path) != identity or not self._is_plain_directory(path):
                        parents_match = False
                        break
                except FileNotFoundError:
                    parents_match = False
                    break
            if parents_match and self._owns_file():
                try:
                    self.agent_file.unlink()
                except FileNotFoundError:
                    pass
        self._owned_file = None
        self._write_complete = False

        for path, identity in reversed(self._owned_directories):
            try:
                if self._identity(path) == identity and self._is_plain_directory(path):
                    path.rmdir()  # leaves any files created by another process untouched
            except (FileNotFoundError, OSError):
                pass
        self._owned_directories.clear()
