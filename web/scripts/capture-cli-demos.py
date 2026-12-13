#!/usr/bin/env python3
"""Capture the real output of bin/explain for the website's /cli/ page.

The page never invents output: everything it shows comes from
web/src/data/cli-demos.json, which this script writes by running the built
binary (`just build`). Only `explain` itself is run; the example command lines
it prints are never executed.

Usage (from the repository root, after `just build`):

    python3 web/scripts/capture-cli-demos.py          # rewrite the JSON
    python3 web/scripts/capture-cli-demos.py --check  # exit 1 if it is stale

`--check` is what the browser tests run, so a change to the CLI's output or key
help that is not reflected on the page fails the tests. Standard library only.
The terminal screens come from running `explain browse` in a pseudo-terminal
and replaying its output through the small screen model below.
"""

import fcntl
import json
import os
import pty
import re
import select
import struct
import subprocess
import sys
import tempfile
import termios
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
BINARY = ROOT / "bin" / "explain"
OUTPUT = ROOT / "web" / "src" / "data" / "cli-demos.json"

# Each demo is one command a visitor could type. `argv` is what is really run
# (always with --no-probe, so the text does not depend on the machine that
# captured it); `shown` is the command line the page offers for copying.
# `head` mimics a trailing `| head -n N` and `grep` a trailing `| grep -m 1 TEXT`.
# JSON output starts with the content revision, which changes with every edit
# to the Markdown, so it is never shown. `color` captures with ANSI colors.
DEMOS = [
    {"id": "help", "lookup": False, "shown": "explain --help", "argv": ["--help"]},
    {"id": "examples", "shown": "explain xargs", "argv": ["xargs"], "color": True},
    {"id": "option-gnu", "shown": "explain sed --implementation gnu --option=-i",
     "argv": ["sed", "--implementation", "gnu", "--option=-i"]},
    {"id": "option-apple", "shown": "explain sed --implementation apple --option=-i",
     "argv": ["sed", "--implementation", "apple", "--option=-i"]},
    {"id": "option-busybox", "shown": "explain sed --implementation busybox --option=-i",
     "argv": ["sed", "--implementation", "busybox", "--option=-i"]},
    {"id": "width", "shown": "explain sed --implementation gnu --option=-i --width 40",
     "argv": ["sed", "--implementation", "gnu", "--option=-i", "--width", "40"]},
    {"id": "json", "shown": "explain sed --implementation gnu --option=-i --format json | grep -m 1 '\"summary\"'",
     "argv": ["sed", "--implementation", "gnu", "--option=-i", "--format", "json"], "grep": '"summary"'},
    {"id": "details", "shown": "explain sed --implementation gnu --details | head -n 4",
     "argv": ["sed", "--implementation", "gnu", "--details"], "head": 4},
    {"id": "glossary", "lookup": False, "shown": "explain glossary pipe", "argv": ["glossary", "pipe"]},
    {"id": "learn", "lookup": False, "shown": "explain learn | head -n 6", "argv": ["learn"], "head": 6},
    {"id": "usage-piped", "lookup": False, "shown": "explain | head -n 4", "argv": [], "head": 4},
    {"id": "browse-no-terminal", "lookup": False, "shown": "explain browse < /dev/null", "argv": ["browse"]},
]

COLS, ROWS = 100, 20
SEARCH = "replace text in a file"
# The start screen lists examples in an order that may change, so only its
# prompt line and key help line are kept.


def clean_env(color):
    env = {
        "PATH": os.environ.get("PATH", "/usr/bin:/bin"),
        "EXPLAIN_NO_PAGER": "1",
        "EXPLAIN_NO_UPDATE_CHECK": "1",  # no network and no update hint in the captured screens
        # The default order of lists is random; the captured search screen depends on it.
        "EXPLAIN_ORDER": "popularity",
        "TERM": "xterm-256color",
    }
    if not color:
        env["NO_COLOR"] = "1"
    return env


def run_demo(demo):
    argv = [str(BINARY), *demo["argv"]]
    if demo.get("lookup", True):
        argv.append("--no-probe")
    if demo.get("color"):
        argv += ["--color", "always"]
    proc = subprocess.run(
        argv, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT, env=clean_env(demo.get("color")),
    )
    text = proc.stdout.decode("utf-8")
    status = proc.returncode
    if "grep" in demo:
        text = next((l for l in text.splitlines(keepends=True) if demo["grep"] in l), "")
        status = 0
    if "head" in demo:
        text = "".join(text.splitlines(keepends=True)[: demo["head"]])
        status = 0
    return {"id": demo["id"], "command": demo["shown"], "status": status, "output": text}


CSI = re.compile(r"\x1b\[([0-9;?<>=]*)([ -/]*)([@-~])")


