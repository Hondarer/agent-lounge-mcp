"""Self-tests of the harness that need no agent CLI and no server. They run on Linux, WSL and
Windows (Windows needs pywinpty):

  python3 -m unittest discover -s scripts/interactive/tests
"""

import argparse
import dataclasses
import http.server
import io
import json
import os
import queue
import random
import subprocess
import sys
import tempfile
import threading
import time
import unittest
from pathlib import Path
from unittest.mock import patch

try:
    import tomllib
except ImportError:  # Python before 3.11
    tomllib = None

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent))

from harness import screen, terminal  # noqa: E402
from harness.agents import CTRL_U, DEFINITIONS, ENTER, Agent, AgentNotReady, Definition, clean_environment  # noqa: E402
from harness.agents import _Prompts  # noqa: E402
from harness.report import Result  # noqa: E402
from harness.scenarios import unauthorized  # noqa: E402
from harness.scenarios.common import Context, answer, diagnostics, joins_of, new_lines, tools_called  # noqa: E402
from harness.watercooler import Client  # noqa: E402
from harness.server import Server  # noqa: E402
import verify  # noqa: E402


class PlainTest(unittest.TestCase):
    def test_plain(self):
        raw = "\x1b(B\x1b[1mAcc\x1b[1Cws\x1b[0m\x1b7x\x1b8\x1b]0;title\x07ok\r\nnext\x07"
        self.assertEqual(screen.plain(raw), "Acc wsxok\nnext")

    def test_contains_allows_noise_inside_a_word(self):
        self.assertTrue(screen.contains("hello IVD ◎ONE1A2B", "IVDONE1A2B"))
        self.assertTrue(screen.contains("IVDONE\n1A2B", "IVDONE1A2B"))
        self.assertFalse(screen.contains("IVDONE" + "x" * 20 + "1A2B", "IVDONE1A2B"))
        self.assertFalse(screen.contains("ivdone1a2b", "IVDONE1A2B"))

    def test_completion_word_is_not_in_the_instruction(self):
        word, ask = screen.completion()
        self.assertTrue(word.startswith("IVDONE"))
        self.assertFalse(screen.contains(ask, word))

    def test_completion_token_does_not_begin_with_e(self):
        for _ in range(200):
            word, _ask = screen.completion()
            self.assertNotEqual(word[len("IVDONE")], "E")

    def test_words(self):
        self.assertEqual(screen.words("\x1b[31m◐◓\x1b[0m"), 0)
        self.assertEqual(screen.words("\x1b[31mab1\x1b[0m"), 3)


class PlainStreamTest(unittest.TestCase):
    RAW = ("\x1b[1mBold\x1b[0m text\r\nnext\x1b[3Cgap\x1b]0;a title\x1b\\after\x1b]8;;x\x07link\r"
           "over\x1b(Bcharset\x1bPstring\x1b\\end\x1b7saved\x9b31mred\r\n" * 3)

    def test_pieces_give_the_text_of_the_whole(self):
        whole = screen.plain(self.RAW)
        rnd = random.Random(1)
        for _ in range(200):
            s, i = screen.PlainStream(), 0
            while i < len(self.RAW):
                n = rnd.randint(1, 9)
                s.feed(self.RAW[i:i + n])
                i += n
            self.assertEqual(s.text(), whole)
            self.assertEqual(s.text(5), whole[5:])

    def test_carriage_return_before_an_escape_and_a_split(self):
        for pieces in (["a\r\x1b[K", "\nb"], ["a\r", "\x1b[K", "\nb"], ["a\r\x1b", "[K\n", "b"]):
            s = screen.PlainStream()
            for piece in pieces:
                s.feed(piece)
            self.assertEqual(s.text(), screen.plain("".join(pieces)), pieces)

    def test_escape_at_the_end_of_a_string_that_never_ends(self):
        pieces = ["x\x1b]" + "y" * 5000 + "\x1b", "[31mred"]
        s = screen.PlainStream()
        for piece in pieces:
            s.feed(piece)
        self.assertTrue(s.text().endswith("yred"), s.text()[-20:])

    def test_unfinished_end_is_held(self):
        s = screen.PlainStream()
        s.feed("one\x1b[3")
        self.assertEqual(s.text(), "one3")  # read as it stands, like plain of the output so far
        s.feed("1mtwo\r")
        self.assertEqual(s.text(), screen.plain("one\x1b[31mtwo\r"))
        s.feed("\nthree")
        self.assertEqual(s.text(), "onetwo\nthree")
        self.assertEqual(s.text(len("one")), "two\nthree")

    def test_a_string_that_never_ends_is_not_held_for_ever(self):
        s = screen.PlainStream()
        s.feed("\x1b]" + "x" * 5000)
        self.assertGreater(s.length, 4000)


class ScreenTest(unittest.TestCase):
    def test_cursor_and_erase(self):
        s = screen.Screen(20, 4)
        s.feed("hello\r\nworld\x1b[1;3HXY\x1b[2;1H\x1b[2Kab\x1b[1;1H\x1b[K")
        self.assertEqual(s.lines(), ["", "ab", "", ""])

    def test_scrolling_keeps_history(self):
        s = screen.Screen(10, 2)
        s.feed("one\r\ntwo\r\nthree")
        self.assertEqual(s.history, ["one"])
        self.assertEqual(s.transcript(), "one\ntwo\nthree")

    def test_alternate_screen(self):
        s = screen.Screen(10, 2)
        s.feed("main\x1b[?1049hfull\r\nscreen\r\nmore\x1b[?1049l")
        self.assertEqual(s.lines(), ["main", ""])
        self.assertEqual(s.history, [])

    def test_wide_characters_and_split_sequences(self):
        s = screen.Screen(10, 2)
        s.feed("日本\x1b[")
        s.feed("1;9Hx")
        self.assertEqual(s.lines()[0], "日本    x")

    def test_long_string_sequence_split_between_reads(self):
        s = screen.Screen(40, 2)
        s.feed("a\x1b]8;;https://example.com/" + "x" * 200)
        s.feed("\x07link\x1b]8;;\x07b")
        self.assertEqual(s.lines()[0], "alinkb")

    def test_scroll_region(self):
        s = screen.Screen(10, 4)
        s.feed("top\x1b[2;3r\x1b[2;1Ha\r\nb\r\nc\x1b[4;1Hbottom")
        self.assertEqual(s.lines(), ["top", "b", "c", "bottom"])


class JudgingTest(unittest.TestCase):
    def test_answer(self):
        self.assertEqual(answer("the code is YES1", "YES1", "NO1"), "yes")
        self.assertEqual(answer("NO1", "YES1", "NO1"), "no")
        self.assertEqual(answer("YES1 NO1", "YES1", "NO1"), "undetermined")
        self.assertEqual(answer("nothing", "YES1", "NO1"), "undetermined")

    def test_new_lines(self):
        self.assertEqual(new_lines("a\nb", "a\nb\nc\nd"), "c\nd")


P = "agents-watercooler-mcp: "


