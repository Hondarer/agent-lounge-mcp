"""What the harness knows about each agent CLI, and driving one CLI in a terminal.

A definition holds what differs between CLIs: the commands, the dialogs a fresh folder shows
at start-up and the keys that answer them, the text that shows the CLI is ready for an
instruction, and the keys that end it. Where a value differs between operating systems, the
definition holds one per system. Update a definition when a new CLI version changes its
screen; the checks themselves (scenarios) do not change.

Permissions are given up front by options where a CLI has an option that is narrow enough.
Where it has none (the shell commands of Copilot CLI), the definition lists the permission
prompt and the keys that allow it (approvals); the prompt is answered while a reply is awaited,
and the number of answers is part of the reply. The start-up dialogs answered here are the
trust of the working folder and offers to change the terminal setup.

When a new CLI version changes its screen, these values of its definition may need an update:
ready (ready for an instruction), dialogs, approvals, busy (shown only while the CLI works: a
reply is not complete while it shows) and clear_keys (empty the input field).
"""

from __future__ import annotations

import json
import os
import shutil
import time
from dataclasses import dataclass, field
from pathlib import Path
from typing import Callable, Sequence

from . import screen
from .kiro import KiroAdapter
from .terminal import Terminal, TerminalClosed, open_terminal

SERVER = "agents-watercooler"  # the name the CLIs register the server under

DOWN, ENTER, ESC, CTRL_C, CTRL_D, CTRL_U = "\x1b[B", "\r", "\x1b", "\x03", "\x04", "\x15"

# Variables of the session running the harness that change how a CLI behaves (for example a
# Claude Code session marks its children, and an editor's terminal makes a CLI offer to change
# the editor's key bindings). They are removed from the environment of every CLI.
_INHERITED_PREFIXES = ("CLAUDE", "VSCODE_", "TERM_PROGRAM", "COPILOT_DEBUG", "WT_SESSION")


def command(executable: str) -> str:
    """The full path of an executable: on Windows, a CLI installed by npm is a .cmd file, which
    is found only with its extension."""
    return shutil.which(executable) or executable


def clean_environment(cwd: str | os.PathLike | None = None) -> dict[str, str]:
    """The environment for a CLI. For a CLI that starts in cwd, PWD names that folder: a
    process started in another folder otherwise inherits the PWD of the harness, and a shell
    command of the agent that reads $PWD reports (and asks permission for) the wrong folder."""
    env = {k: v for k, v in os.environ.items() if not k.upper().startswith(_INHERITED_PREFIXES)}
    if cwd is not None and os.name == "posix":
        env["PWD"] = os.path.abspath(cwd)
        env.pop("OLDPWD", None)
    return env


