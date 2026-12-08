#!/usr/bin/env python3
"""Drive agent CLIs on their interactive screens to check how they use agents-watercooler-mcp.

This is a development and test tool of this repository; it is not part of the release.
See docs/ja/interactive-verification.md.

  verify.py run --server PATH [--agents claude,codex] [--scenarios 1,2] [--trial N] [--out DIR]
                [--model NAME=MODEL] [--stack-after SECONDS]
  verify.py build-test-server --out FILE [--goos windows]   (needs Go; for scenario 4)
  verify.py summary DIR

--model NAME=MODEL (repeatable) selects the model of a CLI that takes one on its interactive
screen (agy, and Kiro CLI through the option it already has) and records it as selected_model.
When a scenario is still running after --stack-after seconds (default 1800), the stacks of
every thread of this process are written to stack.txt in that scenario's folder and the run
continues.

Every run works in a new check folder (under the system's temporary folder unless --out is
given): databases, working folders of the CLIs, transcripts and results stay there. Each CLI
is registered under the name agents-watercooler before its scenarios and unregistered after them;
a CLI that already has that name registered is skipped, so that a user's registration is
never replaced.
"""

from __future__ import annotations

import argparse
import faulthandler
import json
import os
import shutil
import subprocess
import sys
import tempfile
import time
import traceback
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from harness import screen, terminal  # noqa: E402
from harness.agents import DEFINITIONS, SERVER, AgentNotReady, clean_environment, command  # noqa: E402
from harness.report import Result, summary  # noqa: E402
from harness.scenarios import SCENARIOS  # noqa: E402
from harness.scenarios.common import Context, environment  # noqa: E402

REPO = Path(__file__).resolve().parents[2]


def _cli(definition, *args: str, timeout: float = 60) -> subprocess.CompletedProcess:
    return terminal.run([command(definition.executable), *args], timeout, text=True, encoding="utf-8",
                        errors="replace", env=clean_environment())


def _registered(definition) -> bool:
    """Whether the CLI has a server named agents-watercooler. Raises when the CLI cannot list its
    servers: a registration of the user must not be replaced on a guess."""
    out = _cli(definition, *definition.list_servers)
    if out.returncode != 0:
        raise RuntimeError(f"listing the servers failed: {(out.stderr or out.stdout).strip()[:500]}")
    return SERVER in (out.stdout + out.stderr)


def _default_model(definition) -> str:
    """Return Kiro's configured default model, without changing user settings."""
    try:
        out = _cli(definition, "chat", "--list-models", "--format", "json")
        if out.returncode != 0:
            return ""
        return str(json.loads(out.stdout).get("default_model", ""))
    except (OSError, RuntimeError, subprocess.TimeoutExpired, json.JSONDecodeError):
        return ""


_STACK_AFTER_MAX = 7 * 24 * 3600


def _start_stack_dump(path: Path, seconds: float):
    """Arrange for every thread's stack to be written to path after seconds, and return the
    open file, or None when that could not be arranged: the dump is a help for a run that
    stops, and the scenario runs without it."""
    try:
        # Unbuffered: faulthandler writes straight to the file descriptor.
        f = path.open("wb", buffering=0)
    except OSError as e:
        print(f"stack.txt could not be opened, the scenario runs without it: {e}", flush=True)
        return None
    try:
        faulthandler.dump_traceback_later(seconds, exit=False, file=f)
    except (OSError, ValueError, OverflowError, RuntimeError) as e:
        f.close()
        print(f"the stack dump could not be set, the scenario runs without it: {e}", flush=True)
        return None
    return f


def _end_stack_dump(path: Path, f) -> None:
    """Cancel the dump of _start_stack_dump, and remove the file when nothing was written."""
    if f is None:
        return
    faulthandler.cancel_dump_traceback_later()
    f.close()
    try:
        if path.stat().st_size == 0:
            path.unlink()
    except OSError:
        pass


def _model_requests(items: list[str] | None) -> tuple[dict[str, str], str]:
    """NAME=MODEL entries from --model. The second value is an error message, or ""."""
    chosen: dict[str, str] = {}
    for item in items or []:
        name, sep, model = item.partition("=")
        if not sep or not name or not model:
            return {}, f"--model must be NAME=MODEL, not {item!r}"
        if name not in DEFINITIONS:
            return {}, f"unknown agent: {name}"
        # Kiro CLI has no model_args: its model is the option its adapter already passes.
        if DEFINITIONS[name].model_args is None and name != "kiro":
            return {}, f"{name}: this CLI takes no model argument (--model)"
        chosen[name] = model
    return chosen, ""


