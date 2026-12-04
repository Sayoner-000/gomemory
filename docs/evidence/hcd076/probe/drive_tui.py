#!/usr/bin/env python3
"""Conduce Codex interactivo en un PTY hasta que el proveedor sintético recibe la salida de la herramienta."""
import os, pty, sys, time, json, select, signal

D = "/tmp/hcd076-probe"
LOG = os.path.join(D, "requests.ndjson")
env = dict(os.environ, CODEX_HOME=os.path.join(D, "codex-home"), PROBE_API_KEY="x", TERM="xterm-256color")
cmd = ["codex"] + sys.argv[1:]

def outputs():
    if not os.path.exists(LOG):
        return 0
    n = 0
    for l in open(LOG):
        for i in json.loads(l)["req"].get("input", []):
            if isinstance(i, dict) and i.get("type") == "function_call_output":
                n += 1
    return n

pid, fd = pty.fork()
if pid == 0:
    os.chdir(os.path.join(D, "work"))
    os.execvpe(cmd[0], cmd, env)
transcript = open(os.path.join(D, "tui.log"), "wb")
deadline = time.time() + 90
sent_enter = 0
while time.time() < deadline:
    r, _, _ = select.select([fd], [], [], 0.5)
    if r:
        try:
            data = os.read(fd, 65536)
        except OSError:
            break
        if not data:
            break
        transcript.write(data)
        # Responde a consultas de posición del cursor para que la TUI arranque.
        if b"\x1b[6n" in data:
            os.write(fd, b"\x1b[1;1R")
    # Acepta pantallas iniciales (confianza del directorio, avisos) con Enter, unas pocas veces.
    if sent_enter < 3 and time.time() > deadline - 85 + sent_enter * 4:
        os.write(fd, b"\r")
        sent_enter += 1
    if outputs() > 0:
        time.sleep(2)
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
print("function_call_outputs", outputs())