@dataclass(frozen=True)
class Definition:
    name: str  # short name, used in session names (iv-<name>)
    title: str  # product name for reports
    executable: str
    interactive: Sequence[str]  # arguments of the interactive screen, after executable
    one_shot: Callable[[str], Sequence[str]]  # arguments that run one instruction and exit
    register: Callable[[str, str], Sequence[str]]  # (url, token) -> arguments that add the server
    unregister: Sequence[str]
    list_servers: Sequence[str]
    ready: Sequence[str]  # any of these on the screen: ready for an instruction
    dialogs: Sequence[tuple[str, Sequence[str]]] = ()  # (text on the screen, keys that answer it)
    # Permission prompts answered while a reply is awaited: (text on the screen, keys that allow).
    # The text is the question line; lines before it, separated by line feeds, must stand on
    # the screen above the question (see _Prompts.ABOVE), for a question that other prompts
    # also ask.
    approvals: Sequence[tuple[str, Sequence[str]]] = ()
    # Texts the screen shows only while the CLI works on an instruction.
    busy: Sequence[str] = ()
    # Texts the CLI shows only after it finished an instruction. When given, a reply is complete
    # only after one of them appeared in the output after the completion word (a CLI may show
    # its busy text only for the first seconds of a long reply).
    done: Sequence[str] = ()
    # Keys that empty the input field, sent before an instruction is typed again.
    clear_keys: Sequence[str] = (CTRL_U,)
    # Start-up arguments that name the server and are valid only while it is registered. Codex
    # refuses to start ("invalid transport in mcp_servers.agents-watercooler") when its approval
    # setting for the server is given but no such server exists.
    registered_args: Sequence[str] = ()
    quit_keys: Sequence[str] = (CTRL_C, CTRL_C, CTRL_D)
    # Instruction files the CLI is documented or expected to read in its working folder.
    instruction_files: Sequence[str] = ()
    version: Sequence[str] = ("--version",)
    env: dict[str, str] = field(default_factory=dict)
    # A settings file the CLI takes with settings_option (written next to the working folder).
    settings: dict | None = None
    settings_option: str = "--settings"
    local_agent_setup: bool = False  # the CLI reads its MCP and permissions from the working folder
    # Start-up arguments of the interactive screen that depend on the working folder (its path).
    folder_args: Callable[[str], Sequence[str]] | None = None
    # Settings that name the working folder, added to the settings file of the interactive screen.
    folder_settings: Callable[[str], dict] | None = None
    # After the ready text is seen, wait until the output has been quiet for this many seconds
    # (at most four times as long) and look again, so a start-up dialog drawn only then is still
    # answered. 0 returns as soon as the ready text is on the screen, so a CLI that does not
    # need the wait does not start more slowly.
    ready_settle: float = 0
    # Arguments that name the model, added to the start-up arguments of the interactive screen
    # and of a one-shot run. None when this CLI has no such argument. Kiro CLI selects its
    # model through its adapter, not here.
    model_args: Callable[[str], list[str]] | None = None

    def interactive_args(self, registered: bool = True) -> list[str]:
        """Arguments of the interactive screen; the server-dependent ones only when registered."""
        return [*(self.registered_args if registered else ()), *self.interactive]

    def folder_arguments(self, cwd: str) -> list[str]:
        """The start-up arguments of the interactive screen that name the working folder."""
        return list(self.folder_args(cwd)) if self.folder_args else []

    def one_shot_args(self, prompt: str, registered: bool = True) -> list[str]:
        """Arguments that run one instruction. The server-dependent options go before the prompt."""
        args = list(self.one_shot(prompt))
        if registered and self.registered_args:
            at = args.index(prompt) if prompt in args else len(args)
            args[at:at] = self.registered_args
        return args

    def settings_args(self, cwd: str, trust_folder: bool = False) -> list[str]:
        """Write the settings file for a run in cwd, and return the options that pass it.
        With trust_folder (the interactive screen), the settings that name the working folder
        are added to it."""
        extra = self.folder_settings(cwd) if trust_folder and self.folder_settings else {}
        if self.settings is None and not extra:
            return []
        path = Path(cwd).resolve().parent / f".{self.name}-settings.json"
        path.write_text(json.dumps({**(self.settings or {}), **extra}), encoding="utf-8")
        return [self.settings_option, str(path)]


def _claude_register(url: str, token: str) -> list[str]:
    args = ["mcp", "add", "--transport", "http", "--scope", "user", SERVER, url]
    return args + (["--header", f"Authorization: Bearer {token}"] if token else [])


def _codex_register(url: str, token: str) -> list[str]:
    args = ["mcp", "add", SERVER, "--url", url]
    return args + (["--bearer-token-env-var", "AGENTS_WATERCOOLER_TOKEN"] if token else [])


def _copilot_register(url: str, token: str) -> list[str]:
    args = ["mcp", "add", "--transport", "http", SERVER, url]
    return args + (["--header", f"Authorization: Bearer {token}"] if token else [])


def _grok_register(url: str, token: str) -> list[str]:
    args = ["mcp", "add", "--transport", "http", SERVER, url]
    return args + (["-H", f"Authorization: Bearer {token}"] if token else [])


