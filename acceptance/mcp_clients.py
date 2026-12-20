"""Use isolated CLI homes and local stdio. No account, model request or saved config."""

from pathlib import Path
import contextlib, secrets
import tempfile, hashlib, os, sys, subprocess as sp, json, select, shutil, time

exe = Path("blackdagger/bin/management").resolve()
http = "--http" in sys.argv
scoped = "--scopes" in sys.argv
out = Path(
    "artifacts/pass2/mcp-http-scoped-clients.json"
    if (http and scoped)
    else "artifacts/mcp-http-clients.json"
    if http
    else "artifacts/mcp-clients.json"
)
out.parent.mkdir(parents=True, exist_ok=True)
record = {"sha256": hashlib.sha256(exe.read_bytes()).hexdigest(), "clients": []}
expected = {"get_health", "list_workflows", "list_run_history", "get_run_summary"}


http_tools = {
    "list_actions",
    "get_run_steps",
    "get_workflow_steps",
    "get_wiki",
    "search_wiki",
    "preview_change",
    "control_run",
    "apply_change",
}
scoped_tools = {
    "compare_reports",
    "get_tool_inventory",
    "list_wiki_pages",
    "get_wiki_page",
    "validate_workflow",
}
toolset = (
    (expected | http_tools | scoped_tools)
    if (http and scoped)
    else (expected | http_tools)
    if http
    else expected
)
discovery = (
    "seventeen-tools" if (http and scoped) else "twelve-tools" if http else "four-tools"
)


@contextlib.contextmanager
def endpoint(root, env):
    if not http:
        yield None
        return
    root.mkdir(exist_ok=True)
    for name in ["access", "key"]:
        f = root / name
        f.write_text(secrets.token_hex(32))
        f.chmod(0o600)
    env["BD_MCP_TOKEN"] = (root / "key").read_text()
    with sp.Popen(
        [
            str(exe),
            "-data",
            str(root / "project"),
            "-base",
            "/local/",
            "-port",
            "0",
            "-no-browser",
            "-access-file",
            str(root / "access"),
            "-mcp-key-file",
            str(root / "key"),
            "-mcp-review",
            *(["-mcp-scopes", "evidence,inventory,docs"] if scoped else []),
        ],
        env=env,
        cwd=root,
        stdout=sp.PIPE,
        stderr=sp.DEVNULL,
        text=True,
    ) as server:
        try:
            if not select.select([server.stdout], [], [], 8)[0]:
                raise RuntimeError("START_TIMEOUT")
            url = server.stdout.readline().strip().split()[-1]
            assert url.startswith("http://127.0.0.1:") and url.endswith("/local/")
            yield url + "mcp"
        finally:
            server.terminate()
            server.wait(timeout=8)


def claude_discovery(program, target, work, env, row):
    config = {
        "mcpServers": {
            "blackdagger": {"type": "stdio", "command": target[0], "args": target[1:]}
        }
    }
    if http:
        config["mcpServers"]["blackdagger"] = {
            "type": "http",
            "url": target[0],
            "headers": {"Authorization": "Bearer ${BD_MCP_TOKEN}"},
        }
    args = [
        program,
        "--bare",
        "--print",
        "--input-format",
        "stream-json",
        "--output-format",
        "stream-json",
        "--no-session-persistence",
        "--verbose",
        "--strict-mcp-config",
        "--mcp-config",
        json.dumps(config),
        "--tools",
        "",
    ]
    p = sp.Popen(
        args,
        stdin=sp.PIPE,
        stdout=sp.PIPE,
        stderr=sp.DEVNULL,
        bufsize=0,
        cwd=work,
        env=env,
    )

    def control(n, method):
        p.stdin.write(
            (
                json.dumps(
                    dict(
                        type="control_request",
                        request_id=str(n),
                        request=dict(subtype=method),
                    )
                )
                + "\n"
            ).encode()
        )
        deadline = time.monotonic() + 12
        while time.monotonic() < deadline and select.select([p.stdout], [], [], 12)[0]:
            line = p.stdout.readline()
            if not line:
                break
            event = json.loads(line)
            if event.get("type") != "control_response":
                continue
            row = event["response"]
            if row.get("request_id") != str(n):
                continue
            if row.get("subtype") != "success":
                raise RuntimeError("CONTROL_ERROR")
            return row.get("response", {})
        raise RuntimeError("NO_CLIENT_REPLY")

    try:
        control(1, "initialize")
        for n in range(2, 20):
            servers = control(n, "mcp_status").get("mcpServers", [])
            if servers and servers[0].get("status") == "connected":
                break
            time.sleep(0.25)
        server = next(s for s in servers if s["name"] == "blackdagger")
        assert server["status"] == "connected"
        names = sorted(t["name"] for t in server.get("tools", []))
        assert set(names) == toolset
        row["discovered"] = names
        row["checks"].append(discovery)
    finally:
        p.stdin.close()
        try:
            p.wait(timeout=4)
        except sp.TimeoutExpired:
            p.kill()
            p.wait()