def render_screen(data, cols, rows):
    """Replay terminal output on a cols x rows grid and return its text."""
    s = data.decode("utf-8", "replace")
    grid = [[" "] * cols for _ in range(rows)]
    top, bot = 0, rows - 1
    r = c = 0
    i = 0

    def scroll(n):
        for _ in range(n):
            del grid[top]
            grid.insert(bot, [" "] * cols)

    while i < len(s):
        ch = s[i]
        if ch == "\x1b":
            m = CSI.match(s, i)
            if not m:
                i += 2
                continue
            params, final = m.group(1), m.group(3)
            i = m.end()
            if params[:1] and params[:1] in "?<>=":
                continue
            nums = [int(x) if x else 0 for x in params.split(";")] if params else []
            a = nums[0] if nums and nums[0] else 1
            if final == "H":
                r = (nums[0] or 1) - 1 if nums else 0
                c = (nums[1] or 1) - 1 if len(nums) > 1 else 0
            elif final == "G":
                c = a - 1
            elif final == "d":
                r = min(rows - 1, a - 1)
            elif final == "C":
                c = min(cols - 1, c + a)
            elif final == "D":
                c = max(0, c - a)
            elif final == "A":
                r = max(0, r - a)
            elif final == "B":
                r = min(rows - 1, r + a)
            elif final == "S":
                scroll(a)
            elif final == "r":
                top = (nums[0] or 1) - 1 if nums else 0
                bot = (nums[1] or rows) - 1 if len(nums) > 1 else rows - 1
                r = c = 0
            elif final == "X":
                for x in range(c, min(cols, c + a)):
                    grid[r][x] = " "
            elif final == "K":
                mode = nums[0] if nums else 0
                if mode == 0:
                    for x in range(c, cols):
                        grid[r][x] = " "
                elif mode == 1:
                    for x in range(0, min(cols, c + 1)):
                        grid[r][x] = " "
                else:
                    grid[r] = [" "] * cols
            elif final == "J":
                mode = nums[0] if nums else 0
                if mode in (2, 3):
                    grid = [[" "] * cols for _ in range(rows)]
                elif mode == 0:
                    for x in range(c, cols):
                        grid[r][x] = " "
                    for y in range(r + 1, rows):
                        grid[y] = [" "] * cols
            continue
        i += 1
        if ch == "\r":
            c = 0
        elif ch == "\n":
            if r == bot:
                scroll(1)
            else:
                r = min(rows - 1, r + 1)
        elif ch == "\b":
            c = max(0, c - 1)
        elif ch == "\t":
            c = min(cols - 1, (c // 8 + 1) * 8)
        elif ch >= " ":
            if c < cols:
                grid[r][c] = ch
            c += 1
    lines = ["".join(row).rstrip() for row in grid]
    while lines and not lines[-1]:
        lines.pop()
    return "\n".join(lines)


def session(args, steps):
    """Run `explain browse ARGS` in a pseudo-terminal, send each step's keys and
    return the screen text after each step settles."""
    home = tempfile.mkdtemp(prefix="explain-capture-")
    pid, fd = pty.fork()
    if pid == 0:
        # Size the terminal before the program starts, so it never draws at another size.
        fcntl.ioctl(0, termios.TIOCSWINSZ, struct.pack("HHHH", ROWS, COLS, 0, 0))
        env = clean_env(False)
        env.update(HOME=home, XDG_CONFIG_HOME=home + "/config")
        os.execve(str(BINARY), [str(BINARY), "browse", *args], env)
    raw = b""

    def settle(first=0.5, quiet=0.8, limit=10.0):
        nonlocal raw
        start = last = time.time()
        while time.time() - start < limit:
            ready, _, _ = select.select([fd], [], [], 0.05)
            if ready:
                try:
                    chunk = os.read(fd, 65536)
                except OSError:
                    return
                if not chunk:
                    return
                raw += chunk
                last = time.time()
            elif time.time() - last > quiet and time.time() - start > first:
                return

    texts = []
    try:
        for keys in steps:
            for key in keys:
                os.write(fd, key.encode())
                time.sleep(0.02)
            settle(first=1.0 if not texts else 0.5)
            texts.append(render_screen(raw, COLS, ROWS))
        os.write(fd, b"\x1b\x1b\x1b")
        settle()
    finally:
        try:
            os.kill(pid, 15)
        except ProcessLookupError:
            pass
        os.waitpid(pid, 0)
        os.close(fd)
    return texts


def capture_tui():
    # The search is started from the command line (`explain browse WORDS`), so the
    # results are one full first frame, not the result of replaying typing.
    results, reference = session(SEARCH.split(), ["", "\t"])
    start, typing = session([], ["", "/"])
    return (
        [{"id": "results", "keys": "browse " + SEARCH, "text": results}],
        start.split("\n")[0],
        start.split("\n")[-1],
        reference.split("\n")[-1],
        typing.split("\n")[-1],
    )


def stable_capture():
    """Capture twice and accept only identical results, so a slow machine that
    is caught mid-redraw does not produce a half-drawn screen."""
    previous = capture_tui()
    for _ in range(4):
        current = capture_tui()
        if current == previous:
            return current
        previous = current
    sys.exit("explain browse did not draw the same screens twice in a row")


def tui_block():
    screens, prompt, help_line, reference_help, typing_help = stable_capture()
    return {"cols": COLS, "rows": ROWS, "search": SEARCH, "start_prompt": prompt,
            "help_line": help_line, "reference_help_line": reference_help, "typing_help_line": typing_help, "screens": screens}


def build():
    return {
        "generated_by": "web/scripts/capture-cli-demos.py (run `just cli-demos`); do not edit by hand",
        "demos": [run_demo(d) for d in DEMOS],
        "tui": tui_block(),
    }


def main():
    if not BINARY.exists():
        sys.exit("bin/explain is missing; run `just build` first")
    fresh = json.dumps(build(), ensure_ascii=False, indent=2) + "\n"
    if "--check" in sys.argv[1:]:
        current = OUTPUT.read_text(encoding="utf-8") if OUTPUT.exists() else ""
        if current != fresh:
            import difflib
            sys.stderr.writelines(list(difflib.unified_diff(
                current.splitlines(keepends=True), fresh.splitlines(keepends=True),
                "committed", "captured", n=1))[:80])
            sys.stderr.write(
                "web/src/data/cli-demos.json is out of date with bin/explain.\n"
                "Run `just build && just cli-demos`, review the diff and commit it.\n"
            )
            sys.exit(1)
        return
    OUTPUT.parent.mkdir(parents=True, exist_ok=True)
    OUTPUT.write_text(fresh, encoding="utf-8")
    print(f"Wrote {OUTPUT.relative_to(ROOT)}")


if __name__ == "__main__":
    main()