def _agy_trust(cwd: str) -> dict:
    """Trust the working folder for this run only. agy asks "Do you trust the contents of this
    project?" in a folder that is not trusted and, once answered, adds the folder to
    trustedWorkspaces in its settings.json. The same key in the settings given with --settings,
    which agy does not save, makes the question unnecessary and writes nothing (observed with
    agy 1.5.25)."""
    return {"trustedWorkspaces": [str(Path(cwd).resolve())]}


def _agy_register(url: str, token: str) -> list[str]:
    args = ["mcp", "add", "--type", "http"]
    return args + (["--header", f"Authorization: Bearer {token}"] if token else []) + [SERVER, url]


def _agy_model(model: str) -> list[str]:
    """agy's interactive screen takes the model as --model."""
    return ["--model", model]


# Unquoted: Codex reads a value that is not TOML as a string, and quotes do not survive the
# .cmd launcher of Codex on Windows.
_CODEX_APPROVE = f"mcp_servers.{SERVER}.default_tools_approval_mode=approve"

def _codex_trust(cwd: str) -> list[str]:
    """Trust the working folder for this run only. Codex asks "Trust this folder?" in a new Git
    repository and, once answered, writes the folder into the user's config.toml. A project table
    given as an inline table makes the question unnecessary and writes nothing (observed with
    Codex 0.174.0); the dotted form projects."<path>".trust_level does not. The path is written
    as a TOML literal string, which needs no double quotes or escapes: those do not survive the
    .cmd launcher of Codex on Windows, and Codex then reads the whole value as a string. A path
    with a single quote cannot be a literal string and is written as a basic string."""
    path = str(Path(cwd).resolve())
    key = f"'{path}'" if "'" not in path and path.isprintable() else json.dumps(path, ensure_ascii=False)
    return ["-c", f"projects={{{key}={{trust_level='trusted'}}}}"]


# Codex shows an update prompt at start-up when a newer version exists. The harness answers start-up
# screens, which made Codex update itself in the middle of a check, so the interactive screen
# starts with the update check off.
_CODEX_NO_UPDATE_CHECK = "check_for_update_on_startup=false"