def client(which, root):
    row = {"name": which, "status": "FAIL", "checks": []}
    record["clients"].append(row)
    program = shutil.which(which)
    if not program:
        row.update(status="BLOCKED", failureCode="CLI_UNAVAILABLE")
        return
    proxy = "http://127.0.0.1:1"
    env = dict(
        PATH=os.environ["PATH"],
        HOME=str(root),
        CODEX_HOME=str(root),
        CLAUDE_CONFIG_DIR=str(root / "cc"),
        CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC="1",
        DISABLE_AUTOUPDATER="1",
        HTTP_PROXY=proxy,
        HTTPS_PROXY=proxy,
        ALL_PROXY=proxy,
        NO_PROXY="localhost,127.0.0.1",
        LANG="en_US.UTF-8",
        XDG_CONFIG_HOME=str(root),
        CI="1",
    )
    work = root / "project"
    work.mkdir()

    def cli(*args):
        return sp.check_output(
            [program, *args],
            text=True,
            env=env,
            cwd=work,
            timeout=25,
            stderr=sp.DEVNULL,
        )

    row["version"] = cli("--version").strip()
    run = {
        "ID": "run-1",
        "Attempt": 1,
        "State": "succeeded",
        "Revision": 1,
        "At": "2026-01-01T10:00:00Z",
        "Output": ["QA_PRIVATE_47"],
    }
    wf = {
        "ID": "demo",
        "Project": "Alpha",
        "YAML": "name: demo\n",
        "History": [run],
        "Revision": 1,
    }
    store = work / "workspace.json"
    ws_data = {"Schema": 2, "Workflows": [wf]}
    if scoped:
        ws_data["Reports"] = {
            "Alpha": [
                {"id": "B-01", "partial": False, "items": [{"id": "F-01", "rule": "R1", "location": "a"}]},
                {"id": "C-01", "partial": True, "items": [{"id": "F-02", "rule": "R2", "location": "b"}]},
            ]
        }
        ws_data["Pages"] = [
            {
                "id": "P-runbook1",
                "projectId": "Alpha",
                "folder": "operations",
                "title": "Health Checks",
                "history": [{"revision": 1, "text": "# Health Checks\nVerify status.", "at": "2026-01-01T10:00:00Z"}],
            }
        ]
    store.write_text(json.dumps(ws_data))
    before = store.read_bytes()
    with endpoint(root, env) as url:
        connect(which, program, cli, env, row, work, url)
    assert before == store.read_bytes()
    row["checks"].append("workspace-unchanged")
    row["status"] = "PASS"


