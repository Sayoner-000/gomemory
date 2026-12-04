#!/usr/bin/env python3
"""Conduce Codex interactivo en un PTY para la sonda HCD-077.

Uso: drive_tui.py [--keys SECUENCIA] [--wait-payloads N] [--timeout S] PROMPT [args de codex...]

--keys: teclas que se envían tras arrancar la TUI y antes del prompt, con
escapes de Python (por ejemplo '\\x1b[Z' para Shift+Tab, o '/plan\\r').
Termina cuando payloads.ndjson tiene N líneas (o al agotar el tiempo).
"""
import argparse
import os
import pty
import select
import signal
import time

D = os.environ.get("HCD077_PROBE_DIR", "/tmp/hcd077-probe")
PAYLOADS = os.path.join(D, "payloads.ndjson")


def payload_count():
    if not os.path.exists(PAYLOADS):
        return 0
    with open(PAYLOADS) as f:
        return sum(1 for line in f if line.strip())


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--keys", default="")
    ap.add_argument("--wait-payloads", type=int, default=1)
    ap.add_argument("--timeout", type=float, default=60)
    ap.add_argument("prompt")
    ap.add_argument("codex_args", nargs=argparse.REMAINDER)
    a = ap.parse_args()
    keys = a.keys.encode().decode("unicode_escape").encode()

    env = dict(os.environ, CODEX_HOME=os.path.join(D, "codex-home"), HOME=os.path.join(D, "home"),
               PROBE_API_KEY="x", TERM="xterm-256color", HCD077_PROBE_DIR=D)
    cmd = ["codex", "--dangerously-bypass-hook-trust"] + a.codex_args
    start = payload_count()
    pid, fd = pty.fork()
    if pid == 0:
        os.chdir(os.path.join(D, "work"))
        os.execvpe(cmd[0], cmd, env)
    transcript = open(os.path.join(D, "tui.log"), "ab")
    t0 = time.time()
    stage = 0
    while time.time() - t0 < a.timeout:
        r, _, _ = select.select([fd], [], [], 0.3)
        if r:
            try:
                data = os.read(fd, 65536)
            except OSError:
                break
            if not data:
                break
            transcript.write(data)
            if b"\x1b[6n" in data:
                os.write(fd, b"\x1b[1;1R")
        el = time.time() - t0
        # 0-6 s: acepta pantallas iniciales con Enter; luego teclas; luego el prompt.
        if stage < 3 and el > 2 + stage * 2:
            os.write(fd, b"\r")
            stage += 1
        elif stage == 3 and el > 9:
            if keys:
                os.write(fd, keys)
            stage = 4
        elif stage == 4 and el > 11:
            os.write(fd, a.prompt.encode())
            time.sleep(0.3)
            os.write(fd, b"\r")
            stage = 5
        if stage == 5 and payload_count() - start >= a.wait_payloads:
            time.sleep(3)
            break
    transcript.flush()
    os.kill(pid, signal.SIGTERM)
    time.sleep(1)
    try:
        os.kill(pid, signal.SIGKILL)
    except ProcessLookupError:
        pass
    try:
        os.waitpid(pid, 0)
    except ChildProcessError:
        pass
    print("payloads", payload_count() - start)


if __name__ == "__main__":
    main()