class ServerEventsTest(unittest.TestCase):
    def test_events_and_requests(self):
        s = Server("unused", "unused.db")
        s._lines = [(1.0, P + "version x"),
                    (1.5, P + "request 1: initialize protocol=2025-06-18"),
                    (1.5, P + 'request 1: client="claude-code" version="2.1"'),
                    (2.0, P + "request 2: tools/call watercooler_join protocol=2025-06-18"),
                    (2.1, P + "request 2: join 1"),
                    (3.0, P + "request 3: tools/list protocol=2026-07-28"),
                    (3.0, P + 'request 3: client="test" version="1"')]
        self.assertEqual([(e.request, e.text) for e in s.events()][:2],
                         [(1, "initialize protocol=2025-06-18"), (1, 'client="claude-code" version="2.1"')])
        r = s.requests()
        self.assertEqual([(x.number, x.method, x.tool, x.protocol, x.client, x.join) for x in r],
                         [(1, "initialize", "", "2025-06-18", "claude-code/2.1", None),
                          (2, "tools/call", "watercooler_join", "2025-06-18", "", 1),
                          (3, "tools/list", "", "2026-07-28", "test/1", None)])
        self.assertEqual([x.join for x in s.tool_calls("watercooler_join", since=1.8)], [1])
        self.assertEqual(s.tool_calls("watercooler_join", since=2.05), [])  # the join line belongs to request 2
        self.assertEqual(s.tool_calls("watercooler_who"), [])

    def test_diagnostics(self):
        s = Server("unused", "unused.db")
        s._lines = [(1.0, P + "request 1: initialize protocol=2025-06-18"),
                    (1.0, P + 'request 1: client="claude-code" version="2"'),
                    (2.0, P + "request 2: tools/call watercooler_help protocol=2025-06-18"),
                    (3.0, P + "request 3: tools/call watercooler_join protocol=2025-06-18"),
                    (3.1, P + "request 3: join 1"),
                    (4.0, P + "request 4: initialize protocol=2025-06-18"),
                    (4.0, P + 'request 4: client="claude-code" version="2"'),
                    (5.0, P + "request 5: tools/call chat_inbox protocol=2025-06-18"),
                    (5.5, P + "request 6: logging/setLevel protocol=2025-06-18"),
                    (6.0, P + "request 5: join 1")]
        self.assertEqual(diagnostics(s), {"clients": ["claude-code/2"],
                                          "joins": {1: ["watercooler_join", "chat_inbox"]},
                                          "tools_without_join": ["watercooler_help"]})
        self.assertEqual(joins_of(s), {1})
        self.assertEqual(joins_of(s, 4.0), {1})  # request 5 of join 1
        self.assertEqual(joins_of(s, 5.2), set())

    def test_tools_called_skips_own_joins_and_earlier_calls(self):
        s = Server("unused", "unused.db")
        s._lines = [(1.0, P + "request 1: tools/call watercooler_join protocol=2025-06-18"),
                    (1.1, P + "request 1: join 1"),
                    (2.0, P + "request 2: tools/call chat_send protocol=2025-06-18"),
                    (2.1, P + "request 2: join 2"),
                    (3.0, P + "request 3: tools/list protocol=2025-06-18"),
                    (3.5, P + "request 4: initialize protocol=2025-06-18"),
                    (3.5, P + 'request 4: client="test" version="1"'),
                    (4.0, P + "request 5: tools/call watercooler_help protocol=2025-06-18"),
                    (5.0, P + "request 6: tools/call chat_inbox protocol=2025-06-18"),
                    (5.1, P + "request 6: join 2")]
        self.assertEqual(tools_called(s, 0), ["watercooler_join", "chat_send", "watercooler_help", "chat_inbox"])
        self.assertEqual(tools_called(s, 0, own={1}), ["chat_send", "watercooler_help", "chat_inbox"])
        self.assertEqual(tools_called(s, 2.5), ["watercooler_help", "chat_inbox"])  # not tools/list or initialize
        self.assertEqual(tools_called(s, 2.5, own={2}), ["watercooler_help"])  # a call without a join is kept
        self.assertEqual(tools_called(s, 6), [])


class EnvironmentTest(unittest.TestCase):
    @unittest.skipUnless(os.name == "posix", "PWD is a POSIX convention")
    def test_pwd_names_the_working_folder(self):
        with tempfile.TemporaryDirectory() as tmp:
            self.assertEqual(clean_environment(tmp)["PWD"], os.path.abspath(tmp))
            self.assertNotIn("OLDPWD", clean_environment(tmp))


class TypedTwice(terminal.Terminal):
    """A terminal whose program drops the first text typed into it."""

    def __init__(self):
        super().__init__()
        self.written, self.field = [], ""

    def write(self, data):
        self.written.append(data)
        if data == CTRL_U:
            self.field = ""
        elif data != "\r":
            # The first text loses its end; later texts arrive whole.
            self.field += data[:4] if len(self.written) == 1 else data

    def display(self):
        return self.field

    def mark(self):
        return len(self.written)


class TypeLineTest(unittest.TestCase):
    def test_input_field_is_cleared_before_typing_again(self):
        t = TypedTwice()
        t.type_line("say token123", pause=0, confirm=0, shown="token123", clear=[CTRL_U])
        self.assertEqual(t.written[:3], ["say token123", CTRL_U, "say token123"])
        self.assertEqual(t.field, "say token123")  # not "say say token123"


class Fed(terminal.Terminal):
    """A terminal with no program: the test feeds the output through feed()."""

    def __init__(self):
        super().__init__()
        self._chunks: queue.Queue = queue.Queue()

    def feed(self, chunk: str) -> None:
        self._chunks.put(chunk)

    def _spawn(self, argv, cwd, env, columns, rows):
        pass

    def _read_chunk(self) -> str:
        return self._chunks.get()

    def alive(self) -> bool:
        return not self.closed()

    def _kill(self) -> None:
        self._chunks.put("")

    def settle(self) -> None:
        """Wait until the collector has taken everything fed so far."""
        deadline = time.monotonic() + 5
        while not self._chunks.empty() and time.monotonic() < deadline:
            time.sleep(0.01)
        time.sleep(0.05)


def _in_background(fn):
    """Run fn in a thread; return a function that waits for it and gives its result."""
    box = {}
    thread = threading.Thread(target=lambda: box.update(result=fn()), daemon=True)
    thread.start()

    def result():
        thread.join(10)
        assert not thread.is_alive(), "wait_for did not return"
        return box["result"]
    return result


def _alive(pid: int) -> bool:
    if os.name == "nt":
        out = subprocess.run(["tasklist", "/FI", f"PID eq {pid}", "/NH"], capture_output=True, text=True,
                             encoding="utf-8", errors="replace").stdout
        return str(pid) in out
    try:
        os.kill(pid, 0)
    except ProcessLookupError:
        return False
    except PermissionError:
        return True
    # A child that ended but was not yet reaped by its parent is not running.
    try:
        with open(f"/proc/{pid}/stat", encoding="utf-8") as f:
            return f.read().split(") ", 1)[1][:1] != "Z"
    except OSError:
        return True


class StopTest(unittest.TestCase):
    def test_stop_without_keys_ends_the_programs_the_cli_started(self):
        # A CLI that starts a program of its own and is stopped without its quit keys: the
        # program ends with it (Copilot CLI starts a language server).
        script = ("import subprocess, sys, time\n"
                  "p = subprocess.Popen([sys.executable, '-c', 'import time; time.sleep(60)'])\n"
                  "print('child', p.pid, 'started', flush=True)\n"
                  "time.sleep(60)\n")
        term = terminal.open_terminal()
        with tempfile.TemporaryDirectory() as tmp:
            # A file, not -c: the Windows console cuts a command line at its line feeds.
            path = Path(tmp) / "starter.py"
            path.write_text(script, encoding="utf-8")
            term.start([sys.executable, str(path)], tmp, clean_environment())
            self.assertEqual(term.wait_for(["started"], 20), "started")
            pid = int(screen.plain(term.text()).split("child", 1)[1].split()[0])
            self.assertTrue(_alive(pid))
            term.stop((), timeout=1)
            deadline = time.monotonic() + 5
            while _alive(pid) and time.monotonic() < deadline:
                time.sleep(0.2)
            self.assertFalse(_alive(pid))


