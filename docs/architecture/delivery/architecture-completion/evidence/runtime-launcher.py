import json
import os
import re
import subprocess
import sys
from pathlib import Path

root = Path.cwd()
evidence = root / "docs/architecture/delivery/architecture-completion/evidence"
owned = json.loads((evidence / "runtime-ownership.json").read_text())
temporary_root = Path(owned["temporary_root"])
protected = sys.argv[1] == "protected"
port = 19095 if protected else 19094
environment = os.environ.copy()
for line in (root / ".env.example").read_text().splitlines():
    match = re.match(r"^([A-Z][A-Z0-9_]*)=", line)
    if match:
        environment.pop(match.group(1), None)
environment.update({
    "HOST": "127.0.0.1",
    "PORT": str(port),
    "GOSLING_DATA_DIR": str(temporary_root / ("protected-data" if protected else "data")),
    "GOSLING_ALLOW_LIVE": "false" if protected else "true",
    "GOSLING_ADMIN_TOKEN": "learning-admin-token" if protected else "",
    "GOSLING_APP_URL": f"http://127.0.0.1:{port}",
    "STRIPE_WEBHOOK_SECRET": "whsec_local_qa_fixture",
    "NO_PROXY": "127.0.0.1,localhost,::1",
    "no_proxy": "127.0.0.1,localhost,::1",
})
prefix = "protected-" if protected else ""
with (temporary_root / (prefix + "server.log")).open("wb") as output:
    process = subprocess.Popen([str(temporary_root / "gosling")], cwd=root, env=environment, stdout=output, stderr=subprocess.STDOUT)
    (temporary_root / (prefix + "process.json")).write_text(json.dumps({"pid": process.pid, "port": port}))
    print(json.dumps({"pid": process.pid, "port": port}), flush=True)
    raise SystemExit(process.wait())
