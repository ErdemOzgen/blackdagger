"""Second, streaming stdio client. No network transport."""

import json, subprocess, sys

with subprocess.Popen(
    [sys.argv[1], "-data", sys.argv[2], "mcp"],
    stdin=subprocess.PIPE,
    stdout=subprocess.PIPE,
    text=True,
) as p:
    results = []
    for i, op in enumerate(
        [
            "initialize",
            "tools/list",
            "get_health",
            "list_workflows",
            "get_run_summary",
            "list_run_history",
            "execute",
        ],
        1,
    ):
        message = {"jsonrpc": "2.0", "id": i, "method": op if i < 3 else "tools/call"}
        if i > 2:
            message["params"] = {
                "name": op,
                "arguments": (
                    {"workflowId": "demo", "runId": "run-001"}
                    if op == "get_run_summary"
                    else {"workflowId": "demo"} if op == "list_run_history" else {}
                ),
            }
        print(json.dumps(message), file=p.stdin, flush=True)
        results.append(json.loads(p.stdout.readline()))
    p.stdin.close()
    print(json.dumps(results))