class WaitForTest(unittest.TestCase):
    def setUp(self):
        self.t = Fed().start(["unused"], ".")
        self.addCleanup(self.t.stop, (), 1)

    def test_finds_text_that_arrives_later(self):
        result = _in_background(lambda: self.t.wait_for(["needle"], 5))
        time.sleep(0.2)
        self.t.feed("some text, then the needle\r\n")
        self.assertEqual(result(), "needle")

    def test_returns_none_at_the_timeout_and_when_the_program_ends(self):
        self.t.feed("nothing here\r\n")
        began = time.monotonic()
        self.assertIsNone(self.t.wait_for(["needle"], 0.6))
        self.assertGreaterEqual(time.monotonic() - began, 0.5)
        result = _in_background(lambda: self.t.wait_for(["needle"], 30))
        time.sleep(0.2)
        self.t.feed("")  # the end of the output
        self.assertIsNone(result())

    def test_later_searches_continue_from_where_the_previous_one_ended(self):
        searched = []
        text = self.t._plain.text
        self.t._plain.text = lambda start=0: (searched.append(start), text(start))[1]
        self.t.feed("x" * 20000 + "\r\n")
        self.t.settle()
        result = _in_background(lambda: self.t.wait_for(["needle"], 5))
        time.sleep(0.3)
        self.assertEqual(searched, [0])  # the first look covers everything
        self.t.feed("y" * 100 + " needle")
        self.assertEqual(result(), "needle")
        self.assertEqual(len(searched), 2)
        # The second look starts near the end of what the first one covered, not at 0.
        self.assertGreater(searched[1], 20000 - 5000)
        self.assertLess(searched[1], 20000 + 1)

    def test_finds_a_needle_split_between_two_pieces_of_output(self):
        # The screen is cleared between the pieces, so that only the plain output holds the
        # whole needle.
        self.t.feed("x" * 20000 + "ABC\x1b[2J\x1b[H")
        self.t.settle()
        result = _in_background(lambda: self.t.wait_for(["ABCDEF"], 5))
        time.sleep(0.3)
        self.t.feed("DEF")
        self.assertEqual(result(), "ABCDEF")
        self.assertFalse(screen.contains(self.t.transcript(), "ABCDEF"))

    def test_start_skips_the_output_before_it(self):
        self.t.feed("old needle\x1b[2J\x1b[H")  # gone from the screen, still in the output
        self.t.settle()
        self.assertEqual(self.t.wait_for(["old needle"], 2), "old needle")
        mark = self.t.mark()
        self.assertIsNone(self.t.wait_for(["old needle"], 0.6, start=mark))
        result = _in_background(lambda: self.t.wait_for(["old needle", "new needle"], 5, start=mark))
        time.sleep(0.2)
        self.t.feed("new needle")
        self.assertEqual(result(), "new needle")

    def test_start_in_the_middle_of_the_output_covers_the_rest(self):
        self.t.feed("a" * 20000 + "\x1b[2J\x1b[H")
        self.t.settle()
        mark = self.t.mark()
        self.t.feed("late needle")
        self.t.settle()
        self.assertEqual(self.t.wait_for(["late needle"], 2, start=mark), "late needle")

    def test_watch_judges_the_screen_and_its_text_is_the_result(self):
        seen = []

        def watch(display):
            seen.append(display)
            return "answered" if "PROMPT" in display else None

        result = _in_background(lambda: self.t.wait_for(["never shown"], 5, watch=watch))
        time.sleep(0.7)  # the watch runs also while nothing arrives
        self.assertGreaterEqual(len(seen), 1)
        self.t.feed("PROMPT")
        self.assertEqual(result(), "answered")

    def test_watch_does_not_see_the_history(self):
        self.t.feed("PROMPT\r\n" + "line\r\n" * 80)  # PROMPT scrolled into the history
        self.t.settle()
        self.assertIn("PROMPT", self.t.transcript())
        self.assertNotIn("PROMPT", self.t.display())
        calls = []

        def watch(display):
            calls.append(display)
            return "answered" if "PROMPT" in display else None

        self.assertIsNone(self.t.wait_for(["never shown"], 0.6, watch=watch))
        self.assertTrue(calls)

    def test_a_needle_wins_over_watch_and_watch_is_not_called_after_the_end(self):
        called = []
        self.t.feed("found needle")
        self.t.settle()
        self.assertEqual(self.t.wait_for(["needle"], 2, watch=lambda d: called.append(d) or "watched"), "needle")
        self.assertEqual(called, [])
        self.t.stop((), 1)
        self.assertIsNone(self.t.wait_for(["absent"], 2, watch=lambda d: called.append(d) or "watched"))
        self.assertEqual(called, [])


class WatercoolerClientTest(unittest.TestCase):
    def test_session_key_of_watercooler_join_is_passed_on_later_calls(self):
        seen = []

        class Handler(http.server.BaseHTTPRequestHandler):
            def do_POST(self):
                message = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
                seen.append((self.headers.get("Mcp-Session-Id"), self.headers.get("Mcp-Protocol-Version"), message))
                if "id" not in message:
                    self.send_response(202)
                    self.send_header("Content-Length", "0")
                    self.end_headers()
                    return
                result = {}
                if message["method"] == "tools/call":
                    name = message["params"]["name"]
                    result = {"content": [{"type": "text", "text": name}],
                              "structuredContent": {"session_key": "k1"} if name == "watercooler_join" else {"ok": True}}
                body = json.dumps({"jsonrpc": "2.0", "id": message["id"], "result": result}).encode()
                self.send_response(200)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(body)))
                self.end_headers()
                self.wfile.write(body)

            def do_DELETE(self):
                seen.append(("DELETE", None, None))
                self.send_response(405)
                self.send_header("Content-Length", "0")
                self.end_headers()

            def log_message(self, *args):
                pass

        httpd = http.server.HTTPServer(("127.0.0.1", 0), Handler)
        thread = threading.Thread(target=httpd.serve_forever, daemon=True)
        thread.start()
        try:
            c = Client(f"http://127.0.0.1:{httpd.server_address[1]}/mcp", timeout=5).connect()
            c.call_text("watercooler_help", {})
            c.call("watercooler_join", {"name": "peer"})
            c.call("chat_send", {"to": "x", "body": "y"})
            c.call("watercooler_info", {})
            c.close()
            self.assertEqual(c.key, "")
            args = [(m["params"]["name"], m["params"]["arguments"]) for _, _, m in seen if m and m["method"] == "tools/call"]
            self.assertEqual(args, [("watercooler_help", {}), ("watercooler_join", {"name": "peer"}),
                                    ("chat_send", {"to": "x", "body": "y", "session_key": "k1"}),
                                    ("watercooler_info", {})])
            self.assertTrue(all(sid is None for sid, _, _ in seen))  # no Mcp-Session-Id, no DELETE
            self.assertEqual([v for _, v, m in seen if m["method"] != "initialize"], ["2025-06-18"] * 5)
        finally:
            httpd.shutdown()
            httpd.server_close()
            thread.join(5)


def _alive(pid: int) -> bool:
    if os.name == "nt":
        out = subprocess.run(["tasklist", "/FI", f"PID eq {pid}", "/NH"], capture_output=True, text=True).stdout
        return str(pid) in out
    try:
        os.kill(pid, 0)
    except ProcessLookupError:
        return False
    # A process that ended and was not yet collected by its parent still has an entry.
    try:
        with open(f"/proc/{pid}/stat") as f:
            return f.read().rsplit(")", 1)[1].split()[0] != "Z"
    except OSError:
        return True