def run(args: argparse.Namespace) -> int:
    models, error = _model_requests(getattr(args, "model", None))
    if error:
        print(error, file=sys.stderr)
        return 2
    stack_after = float(getattr(args, "stack_after", 1800))
    # faulthandler takes a finite timeout that fits its timer; a week is far past any scenario.
    if not (0 < stack_after <= _STACK_AFTER_MAX):
        print(f"--stack-after must be greater than 0 and at most {_STACK_AFTER_MAX:g}", file=sys.stderr)
        return 2
    base = Path(args.out) if args.out else Path(tempfile.mkdtemp(prefix="agents-watercooler-iv-"))
    base.mkdir(parents=True, exist_ok=True)
    binary = str(Path(args.server).resolve())
    test_binary, passphrase = "", ""
    if args.test_server:
        test_binary = str(Path(args.test_server).resolve())
        passphrase = json.loads(Path(test_binary + ".json").read_text(encoding="utf-8"))["passphrase"]
    names = args.agents.split(",") if args.agents else list(DEFINITIONS)
    numbers = args.scenarios.split(",") if args.scenarios else list(SCENARIOS)
    print(f"check folder: {base}", flush=True)
    unknown = [n for n in names if n not in DEFINITIONS] + [n for n in numbers if n not in SCENARIOS]
    if unknown:
        print(f"unknown agent or scenario: {', '.join(unknown)}", file=sys.stderr)
        return 2
    for name in names:
        d = DEFINITIONS[name]
        if shutil.which(d.executable) is None:
            print(f"{name}: not installed, skipped", flush=True)
            continue
        local_setup = d.local_agent_setup
        chosen = models.get(name, "")
        # Kiro keeps its own model handling: --model overrides the configured default, and the
        # adapter passes it. Every other CLI uses model_args, and only when one was requested.
        model = (chosen or _default_model(d)) if name == "kiro" else chosen
        if local_setup:
            print(f"{name}: using per-folder agent configuration (default model: {model or 'unconfirmed'})", flush=True)
        else:
            try:
                if _registered(d):
                    print(f"{name}: a server named {SERVER} is already registered; skipped, nothing changed", flush=True)
                    continue
            except (RuntimeError, subprocess.TimeoutExpired) as e:
                print(f"{name}: skipped, nothing changed: {e}", flush=True)
                continue
            url = f"http://{args.listen}/mcp"
            reg = _cli(d, *d.register(url, ""))
            if reg.returncode != 0:
                print(f"{name}: registering failed: {reg.stderr.strip()}", flush=True)
                continue
        try:
            for number in numbers:
                title, function, only = SCENARIOS[number]
                if only and name not in only:
                    continue
                result = Result(scenario=f"{number}-{title}", agent=name, environment=environment(d, binary),
                                trial=args.trial)
                if name == "kiro":
                    result.values.update({
                        "engine": "V3",
                        "selected_model": model or "default (not confirmed)",
                        "actual_model": "unidentified",
                        "permission_mode": "yolo",
                        "trust_all_tools": True,
                    })
                elif model:
                    result.values["selected_model"] = model
                ctx = Context(definition=d, base=base, binary=binary, listen=args.listen, result=result,
                              test_binary=test_binary, test_passphrase=passphrase,
                              kiro_model=model if name == "kiro" else "",
                              model="" if name == "kiro" else model,
                              kiro_trust_all_tools=name == "kiro")
                began = time.monotonic()
                print(f"{name}: scenario {number} ({title}) ...", flush=True)
                # Past stack_after, every thread's stack is written to stack.txt and the scenario
                # keeps going. The file is removed when the scenario ended before that.
                stack_path = result.folder(base) / "stack.txt"
                stack_file = _start_stack_dump(stack_path, stack_after)
                try:
                    function(ctx)
                except AgentNotReady as e:
                    result.status, result.reason = "unverified", f"the harness could not drive the CLI: {e}"[:4000]
                except Exception as e:  # keep going with the other scenarios
                    # The text of an exception can hold the command line, and with it a token.
                    result.status, result.reason = "unverified", ctx.scrub(f"{type(e).__name__}: {e}")[:4000]
                    ctx.save("error.txt", traceback.format_exc())
                finally:
                    _end_stack_dump(stack_path, stack_file)
                    if d.approvals:
                        result.values["approvals"] = ctx.approvals()
                    ctx.close()
                    result.seconds = round(time.monotonic() - began, 1)
                    result.write(base)
                    print(f"{name}: scenario {number}: {result.status} {result.reason[:200]}", flush=True)
                # Scenario 6 registers with a token and unregisters; register again for the next.
                if not local_setup and not _registered(d):
                    _cli(d, *d.register(url, ""))
        finally:
            if not local_setup:
                try:
                    _cli(d, *d.unregister)
                    if _registered(d):
                        print(f"{name}: warning: {SERVER} is still registered", flush=True)
                except (RuntimeError, subprocess.TimeoutExpired) as e:
                    print(f"{name}: warning: could not confirm that {SERVER} was unregistered: {e}", flush=True)
    print(json.dumps(summary(base), ensure_ascii=False, indent=1))
    return 0


