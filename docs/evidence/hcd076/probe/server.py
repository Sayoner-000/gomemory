#!/usr/bin/env python3
"""Proveedor Responses sintético en loopback para la sonda HCD-076.

Turno 1: pide una llamada a la herramienta de shell que produce una salida grande.
Turno 2+: responde texto y registra el function_call_output que envía Codex.
Solo escribe bajo el directorio de la sonda.
"""
import json, os, sys, itertools
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

DIR = os.path.dirname(os.path.abspath(__file__))
LOG = os.path.join(DIR, "requests.ndjson")
TOOL = os.environ.get("PROBE_TOOL", "")
ARGS = os.environ.get("PROBE_ARGS", "")
counter = itertools.count(1)

def sse(handler, events):
    handler.send_response(200)
    handler.send_header("Content-Type", "text/event-stream")
    handler.send_header("Cache-Control", "no-cache")
    handler.end_headers()
    for ev in events:
        handler.wfile.write(f"event: {ev['type']}\ndata: {json.dumps(ev)}\n\n".encode())
        handler.wfile.flush()

def resp(rid, output):
    return {"id": rid, "object": "response", "status": "completed", "model": "probe",
            "output": output, "usage": {"input_tokens": 1, "output_tokens": 1, "total_tokens": 2,
            "input_tokens_details": {"cached_tokens": 0}, "output_tokens_details": {"reasoning_tokens": 0}}}

class H(BaseHTTPRequestHandler):
    def log_message(self, *a): pass
    def do_GET(self):
        self.send_response(200); self.send_header("Content-Type","application/json"); self.end_headers()
        self.wfile.write(b'{"data":[],"models":[]}')
    def do_POST(self):
        n = next(counter)
        body = self.rfile.read(int(self.headers.get("Content-Length", 0) or 0))
        try:
            req = json.loads(body)
        except Exception:
            req = {"raw": body[:2000].decode(errors="replace")}
        with open(LOG, "a") as f:
            f.write(json.dumps({"n": n, "path": self.path, "req": req}) + "\n")
        inputs = req.get("input", []) if isinstance(req, dict) else []
        has_output = any(isinstance(i, dict) and i.get("type") == "function_call_output" for i in inputs)
        rid = f"resp_{n}"
        if TOOL and not has_output:
            item = {"type": "function_call", "id": f"fc_{n}", "call_id": f"call_{n}", "name": TOOL, "arguments": ARGS, "status": "completed"}
        else:
            item = {"type": "message", "id": f"msg_{n}", "role": "assistant", "status": "completed",
                    "content": [{"type": "output_text", "text": "HCD076_PROBE_DONE", "annotations": []}]}
        sse(self, [
            {"type": "response.created", "response": {"id": rid, "object": "response", "status": "in_progress", "output": []}},
            {"type": "response.output_item.done", "output_index": 0, "item": item},
            {"type": "response.completed", "response": resp(rid, [item])},
        ])

if __name__ == "__main__":
    srv = ThreadingHTTPServer(("127.0.0.1", int(sys.argv[1])), H)
    srv.serve_forever()