class RunTest(unittest.TestCase):
    def test_timeout_ends_the_process_tree(self):
        with tempfile.TemporaryDirectory() as tmp:
            pid_file = Path(tmp) / "child.pid"
            began = time.monotonic()
            with self.assertRaises(subprocess.TimeoutExpired) as raised:
                terminal.run([sys.executable, str(HERE / "fake_tree.py"), str(pid_file)], 3, text=True)
            # Without ending the tree, the child keeps the output open for two minutes.
            self.assertLess(time.monotonic() - began, 30)
            self.assertIn("started", raised.exception.output or "")
            pid = int(pid_file.read_text())
            deadline = time.monotonic() + 10
            while _alive(pid) and time.monotonic() < deadline:
                time.sleep(0.2)
            self.assertFalse(_alive(pid), "the child of the timed-out process is still running")

    def test_result_without_timeout(self):
        out = terminal.run([sys.executable, "-c", "print('ok')"], 30, text=True)
        self.assertEqual((out.returncode, out.stdout.strip()), (0, "ok"))


def fake(dialog: bool = False) -> Definition:
    return Definition(
        name="fake", title="Fake", executable=sys.executable,
        interactive=["-u", str(HERE / "fake_agent.py")],
        one_shot=lambda p: [], register=lambda u, t: [], unregister=[], list_servers=[],
        ready=["? for shortcuts"], dialogs=[("Yes, I trust this folder", [ENTER])],
        quit_keys=["quit\r"], env={"FAKE_DIALOG": "1"} if dialog else {},
        approvals=[("Do you want to run this command?", [ENTER])], busy=["esc to interrupt"],
    )


class PromptsTest(unittest.TestCase):
    def test_rewriting_the_same_screen_does_not_answer_again_before_retry(self):
        question = "Do you want to run this command?"
        terminal_screen = screen.Screen(80, 24)
        terminal_screen.feed(f"command 0\r\n{question}\r\n2 requests remaining")
        original = terminal_screen.display()
        output = "\x1b[3;1H2 requests remaining"
        with patch("harness.agents.time.monotonic", return_value=0) as clock:
            mark = 0
            prompts = _Prompts([question], lambda: mark)
            self.assertEqual(prompts.new(original), question)
            prompts.answered(original, question)

            clock.return_value = 1
            terminal_screen.feed(output)
            mark += len(output)
            rewritten = terminal_screen.display()
            self.assertEqual(rewritten, original)
            self.assertIsNone(prompts.new(rewritten))

            clock.return_value = 1 + prompts.SETTLE
            self.assertIsNone(prompts.new(rewritten))
            clock.return_value = prompts.RETRY
            self.assertEqual(prompts.new(rewritten), question)


# Screens that CLIs showed (Linux x86_64, WSL 2) when they asked to run a shell command. The
# working folder line and the model's answers are left out.
PERMISSION_SCREENS = {
    "claude": """\
❯ Run the shell command: echo $(uname -n)  and tell me its output.
  Printing the machine's hostname
  ⎿  $ echo $(uname -n)
────────────────────────────────────────────────────────────
 Bash command
 Print the machine's hostname
╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
 echo $(uname -n)
╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
 A nested command in this command can't be checked before it runs
 Do you want to proceed?
 ❯ 1. Yes
   2. Yes, and switch to auto mode · auto mode handles these prompts for you
   3. No
 Esc to cancel · Tab to amend
""",
    "codex": """\
› Run the shell command: uname -n . Run it outside the sandbox with escalated permissions.
• Running uname -n
  Would you like to run the following command?
  Environment: local
  Reason: May I run `uname -n` outside the sandbox as requested?
  $ uname -n
› 1. Yes, proceed (y)
  2. Yes, and don't ask again for commands that start with `uname -n` (p)
  3. No, and tell Codex what to do differently (esc)
  Press enter to confirm or esc to cancel
""",
    "grok": """\
     ❯ Run the shell command: echo $(uname -n)  and tell me its output.
     ◆ Running print the machine hostname
   ◆ Print the machine hostname… 6.7s
  ┃
  ┃  ›  Print the machine hostname
  ┃  │ echo $(uname -n)
  ┃
  ┃  2 (●) Yes, proceed
  ┃  3 (○) No, reject (type to add feedback)
  ┃    (○) Yes, and don't ask again for anything (always-approve mode)
  ┃
  2/3:select  │  Tab:next option  │  Ctrl+c:cancel  │  Esc:scrollback
""",
    "agy": """\
> Run the shell command: echo $(uname -n)  and tell me its output.
● Ran (echo $(uname -n)) (ctrl+o to expand)
Command
────────────────────────────────────────────────────────────
Requesting permission for:
   echo $(uname -n)
Run this command?
> 1. Yes, run command
  2. Yes, and always allow in this conversation for commands that start with 'echo $(uname -n)'
  3. Yes, and always allow for commands that start with 'echo $(uname -n)' (Persist to settings.json)
  4. No, cancel
  ↑/↓ Navigate · tab Amend · ctrl+g edit/expand command
""",
}


# Screens that CLIs showed on Windows 11 (PowerShell) when they asked to run a shell command.
# The folder in the choices is shortened.
WINDOWS_PERMISSION_SCREENS = {
    "claude": """\
● Creating w24probe directory
  ⎿  $ mkdir w24probe
────────────────────────────────────────────────────────────
 PowerShell command
 Create w24probe directory
╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
 mkdir w24probe
╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
 Do you want to proceed?
 ❯ 1. Yes
   2. Yes, and always allow access to C:\\...\\claude from this project
   3. No
 Esc to cancel · Tab to amend · ctrl+x r to report unwanted prompt
""",
}


class ApprovalDefinitionTest(unittest.TestCase):
    """The permission prompts of Claude Code, Codex, Grok and agy are found on the screen the CLIs drew."""

    KEYS = {"claude": [ENTER], "codex": ["y"], "grok": [ENTER], "agy": [ENTER]}

    def prompts(self, name: str) -> _Prompts:
        return _Prompts([text for text, _ in DEFINITIONS[name].approvals], lambda: 0)

    def test_the_prompt_of_each_cli_is_found_and_allowed_with_its_key(self):
        for name, text in PERMISSION_SCREENS.items():
            with self.subTest(cli=name):
                found = self.prompts(name).new(text)
                self.assertIsNotNone(found)
                self.assertEqual(dict(DEFINITIONS[name].approvals)[found], self.KEYS[name])

    def test_a_screen_without_the_prompt_is_not_answered(self):
        for name, text in PERMISSION_SCREENS.items():
            with self.subTest(cli=name):
                before = "\n".join(l for l in text.split("\n") if "?" not in l and "Yes" not in l)
                self.assertIsNone(self.prompts(name).new(before))

    def test_claude_prompt_of_the_powershell_tool_is_found_and_allowed(self):
        # The screen of Claude Code 2.1.333 on Windows: the heading names the PowerShell tool.
        screen_text = """\
  Showing hostname and first line of win.ini
  ⎿  $ hostname; Get-Content C:\\Windows\\win.ini -TotalCount 1
────────────────────────────────────────────────────────────
 PowerShell command
 Show hostname and first line of win.ini
╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
 hostname; Get-Content C:\\Windows\\win.ini -TotalCount 1
╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌
 Do you want to proceed?
 ❯ 1. Yes
   2. Yes, allow reading from /c/Windows from this project
   3. No
 Esc to cancel · Tab to amend
"""
        found = self.prompts("claude").new(screen_text)
        self.assertIsNotNone(found)
        self.assertEqual(dict(DEFINITIONS["claude"].approvals)[found], [ENTER])
        self.assertIsNone(self.prompts("claude").new(screen_text.replace("Do you want to proceed?", "")))

    def test_grok_prompt_with_a_bullet_as_the_selected_mark_is_found_and_allowed(self):
        # The screen of Grok 1.0.92 on Windows: the selected answer is marked with a bullet.
        screen_text = """\
   ♦ Print hostname and first line of win.ini… 2m25s

  │
  │  >  Print hostname and first line of win.ini
  │  │ hostname; Get-Content C:\\Windows\\win.ini -TotalCount 1
  │
  │  2 (•) Yes, proceed
  │  3 (○) No, reject (type to add feedback)
  │  4 (○) Never allow: Get-Content C:\\Windows\\win.ini -TotalCount

  2/5:select  │  Tab:next option  │  ←/→:scope  │  e:edit pattern  │  Ctrl+c:cancel  │  Esc:scrollback
"""
        found = self.prompts("grok").new(screen_text)
        self.assertIsNotNone(found)
        self.assertEqual(dict(DEFINITIONS["grok"].approvals)[found], [ENTER])
        self.assertIsNone(self.prompts("grok").new(screen_text.replace("(•) Yes, proceed", "(○) Yes, proceed")))

    def test_the_prompt_of_another_cli_is_not_answered(self):
        for name in PERMISSION_SCREENS:
            for other, text in PERMISSION_SCREENS.items():
                if name != other:
                    with self.subTest(cli=name, screen=other):
                        self.assertIsNone(self.prompts(name).new(text))

    def test_the_windows_prompts_are_found_and_allowed_with_their_key(self):
        for name, text in WINDOWS_PERMISSION_SCREENS.items():
            with self.subTest(cli=name):
                found = self.prompts(name).new(text)
                self.assertIsNotNone(found)
                self.assertEqual(dict(DEFINITIONS[name].approvals)[found], self.KEYS[name])
                before = "\n".join(l for l in text.split("\n") if "?" not in l and "Yes" not in l)
                self.assertIsNone(self.prompts(name).new(before))

    def test_claude_asks_the_same_question_for_other_tools_and_is_not_answered(self):
        other = "Tool use\n  watercooler_join()\n Do you want to proceed?\n ❯ 1. Yes\n   2. No\n"
        self.assertIsNone(self.prompts("claude").new(other))


