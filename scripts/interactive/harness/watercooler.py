"""A small MCP client over Streamable HTTP, for the harness's own sessions (the peer of an agent).

It speaks a protocol version with the initialize handshake and uses only the standard library.
The server keeps no connection (no Mcp-Session-Id): watercooler_join returns a session_key, which
the client keeps and passes as the session_key argument of every later call.
"""

from __future__ import annotations

import json
import urllib.request
from typing import Any

PROTOCOL = "2025-06-18"
# Tools that must not be given an injected session_key. watercooler_join takes one only when
# the caller passes it. The administration tools take none: the server rejects an extra argument.
# This harness keeps its own copy of those names. The Go list is tools.AdminTools
# (internal/tools/admin.go).
KEYLESS = frozenset({
    "watercooler_help", "watercooler_info", "watercooler_join",
    "admin_user_list", "admin_user_expiry", "admin_user_remove", "admin_user_allow_from",
})


class ToolError(Exception):
    """A tool returned an error result."""


class Client:
    def __init__(self, url: str, token: str = "", timeout: float = 60):
        self.url = url
        self.token = token
        self.timeout = timeout
        self.key = ""  # the session_key of the last successful watercooler_join
        self._id = 0

    def _post(self, message: dict) -> dict | None:
        headers = {"Content-Type": "application/json", "Accept": "application/json, text/event-stream"}
        if message.get("method") != "initialize":
            headers["Mcp-Protocol-Version"] = PROTOCOL
        if self.token:
            headers["Authorization"] = "Bearer " + self.token
        req = urllib.request.Request(self.url, data=json.dumps(message).encode(), headers=headers, method="POST")
        with urllib.request.urlopen(req, timeout=self.timeout) as res:
            body = res.read().decode("utf-8")
            kind = res.headers.get("Content-Type", "")
        if "id" not in message:
            return None
        if kind.startswith("text/event-stream"):
            for line in body.splitlines():
                if line.startswith("data:"):
                    data = json.loads(line[5:])
                    if data.get("id") == message["id"]:
                        return data
            raise ValueError("no response in the event stream")
        return json.loads(body)

    def _request(self, method: str, params: dict) -> Any:
        self._id += 1
        res = self._post({"jsonrpc": "2.0", "id": self._id, "method": method, "params": params})
        if res is None or "error" in res:
            raise ValueError(f"{method}: {res}")
        return res["result"]

    def connect(self) -> "Client":
        """Check that the server answers initialize. The server keeps nothing of it."""
        self._request("initialize", {"protocolVersion": PROTOCOL, "capabilities": {},
                                     "clientInfo": {"name": "interactive-verification", "version": "1"}})
        self._post({"jsonrpc": "2.0", "method": "notifications/initialized"})
        return self

    def _tool(self, tool: str, arguments: dict) -> tuple[dict, str]:
        if tool not in KEYLESS and self.key and "session_key" not in arguments:
            arguments = {**arguments, "session_key": self.key}
        result = self._request("tools/call", {"name": tool, "arguments": arguments})
        text = "".join(c.get("text", "") for c in result.get("content", []) if c.get("type") == "text")
        if result.get("isError"):
            raise ToolError(text)
        if tool == "watercooler_join":
            self.key = (result.get("structuredContent") or {}).get("session_key", "") or self.key
        return result, text

    def call(self, tool: str, arguments: dict) -> dict:
        """Call a tool and return its structured result; raise ToolError on a tool error."""
        result, text = self._tool(tool, arguments)
        if "structuredContent" in result:
            return result["structuredContent"]
        return json.loads(text) if text.startswith("{") else {"text": text}

    def call_text(self, tool: str, arguments: dict) -> str:
        """Call a tool and return the text of its result; raise ToolError on a tool error."""
        return self._tool(tool, arguments)[1]

    def close(self) -> None:
        """Forget the session_key. There is nothing to end on the server: the join ends by
        itself after the server's idle time (--connection-idle)."""
        self.key = ""