def connect(which, program, cli, env, row, work, url):
    target = [str(exe), "-data", str(work), "mcp"]
    if http and which == "claude":
        claude_discovery(program, [url], work, env, row)
        row["checks"].append("connected")
        return
    if which == "claude":
        cli(
            "mcp",
            "add",
            "--scope",
            "local",
            "--transport",
            "stdio",
            "blackdagger",
            "--",
            *target
        )
        row["checks"].append("registration")
        status = cli("mcp", "get", "blackdagger")
        if "Connected" not in status:
            raise RuntimeError("CLAUDE_NO_CONNECTION")
        row["checks"].append("connected")
        claude_discovery(program, target, work, env, row)
    else:
        if http:
            cli(
                "mcp",
                "add",
                "blackdagger",
                "--url",
                url,
                "--bearer-token-env-var",
                "BD_MCP_TOKEN",
            )
        else:
            cli("mcp", "add", "blackdagger", "--", *target)
        assert "blackdagger" in cli("mcp", "get", "blackdagger")
        row["checks"].append("registration")
        p = sp.Popen(
            [program, "app-server"],
            env=env,
            cwd=work,
            stdin=sp.PIPE,
            stdout=sp.PIPE,
            stderr=sp.DEVNULL,
            bufsize=0,
        )

        def send(**params):
            p.stdin.write((json.dumps(params) + "\n").encode())

        def rpc(n, method, **params):
            send(id=n, method=method, params=params)
            deadline = time.monotonic() + 25
            while (
                time.monotonic() < deadline and select.select([p.stdout], [], [], 25)[0]
            ):
                line = p.stdout.readline()
                if not line:
                    break
                data = json.loads(line)
                if data.get("id") != n:
                    continue
                if "error" in data:
                    print("rpc", method, data["error"].get("code"))
                    raise RuntimeError("RPC_FAILED")
                return data["result"]
            raise RuntimeError("RPC_TIMEOUT")

        try:
            rpc(
                1,
                "initialize",
                clientInfo=dict(name="localqa", version="1.0"),
                capabilities=dict(experimentalApi=True),
            )
            send(method="initialized")
            session = rpc(
                2,
                "thread/start",
                ephemeral=True,
                cwd=str(work),
                approvalPolicy="never",
                sandbox="read-only",
            )
            thread = session["thread"]["id"]
            row["checks"].append("ephemeral-thread")
            servers = rpc(
                3, "mcpServerStatus/list", threadId=thread, serverName="blackdagger"
            )["data"]
            assert len(servers) == 1 and set(servers[0]["tools"]) == toolset
            row["checks"].append(discovery)
            call_list = sorted(expected)
            if http and scoped:
                call_list += ["compare_reports", "get_tool_inventory", "list_wiki_pages", "get_wiki_page", "validate_workflow"]
            for n, name in enumerate(call_list, 4):
                args = {}
                if name in ["get_run_summary", "list_run_history"]:
                    args["workflowId"] = "demo"
                if name == "get_run_summary":
                    args["runId"] = "run-1"
                if name == "get_wiki_page":
                    args["pageId"] = "P-runbook1"
                if name == "validate_workflow":
                    args["yaml"] = "name: check\nsteps:\n  - name: ok\n    action: noop\n"
                result = rpc(
                    n,
                    "mcpServer/tool/call",
                    threadId=thread,
                    server="blackdagger",
                    tool=name,
                    arguments=args,
                )
                assert not result.get("isError") and "QA_PRIVATE" not in json.dumps(
                    result
                )
                payload = json.loads(result["content"][0]["text"])
                if name == "get_health":
                    assert payload["ready"]
                elif name == "get_run_summary":
                    assert payload["state"] == "succeeded"
                elif name == "compare_reports":
                    assert "F-02" in payload["New"]
                elif name == "get_tool_inventory":
                    assert payload["items"][0]["name"] == "Blackcart"
                elif name == "list_wiki_pages":
                    assert payload["pages"][0]["id"] == "P-runbook1"
                elif name == "get_wiki_page":
                    assert "Verify status." in payload["page"]["text"]
                elif name == "validate_workflow":
                    assert payload["validation"]["code"] == "OK"
                else:
                    assert payload["items"][0]["workflowId"] == "demo"
                row["checks"].append(name)
        finally:
            p.stdin.close()
            try:
                p.wait(timeout=4)
            except sp.TimeoutExpired:
                p.kill()
                p.wait()


for name in ["codex", "claude"]:
    with tempfile.TemporaryDirectory() as td:
        try:
            client(name, Path(td).resolve())
        except Exception as e:
            record["clients"][-1]["failureCode"] = type(e).__name__
            print(name, type(e).__name__, e.__traceback__.tb_next.tb_lineno)
    print(record["clients"][-1], flush=True)
out.write_text(json.dumps(record, indent=2) + "\n")
sys.exit(any(r["status"] != "PASS" for r in record["clients"]))