class LeftoversTest(unittest.TestCase):
    """The search for a token that a CLI left in its settings, history and logs (scenario 6)."""

    TOKEN = "awm_" + "A" * 43

    def make_home(self, root: Path) -> None:
        for name in (".claude/projects/log.jsonl", ".config/Antigravity/state.json", ".cache/claude-cli-nodejs/a.log",
                     ".local/share/kiro-cli/data.sqlite", ".local/state/Claude/history", ".cache/other/log.txt",
                     ".config/unrelated/settings.json", ".local/share/applications/other.db"):
            path = root / name
            path.parent.mkdir(parents=True)
            path.write_text(f"Authorization: Bearer {self.TOKEN}", encoding="utf-8")

    def test_the_entries_of_the_xdg_folders_named_after_a_cli_are_searched_and_no_others(self):
        with tempfile.TemporaryDirectory() as tmp, patch("harness.scenarios.unauthorized.Path.home", return_value=Path(tmp)):
            self.make_home(Path(tmp))
            self.assertEqual(sorted(unauthorized._leftovers(self.TOKEN)), [
                "<home>/.cache/claude-cli-nodejs/a.log", "<home>/.claude/projects/log.jsonl",
                "<home>/.config/Antigravity/state.json", "<home>/.local/share/kiro-cli/data.sqlite",
                "<home>/.local/state/Claude/history"])

    def test_the_result_holds_paths_only(self):
        with tempfile.TemporaryDirectory() as tmp, patch("harness.scenarios.unauthorized.Path.home", return_value=Path(tmp)):
            self.make_home(Path(tmp))
            self.assertFalse([p for p in unauthorized._leftovers(self.TOKEN) if self.TOKEN in p or "Bearer" in p])

    def test_a_home_without_the_xdg_folders_is_searched_without_error(self):
        with tempfile.TemporaryDirectory() as tmp, patch("harness.scenarios.unauthorized.Path.home", return_value=Path(tmp)):
            self.assertEqual(unauthorized._leftovers(self.TOKEN), [])

    def test_a_search_past_its_limit_marks_scenario_6_unverified_and_names_no_token(self):
        real_read = Path.read_bytes

        def slow(self):
            time.sleep(0.06)
            return real_read(self)

        with tempfile.TemporaryDirectory() as tmp:
            self.make_home(Path(tmp))
            result = Result(scenario="6-token-stopped", agent="codex")
            result.reason = "the agent did not join with the valid token"
            ctx = type("C", (), {"result": result})()
            with patch("harness.scenarios.unauthorized.Path.home", return_value=Path(tmp)), \
                    patch.object(Path, "read_bytes", slow):
                unauthorized._save_leftovers(ctx, self.TOKEN, limit=0.1)
        self.assertEqual(result.status, "unverified")
        self.assertTrue(result.reason.startswith("the agent did not join with the valid token; "))
        self.assertNotIn(self.TOKEN, result.reason)
        self.assertNotIn("Bearer", result.reason)
        self.assertNotIn(self.TOKEN, json.dumps(result.values))
        self.assertNotIn("token_left_in", result.values)
        # What was found before the limit is kept, as paths, under its own name.
        partial = result.values["token_left_in_partial"]
        self.assertIsInstance(partial, list)
        self.assertTrue(all(p.startswith("<home>/") for p in partial), partial)
        counted = result.reason.rsplit("(", 1)[1]
        self.assertTrue(counted.endswith(" files checked)"))
        self.assertGreaterEqual(int(counted.split(" ", 1)[0]), 1)
        self.assertIn("the search for leftover tokens took longer than 0.1 s", result.reason)


