"""Exercise both optional Compose overlays in disposable, networkless projects."""

import hashlib
import json
import os
from pathlib import Path
import re
import secrets
import shutil
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[2]
CLIENT = """
const assert = require('node:assert/strict')
const base = 'http://127.0.0.1:8080/'
const key = require('node:fs').readFileSync(0, 'utf8')
const headers = {Authorization: 'Basic ' + Buffer.from('operator:' + key).toString('base64')}
async function check(){
  const url = base + 'api/v2/system-terminal'
  assert.equal((await fetch(url)).status,401)
  const login = await fetch(base,{headers})
  assert.equal(login.status,200)
  assert.equal((await fetch(url,{headers})).status,404)
  headers.Cookie = login.headers.get('set-cookie').split(';')[0]
  const health = await (await fetch(base+'api/v2/health',{headers})).json()
  assert.equal(health.systemTerminal,true)
  assert.equal((await fetch(url,{headers})).status,404)
  headers.Accept='text/event-stream'
  const reply = await fetch(url,{headers,signal:AbortSignal.timeout(6000),redirect:'error'})
  assert.equal(reply.status,200)
  assert.ok(reply.headers.get('content-type').startsWith('text/event-stream'))
  assert.equal(reply.headers.get('cache-control'),'no-store')
  const reader = reply.body.getReader()
  let text = ''
  while(!text.includes('\\n\\n')){
    const next=await reader.read()
    assert(!next.done)
    text+=new TextDecoder().decode(next.value)
  }
  await reader.cancel()
  assert.ok(text.startsWith('data: 1'))
  const frame=Buffer.from(text.split('\\n')[0].slice(7),'base64').toString('utf8')
  assert(!frame.includes(key))
  const sample=JSON.parse(frame)
  assert.ok(sample.Platform.startsWith('linux/'))
  assert.ok(sample.Goroutines>0)
  assert.equal(sample.Workflows.Total,1)
  assert.equal(sample.Workflows.Idle,1)
  assert.equal((await fetch(url+'?url=other',{headers})).status,404)
  assert.notEqual((await fetch(url,{headers,method:'POST'})).status,200)
}
check().catch(()=>process.exitCode=1)
"""


def check(repo, base, runner, env):
    project = "bd-console-" + secrets.token_hex(6)
    tag = "local/" + project + ":test"
    with tempfile.TemporaryDirectory() as name:
        work = Path(name)
        for f in (base, "docker-compose.system-terminal.yml", "Dockerfile",
                  ".dockerignore", "inventory.json", "blackdagger-linux"):
            shutil.copyfile(ROOT / repo / f, work / f)
        key = secrets.token_hex(32)
        access = work / "access.local"
        access.write_text(key)
        access.chmod(0o444)  # Only synthetic data in the private temporary directory.
        (work / "test.yml").write_text(
            f"services:\n  management:\n    image: {tag}\n"
            "    network_mode: none\n    ports: !reset []\n"
        )

        def docker(*args, stdin=None):
            return subprocess.run(
                ["docker", *args], cwd=work, env=env, input=stdin, text=True,
                stdout=subprocess.PIPE, timeout=120, check=True,
            ).stdout.strip()

        def compose(*args):
            return docker("compose", "-p", project, "-f", base,
                          "-f", "docker-compose.system-terminal.yml", "-f", "test.yml", *args)

        config = json.loads(compose("config", "--format", "json"))["services"]
        app = config["management"]
        if (list(config) != ["management"] or app.get("ports") or app["network_mode"] != "none"
                or app["environment"] != {"BLACKDAGGER_GOTTY_ENABLED": "true"}
                or not app["read_only"] or app["cap_drop"] != ["ALL"]):
            raise ValueError("Unexpected test isolation")
        docker("build", "--network=none", "--pull=false", "-q", "-t", tag, ".")
        try:
            compose("up", "-d", "--no-build", "--pull", "never")
            container = compose("ps", "-q", "management")
            if not re.fullmatch("[a-f0-9]{64}", container):
                raise ValueError("Management did not start")
            docker("run", "--rm", "-i", "--network=container:" + container,
                   "--pull=never", "--read-only", "--cap-drop=ALL",
                   "--security-opt=no-new-privileges", runner, "node", "-e", CLIENT, stdin=key)
        finally:
            compose("down", "--volumes")
            docker("image", "rm", tag)
        return dict(repo=repo, status="PASS", network="none",
                    sha256=hashlib.sha256((work / "blackdagger-linux").read_bytes()).hexdigest())


if __name__ == "__main__":
    runner = os.environ.get("QA_IMAGE", "")
    if not re.fullmatch(r"[a-z0-9._/-]+@sha256:[0-9a-f]{64}", runner):
        raise SystemExit("Set QA_IMAGE to the pinned local acceptance image")
    endpoint = os.environ.get("DOCKER_HOST") or json.loads(
        subprocess.check_output(["docker", "context", "inspect"])
    )[0]["Endpoints"]["docker"]["Host"]
    if not endpoint.startswith("unix://"):
        raise SystemExit("Local Docker required")
    env = dict(os.environ, DOCKER_HOST=endpoint)
    for k in ("DOCKER_CONTEXT", "BUILDX_BUILDER", "COMPOSE_FILE", "COMPOSE_PROJECT_NAME"):
        env.pop(k, None)
    print(json.dumps([check("blackdagger", "docker-compose.yaml", runner, env),
                      check("blackcart", "docker-compose.yml", runner, env)]))
