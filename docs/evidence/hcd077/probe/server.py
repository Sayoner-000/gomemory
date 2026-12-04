#!/usr/bin/env python3
"""Proveedor Responses sintético en loopback para la sonda HCD-077.

Para cada petición del turno principal (con herramientas), busca entre las
herramientas ofrecidas la primera cuyo nombre contenga PROBE_TOOL_MATCH y pide
una llamada a ella con PROBE_ARGS; cuando Codex devuelve el
function_call_output, responde texto. Registra cada petición (sin el cuerpo de
las instrucciones) en requests.ndjson del directorio de la sonda.
"""
import itertools
import json
import os
import sys
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

D = os.environ.get("HCD077_PROBE_DIR", "/tmp/hcd077-probe")
LOG = os.path.join(D, "requests.ndjson")
MATCH = os.environ.get("PROBE_TOOL_MATCH", "")
ARGS = os.environ.get("PROBE_ARGS", "{}")
counter = itertools.count(1)


def tool_names(req):
    """Nombres invocables: los de nivel superior y, en las herramientas de tipo
    namespace (así agrupa Codex 0.167.0 las de un servidor MCP), los de dentro
    con el prefijo del namespace."""
    names = []
    for t in req.get("tools", []) if isinstance(req, dict) else []:
        if not isinstance(t, dict):
            continue
        name = t.get("name") or (t.get("function") or {}).get("name") or t.get("type")
        if name:
            names.append(name)
        for sub in t.get("tools", []) or []:
            if isinstance(sub, dict) and sub.get("name"):
                names.append(f"{name}__{sub['name']}" if name else sub["name"])
    return names


def call_item(n, target):
    """Llamada a target; si es «namespace__tool» de un namespace, la emite con
    el campo namespace, como lo hace la API Responses para esas herramientas."""
    item = {"type": "function_call", "id": f"fc_{n}", "call_id": f"call_{n}", "name": target,
            "arguments": ARGS, "status": "completed"}
    if target.startswith("mcp__") and target.count("__") >= 2:
        ns, _, tool = target.rpartition("__")
        item["namespace"], item["name"] = ns, tool
    return item


def gomemory_shape(req):
    for t in req.get("tools", []) if isinstance(req, dict) else []:
        if isinstance(t, dict) and "gomemory" in json.dumps(t)[:200]:
            return {k: (v if k != "tools" else [s.get("name") for s in v if isinstance(s, dict)])
                    for k, v in t.items() if k not in ("description",)}
    return None


def sse(handler, events):
    handler.send_response(200)
    handler.send_header("Content-Type", "text/event-stream")
    handler.send_header("Cache-Control", "no-cache")
    handler.end_headers()
    for ev in events:
        handler.wfile.write(f"event: {ev['type']}\ndata: {json.dumps(ev)}\n\n".encode())
        handler.wfile.flush()


def resp(rid, output):
    return {"id": rid, "object": "response", "status": "completed", "model": "probe", "output": output,
            "usage": {"input_tokens": 1, "output_tokens": 1, "total_tokens": 2,
                      "input_tokens_details": {"cached_tokens": 0},
                      "output_tokens_details": {"reasoning_tokens": 0}}}


class H(BaseHTTPRequestHandler):
    def log_message(self, *a):
        pass

    def do_GET(self):
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(b'{"data":[],"models":[]}')

    def do_POST(self):
        n = next(counter)
        body = self.rfile.read(int(self.headers.get("Content-Length", 0) or 0))
        try:
            req = json.loads(body)
        except Exception:
            req = {}
        inputs = req.get("input", []) if isinstance(req, dict) else []
        outputs = [i for i in inputs if isinstance(i, dict) and i.get("type") == "function_call_output"]
        names = tool_names(req)
        target = next((x for x in names if MATCH and MATCH in x), None)
        with open(LOG, "a") as f:
            f.write(json.dumps({"n": n, "path": self.path, "tools": names, "target": target,
                                "gomemory_tool": gomemory_shape(req),
                                # Modo de colaboración que Codex comunica al modelo en esta petición.
                                "collaboration_plan": "# Plan Mode" in json.dumps(req),
                                "function_call_outputs": [str(o.get("output"))[:400] for o in outputs]}) + "\n")
        rid = f"resp_{n}"
        if target and not outputs:
            item = call_item(n, target)
        else:
            item = {"type": "message", "id": f"msg_{n}", "role": "assistant", "status": "completed",
                    "content": [{"type": "output_text", "text": "HCD077_PROBE_DONE", "annotations": []}]}
        sse(self, [
            {"type": "response.created", "response": {"id": rid, "object": "response", "status": "in_progress", "output": []}},
            {"type": "response.output_item.done", "output_index": 0, "item": item},
            {"type": "response.completed", "response": resp(rid, [item])},
        ])


if __name__ == "__main__":
    ThreadingHTTPServer(("127.0.0.1", int(sys.argv[1])), H).serve_forever()