DEFINITIONS: dict[str, Definition] = {d.name: d for d in [
    Definition(
        name="claude", title="Claude Code", executable="claude",
        interactive=["--allowedTools", f"mcp__{SERVER}", "Write", "Read", "Edit"],
        # A shell command that the permission mode of the user does not allow shows this prompt
        # (1. Yes is selected). In the mode the check folders usually start in it does not show.
        # On Windows the heading names the PowerShell tool instead of Bash.
        approvals=[("Bash command\nDo you want to proceed?", [ENTER]),
                   ("PowerShell command\nDo you want to proceed?", [ENTER])],
        one_shot=lambda prompt: ["-p", prompt, "--allowedTools", f"mcp__{SERVER}"],
        register=_claude_register, unregister=["mcp", "remove", "--scope", "user", SERVER],
        list_servers=["mcp", "list"],
        ready=["? for shortcuts", "shift+tab to cycle", 'Try "'],
        dialogs=[("Yes, I trust this folder", [DOWN, ENTER])],
        instruction_files=["CLAUDE.md"],
        busy=["esc to interrupt"],
    ),
    Definition(
        name="codex", title="Codex", executable="codex",
        interactive=["-c", _CODEX_NO_UPDATE_CHECK, "--sandbox", "workspace-write", "--ask-for-approval", "never"],
        one_shot=lambda prompt: ["exec", "--skip-git-repo-check", "-s", "read-only", prompt],
        registered_args=["-c", _CODEX_APPROVE],
        # With --ask-for-approval on-request, a command that must run outside the sandbox asks
        # first. The "y" key chooses 1. Yes, proceed (once, not for the session).
        approvals=[("Would you like to run the following command?", ["y"])],
        register=_codex_register, unregister=["mcp", "remove", SERVER], list_servers=["mcp", "list"],
        ready=["Ask Codex to do anything", "? for shortcuts"],
        # "Trust this folder?" is the question of a Git repository. folder_args avoids it; it is
        # answered here when it still appears, and Codex then records the folder in config.toml.
        dialogs=[("Do you trust the contents of this directory", [ENTER]),
                 ("Yes, allow Codex to work in this folder", [ENTER]),
                 ("Trust this folder?", [ENTER])],
        folder_args=_codex_trust,
        # Codex 0.174.0 on Windows can draw a screen that already contains the ready text and
        # only afterwards ask "Trust this folder?" when the trust setting (folder_args) did not
        # take effect. Returning at the ready text would send the instruction to that question.
        # ready_settle keeps watching; other CLIs stay at 0 so their start is unchanged.
        ready_settle=3,
        instruction_files=["AGENTS.md"],
        busy=["esc to interrupt"],
        done=["Worked for"],
    ),
    Definition(
        name="copilot", title="Copilot CLI", executable="copilot",
        # Shell commands are not allowed by an option: for its profile the model runs commands
        # of its own choice (Get-Location, $env:USERNAME, git remote ...), which a list of
        # allowed commands does not cover, and allowing the whole shell would also allow what
        # the model never asked for. Each command's prompt is answered instead (approvals), and
        # the answers are counted. A command the model asks for still runs as the user who
        # runs the harness, in or outside the check folder. A command that reads or writes a
        # path outside the paths allowed for the session (such as cat /etc/hostname) asks
        # again for that path; it is allowed once (1. Yes is selected), not for the session.
        interactive=["--allow-tool", SERVER, "--allow-tool", "write"],
        approvals=[("Do you want to run this command?", [ENTER]),
                   ("Allow path access\nDo you want to allow this?", [ENTER])],
        busy=["ctrl+c interrupt"],
        one_shot=lambda prompt: ["-p", prompt, "--allow-tool", SERVER],
        register=_copilot_register, unregister=["mcp", "remove", SERVER], list_servers=["mcp", "list"],
        ready=["Type @ to mention", "shift+tab", "ctrl+c Exit", "/ commands"],
        dialogs=[("Yes, and remember this folder", [ENTER]), ("Set up terminal for multi-line", [ESC])],
        instruction_files=["AGENTS.md", ".github/copilot-instructions.md", "CLAUDE.md", "GEMINI.md"],
    ),
    Definition(
        name="grok", title="Grok", executable="grok",
        interactive=["--allow", f"mcp__{SERVER}"],
        one_shot=lambda prompt: ["-p", prompt, "--allow", f"mcp__{SERVER}"],
        # With --permission-mode default, a command asks first; the prompt has no question line,
        # so the selected answer stands for it (Yes, proceed: once, not for the session). The
        # selected mark is a filled circle on Linux and a bullet on Windows.
        approvals=[("(●) Yes, proceed", [ENTER]), ("(•) Yes, proceed", [ENTER])],
        register=_grok_register, unregister=["mcp", "remove", SERVER], list_servers=["mcp", "list"],
        ready=["Shift+Tab:mode", "Ctrl+x:shortcuts", "always-approve", "Resume session"],
        dialogs=[("Yes, I trust this folder", [ENTER]), ("Do you trust the contents of this directory", ["y"])],
        instruction_files=["AGENTS.md", "CLAUDE.md"],
        busy=["Ctrl+c:cancel"],
    ),
    Definition(
        name="agy", title="agy", executable="agy",
        interactive=[],
        one_shot=lambda prompt: ["-p", prompt],
        # With --mode accept-edits, a shell command asks first (1. Yes, run command is selected:
        # once, not for the conversation).
        approvals=[("Requesting permission for:\nRun this command?", [ENTER])],
        register=_agy_register, unregister=["mcp", "remove", SERVER], list_servers=["mcp", "list"],
        ready=["? for shortcuts"],
        dialogs=[("Yes, I trust this folder", [ENTER])],
        instruction_files=["GEMINI.md", "AGENTS.md"],
        busy=["esc to cancel"],
        settings={"permissions": {"allow": [f"mcp({SERVER}/*)"]}},
        folder_settings=_agy_trust,
        model_args=_agy_model,
    ),
    Definition(
        name="kiro", title="Kiro CLI", executable="kiro-cli",
        interactive=[], one_shot=lambda prompt: [],
        # Kiro reads the MCP server from a per-check custom agent, never the user-wide registry.
        register=lambda _url, _token: [], unregister=[], list_servers=[],
        ready=["ask a question or describe a task"],
        dialogs=[("Yes, I accept", [DOWN, ENTER])],
        instruction_files=["AGENTS.md"],
        local_agent_setup=True,
    ),
]}