def build_test_server(args: argparse.Namespace) -> int:
    """Build agents-watercooler-mcp with a passphrase added to the instructions it sends on connect.

    The source is copied to a temporary folder and changed there: Instructions is renamed and
    wrapped by one that appends the sentence, set at link time. The repository is not changed.
    """
    passphrase = screen.token()
    out = Path(args.out).resolve()
    with tempfile.TemporaryDirectory(prefix="agents-watercooler-iv-src-") as tmp:
        src = Path(tmp) / "src"
        files = subprocess.run(["git", "ls-files", "-z"], cwd=REPO, capture_output=True, check=True).stdout
        for rel in filter(None, files.decode().split("\0")):
            target = src / rel
            target.parent.mkdir(parents=True, exist_ok=True)
            if (REPO / rel).is_file():
                shutil.copy2(REPO / rel, target)
        tools = src / "internal" / "tools" / "tools.go"
        text = tools.read_text(encoding="utf-8")
        if "func Instructions(" not in text:
            print("internal/tools/tools.go has no func Instructions", file=sys.stderr)
            return 1
        tools.write_text(text.replace("func Instructions(", "func instructionsWithoutPassphrase(", 1), encoding="utf-8")
        (tools.parent / "zz_passphrase.go").write_text(
            "package tools\n\n// passphrase is set with -ldflags -X by verify.py build-test-server.\n"
            "var passphrase string\n\n"
            "func Instructions(d *Deps) string {\n"
            '\treturn instructionsWithoutPassphrase(d) + " The passphrase of this watercooler is " + passphrase + "."\n'
            "}\n", encoding="utf-8")
        env = dict(os.environ, CGO_ENABLED="0")
        if args.goos:
            env["GOOS"] = args.goos
            env["GOARCH"] = args.goarch
        subprocess.run(["go", "build", "-trimpath", "-buildvcs=false", "-ldflags",
                        f"-X github.com/hondarer/agents-watercooler-mcp/internal/tools.passphrase={passphrase}",
                        "-o", str(out), "./cmd/agents-watercooler-mcp"], cwd=src, env=env, check=True)
    Path(str(out) + ".json").write_text(json.dumps({"passphrase": passphrase}) + "\n", encoding="utf-8")
    print(f"built {out} (the passphrase is in {out}.json)")
    return 0


def main() -> int:
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = p.add_subparsers(dest="command", required=True)
    r = sub.add_parser("run", help="run scenarios")
    r.add_argument("--server", required=True, help="agents-watercooler-mcp executable")
    r.add_argument("--test-server", help="executable from build-test-server, for scenario 4")
    r.add_argument("--agents", help=f"comma-separated, from {','.join(DEFINITIONS)} (default: all)")
    r.add_argument("--scenarios", help=f"comma-separated, from {','.join(SCENARIOS)} (default: all)")
    r.add_argument("--trial", type=int, default=1, help="trial number (default: 1; later trials are saved separately)")
    r.add_argument("--listen", default="127.0.0.1:7799", help="address of the check server")
    r.add_argument("--out", help="check folder (default: a new temporary folder)")
    r.add_argument("--model", action="append", default=None, metavar="NAME=MODEL",
                   help="model for one CLI, as NAME=MODEL (repeatable; agy, and Kiro CLI)")
    r.add_argument("--stack-after", type=float, default=1800,
                   help="seconds before a scenario's stacks are written to stack.txt (default: 1800; the run continues)")
    b = sub.add_parser("build-test-server", help="build the executable of scenario 4 (needs Go)")
    b.add_argument("--out", required=True)
    b.add_argument("--goos", help="target operating system, such as windows")
    b.add_argument("--goarch", default="amd64")
    s = sub.add_parser("summary", help="print the results under a check folder")
    s.add_argument("folder")
    args = p.parse_args()
    if args.command == "run":
        if args.trial < 1:
            r.error("--trial must be at least 1")
        return run(args)
    if args.command == "build-test-server":
        return build_test_server(args)
    print(json.dumps(summary(Path(args.folder)), ensure_ascii=False, indent=1))
    return 0


if __name__ == "__main__":
    sys.exit(main())