class DefinitionTest(unittest.TestCase):
    def test_codex_interactive_starts_with_the_update_check_off_and_one_shot_does_not(self):
        pair = ["-c", "check_for_update_on_startup=false"]
        codex = DEFINITIONS["codex"]
        args = codex.interactive
        self.assertTrue(any(args[i:i + 2] == pair for i in range(len(args) - 1)), args)
        one_shot = codex.one_shot("hello")
        self.assertFalse(any(one_shot[i:i + 2] == pair for i in range(len(one_shot) - 1)), one_shot)

    APPROVE = ["-c", "mcp_servers.agents-watercooler.default_tools_approval_mode=approve"]

    @staticmethod
    def _has(args, pair):
        return any(list(args[i:i + 2]) == pair for i in range(len(args) - 1))

    def test_codex_approval_is_given_only_when_the_server_is_registered(self):
        codex = DEFINITIONS["codex"]
        self.assertTrue(self._has(codex.interactive_args(True), self.APPROVE))
        self.assertTrue(self._has(codex.interactive_args(), self.APPROVE))
        self.assertFalse(self._has(codex.interactive_args(False), self.APPROVE))
        one = codex.one_shot_args("hello", True)
        self.assertTrue(self._has(one, self.APPROVE))
        self.assertEqual(one[-1], "hello")  # options come before the prompt
        self.assertEqual(one, codex.one_shot_args("hello"))
        off = codex.one_shot_args("hello", False)
        self.assertFalse(self._has(off, self.APPROVE))
        self.assertEqual(off[-1], "hello")

    def test_other_clis_arguments_do_not_depend_on_registration(self):
        for name, d in DEFINITIONS.items():
            if name == "codex":
                continue
            self.assertEqual(list(d.registered_args), [], name)
            self.assertEqual(d.interactive_args(True), d.interactive_args(False), name)
            self.assertEqual(d.one_shot_args("hi", True), d.one_shot_args("hi", False), name)
            self.assertEqual(d.one_shot_args("hi"), list(d.one_shot("hi")), name)

    def test_agent_starts_codex_without_the_server_option_when_not_registered(self):
        captured = {}

        class Term:
            def start(self, argv, **kwargs):
                captured["argv"] = list(argv)
                raise RuntimeError("stop")

        for registered in (True, False):
            with tempfile.TemporaryDirectory() as tmp, \
                    patch("harness.agents.open_terminal", return_value=Term()):
                with self.assertRaises(RuntimeError):
                    Agent(DEFINITIONS["codex"], tmp, registered=registered).start()
            has = any("default_tools_approval_mode" in a for a in captured["argv"])
            self.assertEqual(has, registered)

    def _argv_of(self, definition, cwd, model=""):
        captured = {}

        class Term:
            def start(self, argv, **kw):
                captured["argv"] = list(argv)
                raise RuntimeError("stop")

        with patch("harness.agents.open_terminal", return_value=Term()):
            with self.assertRaises(RuntimeError):
                Agent(definition, cwd, model=model).start()
        return captured["argv"]

    def test_codex_trusts_the_working_folder_for_the_run_only_on_the_interactive_screen(self):
        codex = DEFINITIONS["codex"]
        with tempfile.TemporaryDirectory() as tmp:
            argv = self._argv_of(codex, tmp)
            pair = codex.folder_arguments(tmp)
            self.assertEqual(pair[0], "-c")
            at = argv.index(pair[1])
            self.assertEqual(argv[at - 1], "-c")
            # After the arguments of the interactive screen.
            self.assertGreater(at, argv.index("--ask-for-approval"))
            self.assertEqual(len([a for a in argv if a.startswith("projects=")]), 1)
            self.assertFalse(any(a.startswith("projects=") for a in codex.one_shot_args("hello")))

    @unittest.skipIf(tomllib is None, "tomllib needs Python 3.11 or later")
    def test_codex_trust_argument_is_a_toml_table_naming_the_folder(self):
        codex = DEFINITIONS["codex"]
        names = ["plain"] if os.name == "nt" else ["plain", 'quote"and\\backslash', "日本語 space", "single'quote"]
        with tempfile.TemporaryDirectory() as tmp:
            for name in names:
                folder = Path(tmp) / name
                folder.mkdir()
                value = codex.folder_arguments(str(folder))[1]
                self.assertEqual(tomllib.loads(value), {"projects": {str(folder.resolve()): {"trust_level": "trusted"}}})
                if "'" not in name and '"' not in name:
                    # No double quotes or escapes: they do not survive the .cmd launcher on Windows.
                    self.assertNotIn('"', value)

    def test_other_definitions_get_no_folder_arguments(self):
        with tempfile.TemporaryDirectory() as tmp:
            for name, d in DEFINITIONS.items():
                if name == "codex":
                    continue
                self.assertEqual(d.folder_arguments(tmp), [], name)
            self.assertEqual(self._argv_of(DEFINITIONS["claude"], tmp)[1:],
                             [*DEFINITIONS["claude"].interactive_args(True),
                              *DEFINITIONS["claude"].settings_args(tmp)])

    def test_agy_settings_name_the_working_folder_only_on_the_interactive_screen(self):
        agy = DEFINITIONS["agy"]
        with tempfile.TemporaryDirectory() as tmp:
            work = Path(tmp) / "work"
            work.mkdir()

            def written(**kwargs):
                args = agy.settings_args(str(work), **kwargs)
                self.assertEqual(args[0], agy.settings_option)
                return json.loads(Path(args[1]).read_text(encoding="utf-8"))

            plain = written()
            self.assertEqual(plain, agy.settings)
            self.assertNotIn("trustedWorkspaces", plain)
            trusted = written(trust_folder=True)
            self.assertEqual(trusted["permissions"], agy.settings["permissions"])
            self.assertEqual(trusted["trustedWorkspaces"], [str(work.resolve())])

    def test_agent_gives_agy_the_settings_that_trust_the_working_folder(self):
        agy = DEFINITIONS["agy"]
        with tempfile.TemporaryDirectory() as tmp:
            work = Path(tmp) / "work"
            work.mkdir()
            argv = self._argv_of(agy, str(work))
            at = argv.index(agy.settings_option)
            given = json.loads(Path(argv[at + 1]).read_text(encoding="utf-8"))
            self.assertEqual(given["trustedWorkspaces"], [str(work.resolve())])
            self.assertIn("permissions", given)

    def test_only_agy_has_settings_that_name_the_working_folder(self):
        for name, d in DEFINITIONS.items():
            self.assertEqual(d.folder_settings is not None, name == "agy", name)
            self.assertEqual(d.folder_args is not None, name == "codex", name)

    def test_codex_answers_the_trust_question_of_a_git_repository(self):
        self.assertIn(("Trust this folder?", [ENTER]), list(DEFINITIONS["codex"].dialogs))

    def test_only_codex_waits_after_the_ready_screen(self):
        for name, d in DEFINITIONS.items():
            self.assertEqual(d.ready_settle, 3 if name == "codex" else 0, name)

    def test_agy_model_is_an_argument_of_the_interactive_screen(self):
        agy = DEFINITIONS["agy"]
        self.assertEqual(agy.model_args("claude-sonnet-5-5-medium"), ["--model", "claude-sonnet-5-5-medium"])
        for name, d in DEFINITIONS.items():
            self.assertEqual(d.model_args is not None, name == "agy", name)
        with tempfile.TemporaryDirectory() as tmp:
            work = Path(tmp) / "work"
            work.mkdir()
            argv = self._argv_of(agy, str(work), model="claude-sonnet-5-5-medium")
            self.assertEqual(argv[argv.index("--model") + 1], "claude-sonnet-5-5-medium")
            # After the interactive arguments, before the settings file.
            self.assertLess(argv.index("--model"), argv.index(agy.settings_option))
            self.assertNotIn("--model", self._argv_of(agy, str(work)))
            self.assertNotIn("--model", self._argv_of(DEFINITIONS["claude"], str(work), model="anything"))

    def test_context_passes_the_model_to_the_agent(self):
        with tempfile.TemporaryDirectory() as tmp:
            base = Path(tmp)
            agy = Context(definition=DEFINITIONS["agy"], base=base, binary="unused", listen="127.0.0.1:9",
                          result=Result(scenario="1-x", agent="agy"), model="claude-sonnet-5-5-medium")
            agent = agy.agent(agy.folder("work"))
            self.assertEqual(agent.model, "claude-sonnet-5-5-medium")
            self.assertIsNone(agent.adapter)
            kiro = Context(definition=DEFINITIONS["kiro"], base=base, binary="unused", listen="127.0.0.1:9",
                           result=Result(scenario="1-x", agent="kiro"), kiro_model="from-kiro")
            kiro_agent = kiro.agent(kiro.folder("kwork"))
            self.assertEqual(kiro_agent.model, "from-kiro")
            kiro.close()
            agy.close()


class AgentTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        # Cleanups run last-in first-out: registered first, the folder is removed after every
        # agent a test started has quit. On Windows, a folder that a running process uses as its
        # working folder cannot be removed.
        self.addCleanup(self.tmp.cleanup)

    def start(self, definition=None, **kwargs):
        """Start the fake agent, and end it at the end of the test even when the test fails:
        a terminal left open keeps its console (on Windows, its sockets) open."""
        a = Agent(definition or fake(**kwargs), self.tmp.name)
        self.addCleanup(a.quit)
        return a.start(timeout=30)

    def test_dialog_instruction_and_quit(self):
        a = self.start(dialog=True)
        reply = a.ask("Say hello.", timeout=20, settle=1)
        self.assertTrue(reply.complete, reply.text)
        reply = a.ask("Say hello slow.", timeout=20, settle=1)
        self.assertTrue(reply.complete, reply.text)
        term = a.term
        a.quit()
        self.assertFalse(term.alive())

    def test_the_trust_question_of_codex_is_answered_with_enter(self):
        screen_text = ("Folder access|/tmp/x|Trust this folder? Codex can read, edit, and run files here.|"
                       "Your trust decision will be saved.|> 1. Trust and continue|  2. Back to Agent Command Center")
        definition = dataclasses.replace(fake(), dialogs=DEFINITIONS["codex"].dialogs,
                                         env={"FAKE_DIALOG": screen_text})
        a = self.start(definition)
        reply = a.ask("Say hello.", timeout=20, settle=1)
        self.assertTrue(reply.complete, reply.text)
        a.quit()

    def test_permission_prompts_are_answered_and_counted(self):
        a = self.start()
        # Three prompts in a row, of which only the command line is redrawn.
        began = time.monotonic()
        reply = a.ask("Say hello after permission and permission and permission.", timeout=40, settle=1)
        self.assertTrue(reply.complete, reply.text)
        self.assertEqual((reply.approvals, a.approvals), (3, 3))
        self.assertLess(time.monotonic() - began, 14)  # no prompt waited for the retry time
        reply = a.ask("Say hello.", timeout=20, settle=1)
        self.assertEqual((reply.approvals, a.approvals), (0, 3))
        a.quit()

    def test_the_same_command_asked_for_in_a_row_is_answered_each_time_without_the_retry(self):
        a = self.start()
        # Three prompts with the same lines; between them, only lines outside the prompt change.
        began = time.monotonic()
        reply = a.ask("Say hello after twin and twin and twin.", timeout=40, settle=1)
        self.assertTrue(reply.complete, reply.text)
        self.assertEqual(reply.approvals, 3)
        self.assertLess(time.monotonic() - began, 14)  # no prompt waited for the retry time
        a.quit()

    def test_an_answered_prompt_that_stays_a_while_is_answered_once(self):
        a = self.start()
        # The prompt stays 5 seconds after the answer (longer than the settle time of prompts),
        # with only symbols drawn meanwhile.
        reply = a.ask("Say hello after linger.", timeout=30, settle=1)
        self.assertTrue(reply.complete, reply.text)
        self.assertEqual(reply.approvals, 1)
        a.quit()

    def test_copilot_path_access_is_allowed_and_the_same_question_elsewhere_is_not(self):
        d = Definition(**{**fake().__dict__, "approvals": DEFINITIONS["copilot"].approvals})
        a = self.start(d)
        reply = a.ask("Say hello after pathaccess.", timeout=20, settle=1)
        self.assertTrue(reply.complete, reply.text)
        self.assertEqual(reply.approvals, 1)
        # The same question under another title is not a prompt of the definition.
        reply = a.ask("Say hello after urlaccess.", timeout=4, settle=1)
        self.assertFalse(reply.complete)
        self.assertEqual(reply.approvals, 0)
        a.quit()

    def test_a_prompt_that_stays_is_answered_once_and_the_timeout_holds(self):
        a = self.start()
        began = time.monotonic()
        reply = a.ask("This one is stuck.", timeout=5, settle=1)
        self.assertFalse(reply.complete)
        self.assertEqual(reply.approvals, 1)
        self.assertLess(time.monotonic() - began, 15)
        a.quit()

    def test_reply_is_not_complete_while_busy(self):
        a = self.start()
        reply = a.ask("Say hello and pause.", timeout=30, settle=1)
        self.assertTrue(reply.complete, reply.text)
        # The word came 3 seconds before the work ended: the reply covers the work.
        self.assertIn("LATEWORK", reply.text)
        a.quit()

    def test_reply_waits_for_the_done_text(self):
        d = Definition(**{**fake().__dict__, "done": ["Worked for"]})
        a = self.start(d)
        reply = a.ask("Say hello and delay.", timeout=30, settle=1)
        self.assertTrue(reply.complete, reply.text)
        self.assertIn("LATEWORK", reply.text)
        self.assertGreaterEqual(reply.seconds, 3)
        a.quit()

    def test_without_the_done_text_the_reply_settles_early(self):
        a = self.start()
        reply = a.ask("Say hello and delay.", timeout=30, settle=1)
        self.assertTrue(reply.complete, reply.text)
        self.assertLess(reply.seconds, 3)
        a.quit()

    def test_done_text_that_never_appears_is_not_complete(self):
        d = Definition(**{**fake().__dict__, "done": ["a text it never shows"]})
        a = self.start(d)
        reply = a.ask("Say hello.", timeout=4, settle=1)
        self.assertFalse(reply.complete)
        a.quit()

    def test_done_text_of_an_earlier_instruction_does_not_count(self):
        d = Definition(**{**fake().__dict__, "done": ["Worked for"]})
        a = self.start(d)
        self.assertTrue(a.ask("Say hello and delay.", timeout=30, settle=1).complete)
        reply = a.ask("Say hello and delay.", timeout=30, settle=1)
        self.assertTrue(reply.complete, reply.text)
        self.assertGreaterEqual(reply.seconds, 3)
        a.quit()

    def test_done_text_above_the_reply_counts_after_the_instruction(self):
        d = Definition(**{**fake().__dict__, "done": ["Worked for"]})
        a = self.start(d)
        self.assertTrue(a.ask("Say hello and delay.", timeout=30, settle=1).complete)
        reply = a.ask("Say hello workedfirst.", timeout=15, settle=1)
        self.assertTrue(reply.complete, reply.text)
        # Only the earlier instruction's done text is on the screen: not complete.
        reply = a.ask("Say hello.", timeout=4, settle=1)
        self.assertFalse(reply.complete)
        a.quit()

    def test_busy_until_the_timeout_is_not_complete(self):
        d = fake()
        d = Definition(**{**d.__dict__, "busy": ["Fake Agent"]})  # a text that stays on the screen
        a = self.start(d)
        reply = a.ask("Say hello.", timeout=4, settle=1)
        self.assertFalse(reply.complete)
        a.quit()

    def test_no_reply_times_out(self):
        a = self.start()
        began = time.monotonic()
        reply = a.ask("never reply", timeout=3, settle=1)
        self.assertFalse(reply.complete)
        self.assertLess(time.monotonic() - began, 10)
        a.quit()

    def test_not_ready(self):
        d = fake()
        d = Definition(**{**d.__dict__, "ready": ["a text it never shows"]})
        a = Agent(d, self.tmp.name)
        with self.assertRaises(AgentNotReady):
            a.start(timeout=6)
        self.assertIsNone(a.term)  # the CLI was ended

    def _late_trust(self, delay: str, ready_settle: float) -> Definition:
        return dataclasses.replace(fake(), dialogs=[("Trust this folder?", [ENTER])],
                                   ready_settle=ready_settle, env={"FAKE_LATE_TRUST": delay})

    def test_a_trust_question_one_second_after_ready_is_answered(self):
        a = self.start(self._late_trust("1", 3))
        self.assertIn("late-trust-answered", a.term.text())
        reply = a.ask("Say hello.", timeout=20, settle=1)
        self.assertTrue(reply.complete, reply.text)
        a.quit()

    def test_ready_settle_answers_a_trust_question_drawn_after_the_ready_screen(self):
        # The ready text is accepted after 2s of quiet, and the question is drawn 3.5s after
        # the ready line, so it is not on screen at that look. ready_settle (3s) is what sees it.
        a = self.start(self._late_trust("3.5", 3))
        self.assertIn("late-trust-answered", a.term.text())
        reply = a.ask("Say hello.", timeout=20, settle=1)
        self.assertTrue(reply.complete, reply.text)
        a.quit()

    def test_the_settle_runs_when_the_ready_text_comes_just_before_the_deadline(self):
        # The ready text is accepted about 2 s after start, inside a 3 s timeout; the question
        # comes 3.5 s after the ready line. The settle still runs and answers it.
        a = Agent(self._late_trust("3.5", 3), self.tmp.name)
        self.addCleanup(a.quit)
        a.start(timeout=3)
        self.assertIn("late-trust-answered", a.term.text())

    def test_without_ready_settle_start_returns_at_the_ready_screen(self):
        # Same delay as the test above. With ready_settle 0 the harness returns when the ready
        # screen has gone quiet, before the question is drawn, and does not answer it.
        a = self.start(self._late_trust("3.5", 0))
        self.assertNotIn("Trust this folder?", a.term.text())
        self.assertNotIn("late-trust-answered", a.term.text())
        text = ""
        deadline = time.monotonic() + 8
        while time.monotonic() < deadline:
            text = a.term.text()
            if "Trust this folder?" in text:
                break
            time.sleep(0.1)
        self.assertIn("Trust this folder?", text)
        self.assertNotIn("late-trust-answered", text)


