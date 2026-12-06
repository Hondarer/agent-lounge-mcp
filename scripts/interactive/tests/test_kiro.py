"""Focused safety tests for the per-folder Kiro adapter."""

import json
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

from harness.kiro import (  # noqa: E402
    AGENT_NAME,
    AGENT_RELATIVE_PATH,
    SERVER_NAME,
    TOKEN_ENV,
    KiroAdapter,
    KiroPreparationError,
)
from harness.agents import DEFINITIONS  # noqa: E402
from harness.report import Result  # noqa: E402
from harness.scenarios.common import Context  # noqa: E402


class KiroAdapterTest(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.root = Path(self.temp.name)

    def tearDown(self):
        self.temp.cleanup()

    def test_mcp_agent_uses_env_placeholder_and_folder_scoped_permissions(self):
        token = "test-secret-token-937"
        adapter = KiroAdapter(
            self.root,
            server_url="http://127.0.0.1:7799/mcp",
            token=token,
            shell_permissions=["pwd", "git branch --show-current"],
            allow_hostname=True,
        )
        path = adapter.prepare()
        raw = path.read_text(encoding="utf-8")
        config = json.loads(raw)

        self.assertNotIn(token, raw)
        self.assertEqual(path, self.root / AGENT_RELATIVE_PATH)
        self.assertEqual(config["name"], AGENT_NAME)
        self.assertEqual(config["tools"], ["read", "write", "shell", "@mcp"])
        self.assertFalse(config["includeMcpJson"])
        self.assertFalse(config["includePowers"])
        self.assertEqual(config["mcpServers"][SERVER_NAME], {
            "url": "http://127.0.0.1:7799/mcp",
            "headers": {"Authorization": f"Bearer ${{{TOKEN_ENV}}}"},
        })
        rules = config["permissions"]["rules"]
        by_capability = {}
        for rule in rules:
            by_capability.setdefault(rule["capability"], []).append(rule)
        self.assertEqual(by_capability["mcp"][0]["match"], ["agents-watercooler/*"])
        self.assertIn({"capability": "fs_read", "match": [f"{self.root}/**"], "effect": "allow"}, rules)
        self.assertEqual(by_capability["fs_write"][0]["match"], [f"{self.root}/**"])
        self.assertTrue(any(rule["capability"] == "fs_read" and rule["match"] == ["/etc/hostname"]
                            for rule in rules))
        shell = next(rule for rule in rules if rule["capability"] == "shell")
        self.assertEqual(shell["match"], ["pwd", "git branch --show-current"])
        self.assertNotIn("all", [rule["capability"] for rule in rules])
        self.assertEqual(adapter.environment({"PATH": "/bin"}), {"PATH": "/bin", TOKEN_ENV: token})
        self.assertEqual(adapter.environment({"PATH": "/bin"}, token_override="rotated-token"),
                         {"PATH": "/bin", TOKEN_ENV: "rotated-token"})
        self.assertNotIn(token, adapter.interactive_args())
        self.assertNotIn(token, adapter.one_shot_args("check"))
        adapter.close()
        self.assertFalse(path.exists())
        self.assertFalse((self.root / ".kiro").exists())

    def test_no_mcp_mode_has_no_server_startup_or_token(self):
        adapter = KiroAdapter(self.root, use_mcp=False)
        path = adapter.prepare()
        config = json.loads(path.read_text(encoding="utf-8"))

        self.assertEqual(config["tools"], ["read", "write", "shell"])
        self.assertEqual(config["mcpServers"], {})
        self.assertFalse(any(rule["capability"] == "mcp" for rule in config["permissions"]["rules"]))
        self.assertNotIn(TOKEN_ENV, adapter.environment({"PATH": "/bin", TOKEN_ENV: "stale"}))
        self.assertEqual(adapter.interactive_args(), ["chat", "--v3", "--agent", AGENT_NAME, "--trust-workspace"])
        self.assertEqual(adapter.one_shot_args("inspect"), [
            "chat", "--v3", "--agent", AGENT_NAME, "--trust-workspace", "--no-interactive", "inspect",
        ])
        adapter.close()

    def test_v3_invocations_include_startup_gate_and_explicit_expansion_only_when_requested(self):
        adapter = KiroAdapter(self.root, server_url="https://example.test/mcp")
        self.assertEqual(adapter.interactive_args(model="model-id"), [
            "chat", "--v3", "--agent", AGENT_NAME, "--trust-workspace", "--model", "model-id", "--require-mcp-startup",
        ])
        self.assertEqual(adapter.one_shot_args("do it", trust_all_tools=True), [
            "chat", "--v3", "--agent", AGENT_NAME, "--trust-workspace", "--require-mcp-startup",
            "--trust-all-tools", "--no-interactive", "do it",
        ])

    def test_existing_file_is_never_overwritten_or_removed(self):
        directory = self.root / ".kiro" / "agents"
        directory.mkdir(parents=True)
        path = directory / f"{AGENT_NAME}.json"
        path.write_text("user data", encoding="utf-8")
        adapter = KiroAdapter(self.root, server_url="http://127.0.0.1:7799/mcp")

        with self.assertRaises(KiroPreparationError):
            adapter.prepare()
        self.assertEqual(path.read_text(encoding="utf-8"), "user data")
        adapter.close()
        self.assertEqual(path.read_text(encoding="utf-8"), "user data")

    def test_symlinked_agent_directory_is_refused_without_touching_target(self):
        outside = Path(self.temp.name).parent / (Path(self.temp.name).name + "-outside")
        outside.mkdir()
        try:
            (self.root / ".kiro").symlink_to(outside, target_is_directory=True)
        except OSError as exc:
            # Windows creates symbolic links only for an administrator or in Developer Mode.
            outside.rmdir()
            self.skipTest(f"cannot create a symbolic link here: {exc}")
        try:
            adapter = KiroAdapter(self.root, server_url="http://127.0.0.1:7799/mcp")
            with self.assertRaises(KiroPreparationError):
                adapter.prepare()
            self.assertEqual(list(outside.iterdir()), [])
        finally:
            if (self.root / ".kiro").is_symlink():
                (self.root / ".kiro").unlink()
            outside.rmdir()

    def test_shell_permissions_must_be_from_the_bounded_allowlist(self):
        for command in ("*", "shell", "rm -rf /", "git *"):
            with self.subTest(command=command), self.assertRaises(ValueError):
                KiroAdapter(self.root, shell_permissions=[command])

    def test_no_mcp_rejects_token_and_mcp_url_must_not_embed_credentials(self):
        with self.assertRaises(ValueError):
            KiroAdapter(self.root, use_mcp=False, token="secret")
        for url in ("https://user:pass@example.test/mcp", "https://example.test/mcp?token=secret"):
            with self.subTest(url=url):
                adapter = KiroAdapter(self.root, server_url=url)
                with self.assertRaises(ValueError):
                    adapter.prepare()

    def test_close_preserves_replacement_of_owned_file(self):
        adapter = KiroAdapter(self.root, server_url="http://127.0.0.1:7799/mcp")
        path = adapter.prepare()
        path.unlink()
        path.write_text("replacement", encoding="utf-8")
        adapter.close()
        self.assertEqual(path.read_text(encoding="utf-8"), "replacement")

    def test_context_uses_folder_agent_without_global_mcp_registration(self):
        definition = DEFINITIONS["kiro"]
        self.assertTrue(definition.local_agent_setup)
        self.assertEqual(definition.list_servers, [])
        self.assertEqual(definition.dialogs, [("Yes, I accept", ["\x1b[B", "\r"])])
        context = Context(definition=definition, base=self.root, binary="unused", listen="127.0.0.1:7799",
                          result=Result(scenario="1-shutdown-notice", agent="kiro"))
        folder = context.folder("work")
        agent = context.agent(folder)
        self.assertEqual(agent.adapter.agent_file, folder / AGENT_RELATIVE_PATH)
        self.assertIn("--trust-workspace", agent.adapter.interactive_args())
        context.close()
        self.assertFalse((folder / AGENT_RELATIVE_PATH).exists())

    def test_trial_results_are_kept_separately_and_in_summary(self):
        from harness.report import summary

        first = Result(scenario="K-01-guide", agent="kiro")
        second = Result(scenario="K-01-guide", agent="kiro", trial=2)
        first_path = first.write(self.root)
        second_path = second.write(self.root)

        self.assertNotEqual(first_path, second_path)
        self.assertEqual(first_path.read_text(encoding="utf-8").count('"trial": 1'), 1)
        self.assertEqual(second_path.read_text(encoding="utf-8").count('"trial": 2'), 1)
        self.assertEqual([item["trial"] for item in summary(self.root)], [1, 2])


if __name__ == "__main__":
    unittest.main()