class _Prompts:
    """Tells a new permission prompt from one that was answered and is still on the screen.

    A CLI that redraws only the lines that changed does not write the question of the next
    prompt again when it stands on the same line as the question before, so "written after
    the answer" cannot be the test, and "left the screen in between" is never true for two
    prompts in a row. The lines above the question (what is asked for: the command) tell the
    prompts apart.

    When the same command is asked for twice in a row (two calls made at once), the second
    prompt has the same lines as the first, and the CLI does not redraw the prompt at all: it
    writes only elsewhere (Copilot CLI writes a line about the remaining requests and the
    state of the first call). A prompt with the same lines counts again only when all of
    these hold: the visible rows outside the prompt differ from those at the time of the
    answer, the CLI wrote letters or digits after the answer, and then none for SETTLE
    seconds. Letters alone are not enough: a CLI may write while it leaves the answered
    prompt on the screen (rewriting what is already there), and a second answer would then
    go to whatever comes next. A changed screen alone is not enough either: a spinner of
    symbols outside the prompt changes the screen while the answered prompt stays. A CLI
    that does neither (the key was not taken, or it has not yet redrawn) gets the same
    answer again only after RETRY seconds.
    """

    RETRY = 15.0
    SETTLE = 2.0
    CONTEXT = 8  # lines above the question that belong to the prompt
    ABOVE = 16  # lines above the question in which the other lines of a text must stand

    def __init__(self, texts: Sequence[str], letters: Callable[[], int]):
        self._texts = list(texts)
        # The number of letters and digits the CLI has written so far. Quiet is measured on
        # these, not on every byte: a CLI that waits for input still moves or blinks its cursor.
        self._letters = letters
        self._last: tuple[str, str] | None = None  # the prompt answered last, and its lines
        self._outside: tuple[str, str] | None = None  # visible rows before and after that prompt
        self._at = 0.0  # when it was answered
        self._count = 0  # letters and digits written when last looked
        self._wrote: float | None = None  # when letters or digits were last seen after the answer

    def _find(self, display: str) -> tuple[tuple[str, str], tuple[str, str]] | None:
        lines = display.split("\n")
        for text in self._texts:
            *above, question = text.split("\n")
            for i, line in enumerate(lines):
                if question in line and all(any(a in l for l in lines[max(0, i - self.ABOVE):i]) for a in above):
                    start = max(0, i - self.CONTEXT)
                    prompt = text, "\n".join(lines[start:i + 1])
                    outside = "\n".join(lines[:start]), "\n".join(lines[i + 1:])
                    return prompt, outside
        return None

    def new(self, display: str) -> str | None:
        """The text of a prompt on the screen that still needs an answer, or None."""
        seen = self._find(display)
        if seen is None:
            self._last = None  # the answered prompt left the screen: the next one is new
            return None
        prompt, outside = seen
        if prompt != self._last:
            return prompt[0]
        now = time.monotonic()
        count = self._letters()
        if count != self._count:
            self._count, self._wrote = count, now
        if outside != self._outside and self._wrote is not None and now - self._wrote >= self.SETTLE:
            return prompt[0]  # the CLI took the key and drew elsewhere: the same command again
        if now - self._at >= self.RETRY:
            return prompt[0]  # the key may not have been taken
        return None

    def answered(self, display: str, text: str) -> None:
        """Call before the keys of the answer are sent."""
        seen = self._find(display)
        self._last, self._outside = seen if seen and seen[0][0] == text else (None, None)
        self._at, self._wrote = time.monotonic(), None
        self._count = self._letters()


