#!/usr/bin/env python3
import hashlib
import json
import re
import subprocess
from pathlib import Path


BASE = Path(__file__).parent
TOKEN = "learning-admin-token"


def run(case: str, args: list[str], expected: list[int]) -> dict:
    out = BASE / f"manual-http-{case}.txt"
    completed = subprocess.run(["curl", "-i", "--max-time", "12", *args], capture_output=True, text=True)
    raw = completed.stdout + ("\n[stderr]\n" + completed.stderr if completed.stderr else "")
    out.write_text(raw, encoding="utf-8")
    statuses = [int(x) for x in re.findall(r"^HTTP/[^ ]+ (\d{3})", completed.stdout, re.MULTILINE)]
    status = statuses[-1] if statuses else None
    command = "curl -i --max-time 12 " + " ".join("<fixture-token>" if x == TOKEN else x for x in args)
    return {
        "case": case,
        "command": command,
        "exit_code": completed.returncode,
        "status": status,
        "expected_status": expected,
        "pass": completed.returncode == 0 and status in expected,
        "artifact": str(out),
        "sha256": hashlib.sha256(raw.encode()).hexdigest(),
    }


def auth() -> list[str]:
    return ["-H", f"Authorization: Bearer {TOKEN}"]


cases: list[tuple[str, list[str], list[int]]] = [
    ("p0-01-health", ["http://127.0.0.1:19084/health"], [200]),
    ("p0-02-public-meta", ["http://127.0.0.1:19084/api/v1/platform/meta"], [200]),
    ("p0-03-protected-unauth", ["http://127.0.0.1:19085/api/v1/platform/products"], [401]),
    ("p0-04-protected-auth", auth() + ["http://127.0.0.1:19085/api/v1/platform/products"], [200]),
    ("p0-05-live-disabled-protected", auth() + ["-H", "Content-Type: application/json", "-d", '{"action":"releases","mode":"live"}', "http://127.0.0.1:19085/api/v1/platform/integrations/github/run"], [403]),
    ("p0-06-demo-action", auth() + ["-H", "Content-Type: application/json", "-d", '{"action":"releases","mode":"demo","input":{"repo":"golang/go"}}', "http://127.0.0.1:19085/api/v1/platform/integrations/github/run"], [200]),
    ("p1-01-integrations", ["http://127.0.0.1:19084/api/v1/platform/integrations"], [200]),
    ("p1-02-overview", auth() + ["http://127.0.0.1:19085/api/v1/platform/overview"], [200]),
    ("p1-03-runs", auth() + ["http://127.0.0.1:19085/api/v1/platform/runs"], [200]),
    ("p1-04-invalid-provider", auth() + ["-H", "Content-Type: application/json", "-d", '{"action":"x","mode":"demo"}', "http://127.0.0.1:19085/api/v1/platform/integrations/no-such/run"], list(range(400, 500))),
    ("p1-05-invalid-mode", auth() + ["-H", "Content-Type: application/json", "-d", '{"action":"releases","mode":"staging"}', "http://127.0.0.1:19085/api/v1/platform/integrations/github/run"], list(range(400, 500))),
    ("p1-06-malformed-json", auth() + ["-H", "Content-Type: application/json", "-d", '{"mode":', "http://127.0.0.1:19085/api/v1/platform/integrations/github/run"], [400]),
    ("p1-07-entry-no-store", ["http://127.0.0.1:19084/"], [200]),
    ("p1-07-entry-future-ims", ["-H", "If-Modified-Since: Wed, 31 Dec 2099 23:59:59 GMT", "http://127.0.0.1:19084/"], [200]),
    ("p1-08-meta-headers", ["http://127.0.0.1:19084/api/v1/platform/meta"], [200]),
    ("p2-01-products-list", auth() + ["http://127.0.0.1:19085/api/v1/platform/products"], [200]),
    ("p2-02-files-list", auth() + ["http://127.0.0.1:19085/api/v1/platform/files"], [200]),
    ("a-01-wrong-token", ["-H", "Authorization: Bearer wrong-token", "http://127.0.0.1:19085/api/v1/platform/products"], [401]),
    ("a-02-missing-json-media", auth() + ["-d", '{"action":"releases","mode":"demo"}', "http://127.0.0.1:19085/api/v1/platform/integrations/github/run"], [415]),
    ("a-03-live-disabled-public", ["-H", "Content-Type: application/json", "-d", '{"action":"releases","mode":"live"}', "http://127.0.0.1:19084/api/v1/platform/integrations/github/run"], [403]),
    ("a-05-unknown-action", auth() + ["-H", "Content-Type: application/json", "-d", '{"action":"not-a-real-action","mode":"demo"}', "http://127.0.0.1:19085/api/v1/platform/integrations/github/run"], list(range(400, 500))),
]

results = [run(case, args, expected) for case, args, expected in cases]
(BASE / "manual-http-summary.json").write_text(json.dumps(results, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
print(json.dumps(results, indent=2, ensure_ascii=False))
raise SystemExit(0 if all(item["pass"] for item in results) else 1)