class VerifyRunTest(unittest.TestCase):
    def _main(self, argv):
        err = io.StringIO()
        with patch("sys.argv", ["verify.py", *argv]), patch("sys.stderr", err):
            code = verify.main()
        return code, err.getvalue()

    def test_model_option_is_parsed_and_rejected_for_a_cli_that_takes_none(self):
        models, error = verify._model_requests(["agy=one", "kiro=two", "agy=three"])
        self.assertEqual(error, "")
        self.assertEqual(models, {"agy": "three", "kiro": "two"})
        code, err = self._main(["run", "--server", "unused", "--model", "nope=x"])
        self.assertEqual(code, 2)
        self.assertIn("unknown agent", err)
        code, err = self._main(["run", "--server", "unused", "--model", "claude=haiku"])
        self.assertEqual(code, 2)
        self.assertIn("claude", err)
        self.assertIn("no model", err)
        code, err = self._main(["run", "--server", "unused", "--model", "agy"])
        self.assertEqual(code, 2)
        self.assertIn("NAME=MODEL", err)
        code, err = self._main(["run", "--server", "unused", "--stack-after", "0"])
        self.assertEqual(code, 2)
        self.assertIn("--stack-after", err)
        with tempfile.TemporaryDirectory() as tmp, patch("verify.shutil.which", return_value=None):
            code = verify.run(argparse.Namespace(
                out=tmp, server=sys.executable, test_server=None, agents="agy,kiro",
                scenarios="1", trial=1, listen="127.0.0.1:9", stack_after=1800,
                model=["agy=claude-sonnet-5-5-medium", "kiro=custom"]))
        self.assertEqual(code, 0)

    def test_stack_after_must_be_a_usable_number_of_seconds(self):
        for value in ("inf", "nan", "1e30", "-1"):
            code, err = self._main(["run", "--server", "unused", "--stack-after", value])
            self.assertEqual(code, 2, value)
            self.assertIn("--stack-after", err)

    def test_a_stack_file_that_cannot_be_opened_does_not_stop_the_scenario(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "missing" / "stack.txt"
            out = io.StringIO()
            with patch("sys.stdout", out):
                self.assertIsNone(verify._start_stack_dump(path, 10))
            self.assertIn("runs without it", out.getvalue())
            verify._end_stack_dump(path, None)  # nothing to end
            self.assertFalse(path.exists())

    def test_the_model_applies_to_a_one_shot_run(self):
        seen = {}

        def run(argv, timeout, **kwargs):
            seen["argv"] = list(argv)
            return subprocess.CompletedProcess(argv, 0, stdout="", stderr="")

        with tempfile.TemporaryDirectory() as tmp, patch("harness.terminal.run", side_effect=run):
            ctx = Context(definition=DEFINITIONS["agy"], base=Path(tmp), binary="unused", listen="127.0.0.1:9",
                          result=Result(scenario="6-x", agent="agy"), model="claude-sonnet-5-5-medium")
            unauthorized._one_shot(ctx, "awm_secret", "prompt", Path(tmp))
            ctx.close()
        argv = seen["argv"]
        self.assertEqual(argv[argv.index("--model") + 1], "claude-sonnet-5-5-medium")
        self.assertLess(argv.index("--model"), argv.index("-p"))

    def test_run_help_lists_model_and_stack_after(self):
        out = io.StringIO()
        with patch("sys.argv", ["verify.py", "run", "--help"]), patch("sys.stdout", out):
            with self.assertRaises(SystemExit) as raised:
                verify.main()
        self.assertEqual(raised.exception.code, 0)
        text = out.getvalue()
        self.assertIn("--model", text)
        self.assertIn("--stack-after", text)
        self.assertIn("1800", text)

    def _run_one(self, name, definition, scenario, model, title):
        seen = {}

        def function(ctx):
            seen["model"] = ctx.model
            seen["kiro_model"] = ctx.kiro_model

        with tempfile.TemporaryDirectory() as tmp, \
                patch.dict(verify.DEFINITIONS, {name: definition}), \
                patch.dict(verify.SCENARIOS, {"1": (title, function if scenario is None else scenario, ())}), \
                patch("verify.environment", return_value={"os": "test"}):
            code = verify.run(argparse.Namespace(
                out=tmp, server=sys.executable, test_server=None, agents=name,
                scenarios="1", trial=1, listen="127.0.0.1:9", stack_after=30, model=model))
            result_path = Path(tmp) / f"1-{title}" / name / "result.json"
            result = json.loads(result_path.read_text(encoding="utf-8"))
            # A scenario that ended before --stack-after leaves no stack.txt.
            self.assertFalse((result_path.parent / "stack.txt").exists())
        return code, seen, result

    def test_run_records_the_selected_model(self):
        agy = dataclasses.replace(DEFINITIONS["agy"], executable=sys.executable, local_agent_setup=True)
        code, seen, result = self._run_one("agy", agy, None, ["agy=claude-sonnet-5-5-medium"], "model")
        self.assertEqual(code, 0)
        self.assertEqual(seen, {"model": "claude-sonnet-5-5-medium", "kiro_model": ""})
        self.assertEqual(result["values"]["selected_model"], "claude-sonnet-5-5-medium")
        self.assertEqual(result["status"], "done")
        kiro = dataclasses.replace(DEFINITIONS["kiro"], executable=sys.executable)
        code, seen, result = self._run_one("kiro", kiro, None, ["kiro=custom-model"], "model")
        self.assertEqual(code, 0)
        self.assertEqual(seen, {"model": "", "kiro_model": "custom-model"})
        self.assertEqual(result["values"]["selected_model"], "custom-model")
        self.assertEqual(result["values"]["engine"], "V3")

    def test_a_stuck_scenario_writes_stack_txt_and_still_finishes(self):
        def stall(ctx):
            time.sleep(1.5)
            ctx.result.values["finished"] = True

        definition = dataclasses.replace(fake(), local_agent_setup=True)
        with tempfile.TemporaryDirectory() as tmp, \
                patch.dict(verify.DEFINITIONS, {"fake": definition}), \
                patch.dict(verify.SCENARIOS, {"1": ("stall", stall, ())}), \
                patch("verify.environment", return_value={"os": "test"}):
            code = verify.run(argparse.Namespace(
                out=tmp, server=sys.executable, test_server=None, agents="fake",
                scenarios="1", trial=1, listen="127.0.0.1:9", stack_after=0.4, model=None))
            stack = (Path(tmp) / "1-stall" / "fake" / "stack.txt").read_text(encoding="utf-8")
            result = json.loads((Path(tmp) / "1-stall" / "fake" / "result.json").read_text(encoding="utf-8"))
        self.assertEqual(code, 0)
        self.assertIn("Timeout", stack)
        self.assertIn("Thread", stack)
        self.assertIn("stall", stack)
        self.assertEqual(result["status"], "done")
        self.assertTrue(result["values"]["finished"])

    def test_result_folder_holds_result_json(self):
        with tempfile.TemporaryDirectory() as tmp:
            base = Path(tmp)
            result = Result(scenario="1-shutdown-notice", agent="codex", trial=2)
            folder = result.folder(base)
            self.assertEqual(folder, base / "1-shutdown-notice" / "codex" / "trial-2")
            self.assertTrue(folder.is_dir())
            self.assertEqual(result.write(base), folder / "result.json")


if __name__ == "__main__":
    unittest.main()