class AgentNotReady(Exception):
    """The CLI did not become ready for an instruction."""


@dataclass
class Reply:
    complete: bool  # the completion word appeared and the screen settled
    text: str  # the screen and its history, then the plain output from the instruction on
    seconds: float
    approvals: int = 0  # permission prompts answered while waiting (see Definition.approvals)


class Agent:
    """One CLI running in a terminal."""

    def __init__(self, definition: Definition, cwd: str, extra_args: Sequence[str] = (),
                 env: dict[str, str] | None = None, adapter: KiroAdapter | None = None,
                 model: str = "", trust_all_tools: bool = False, registered: bool = True):
        self.d = definition
        self.cwd = cwd
        self.extra_args = list(extra_args)
        self.env = env or {}
        self.adapter = adapter
        self.model = model
        self.trust_all_tools = trust_all_tools
        self.registered = registered  # whether the server is registered with the CLI
        self.term: Terminal | None = None
        self.approvals = 0  # permission prompts answered so far, over all instructions

    def start(self, timeout: float = 120) -> "Agent":
        """Start the interactive screen, answer the start-up dialogs, and wait until ready."""
        env = clean_environment(self.cwd)
        env.update(self.d.env)
        env.update(self.env)
        if self.adapter:
            env = self.adapter.environment(env)
            agent_args = self.adapter.interactive_args(model=self.model,
                                                       trust_all_tools=self.trust_all_tools)
        else:
            agent_args = [*self.d.interactive_args(self.registered), *self.d.folder_arguments(self.cwd)]
            # The model is an option of the interactive screen. Kiro's model is applied above,
            # through its adapter, and is not repeated here.
            if self.model and self.d.model_args:
                agent_args += list(self.d.model_args(self.model))
        self.term = open_terminal()
        # The environment replaces the inherited one, so that removed variables stay removed.
        settings = self.d.settings_args(self.cwd, trust_folder=True)
        self.term.start([command(self.d.executable), *agent_args, *settings, *self.extra_args], cwd=self.cwd, env=env,
                        inherit=False)
        deadline = time.monotonic() + timeout
        since = 0
        answered: set[str] = set()
        # Set once the ready text has been seen and ready_settle is still to elapse. A CLI can
        # draw that text and only then ask a start-up question (Codex asks "Trust this folder?"
        # after the ready screen when its trust setting did not apply).
        after_ready = False
        while time.monotonic() < deadline:
            if after_ready:
                self.term.wait_quiet(self.d.ready_settle, self.d.ready_settle * 4)
            else:
                self.term.wait_quiet(2, min(15, max(1, deadline - time.monotonic())))
            # The screen as it looks now, and the output since the last answer: a program may
            # leave a dialog on the screen for a moment after it was answered.
            text = self.term.display() + "\n" + self.term.text(since)
            dialog = next((d for d in self.d.dialogs if d[0] not in answered and screen.contains(text, d[0], 0)), None)
            if dialog:
                # Look for the next screen from here on: it may be drawn while the keys are sent.
                since = self.term.mark()
                for key in dialog[1]:
                    self.term.write(key)
                    time.sleep(0.7)
                answered.add(dialog[0])
                after_ready = False  # judge the ready text again after the answer
                continue
            if after_ready:
                if self.term.closed():
                    break  # the CLI ended while the screen settled
                return self  # nothing unanswered followed the ready text
            if any(screen.contains(text, r, 0) for r in self.d.ready):
                if self.d.ready_settle > 0:
                    after_ready = True
                    # The settle runs even when the ready text came just before the deadline,
                    # and the deadline then moves by at most the settle's own limit.
                    deadline = max(deadline, time.monotonic() + self.d.ready_settle * 4 + 1)
                    continue
                return self
            if self.term.closed():
                break
        last = self.term.text()[-2000:]
        # End the CLI: it holds the working folder, which cannot be deleted on Windows meanwhile.
        self.quit()
        raise AgentNotReady(f"{self.d.title} did not become ready; last output:\n{last}")

    def ask(self, instruction: str, timeout: float = 180, settle: float = 4) -> Reply:
        """Type an instruction that asks for the completion word, and wait for the reply.

        The reply is complete when the word appeared, then no output arrived for settle
        seconds, and the screen shows none of the texts of work in progress (busy): some CLIs
        show the word in their reasoning before they reply, and a CLI can pause its output for
        longer than settle while a tool runs. Permission prompts of the definition (approvals)
        are answered on the way and counted. When the definition lists texts shown after
        an instruction is finished (done), one of them must also have appeared in the output
        after the word: a line of an earlier instruction that is still on the screen does not
        count.
        """
        assert self.term
        word, ask = screen.completion()
        start = self.term.mark()
        began = time.monotonic()
        deadline = began + timeout
        prompts = _Prompts([text for text, _ in self.d.approvals], self.term.letters)
        approvals = 0
        found = complete = False
        try:
            # The lower-case token of the completion word shows that the instruction was typed.
            self.term.type_line(f"{instruction} {ask}", shown=word[len("IVDONE"):].lower(), clear=self.d.clear_keys)
            while not found and time.monotonic() < deadline:
                hit = self.term.wait_for([word], deadline - time.monotonic(), start=start, watch=prompts.new)
                if hit == word:
                    found = True
                elif hit:
                    approvals += self._approve(prompts, hit)
                else:
                    break
            if found:
                # At least one look after the word, also when it arrived just before the timeout.
                deadline = max(deadline, time.monotonic() + settle + 1)
            while found and not complete and time.monotonic() < deadline and not self.term.closed():
                quiet = self.term.wait_quiet(settle, max(settle + 1, deadline - time.monotonic()))
                now = self.term.display()
                hit = prompts.new(now)
                if hit:
                    approvals += self._approve(prompts, hit)
                elif quiet and not any(screen.contains(now, b, 0) for b in self.d.busy) and self._finished(start, word):
                    complete = True
                elif quiet:
                    time.sleep(1)  # still working without output: look again
        except TerminalClosed:
            complete = False  # the CLI ended while it was asked
        self.approvals += approvals
        return Reply(complete, self.term.transcript() + "\n" + self.term.text(start), time.monotonic() - began, approvals)

    def _finished(self, start: int, word: str) -> bool:
        """Whether the CLI shows it finished: no done texts are defined, or one of them was
        written after the last completion word, or after the instruction's own line, in the
        output from offset start (a value of mark).
        The text after the word is taken from the whole output of the instruction, as the done
        text may arrive in the same piece of output as the word. The last word counts, as a CLI
        that draws its whole screen again writes the lines above the word (an earlier
        instruction's done text) before it."""
        assert self.term
        if not self.d.done:
            return True
        written = self.term.text(start)
        at = written.rfind(word)
        if any(screen.contains(written[at + len(word):] if at >= 0 else written, t, 0) for t in self.d.done):
            return True
        # Codex 0.174.0 draws its done text above the reply when the reply ran a command (between
        # the command and the reply), and not after the word. A done text after this
        # instruction's own line counts too: that line holds the lower-case token of the word,
        # which no earlier instruction's line holds, so a done line of an earlier instruction
        # drawn again stays before it. The caller has also seen no busy text on the screen.
        token = word[len("IVDONE"):].lower()
        at = written.rfind(token)
        return at >= 0 and any(screen.contains(written[at + len(token):], t, 0) for t in self.d.done)

    def _approve(self, prompts: "_Prompts", prompt: str) -> int:
        """Answer a permission prompt that is on the screen. Returns the number answered (1)."""
        assert self.term
        prompts.answered(self.term.display(), prompt)
        keys = next(keys for text, keys in self.d.approvals if text == prompt)
        for key in keys:
            self.term.write(key)
            time.sleep(0.5)
        return 1

    def quit(self) -> None:
        if self.term:
            self.term.stop(self.d.quit_keys)
            self.term = None
