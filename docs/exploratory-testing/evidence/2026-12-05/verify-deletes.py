"""Verify series/codex deletes with --yes (follow-up to review FAIL)."""
import importlib.util, json, os, shlex, subprocess, sys, tempfile, threading
from pathlib import Path

sys.dont_write_bytecode = True
REPO = Path("/Users/jonathanbaldie/Code-2/github.com/jonbaldie/prosie-cli")
spec = importlib.util.spec_from_file_location("evidence_driver", REPO / "docs/exploratory-testing/evidence/2026-12-05/run.py")
mod = importlib.util.module_from_spec(spec)
spec.loader.exec_module(mod)
fixture = mod.fixture
Handler = mod.Handler

def main():
    binary = sys.argv[1]
    server = fixture.ThreadingHTTPServer(("127.0.0.1", 0), Handler)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    HERE = Path(__file__).resolve().parent
    with tempfile.TemporaryDirectory(prefix="prosie-et-", dir=os.environ["TMPDIR"]) as scratch:
        scratch = Path(scratch)
        env = {k: v for k, v in os.environ.items() if not k.startswith("PROSIE_")}
        env.update(PROSIE_API_URL=f"http://127.0.0.1:{server.server_port}", PROSIE_CONFIG_PATH=str(scratch / "config.json"))
        with (HERE / "transcript.txt").open("w") as log:
            def run(*args, stdin=None):
                r = subprocess.run([binary, *args], input=stdin, capture_output=True, env=env, cwd=scratch, timeout=20)
                log.write("$ prosie " + shlex.join(args) + f"  exit={r.returncode}\n")
                log.write("stdout=" + repr(r.stdout.decode(errors="backslashreplace"))[:1500] + "\n")
                log.write("stderr=" + repr(r.stderr.decode(errors="backslashreplace"))[:800] + "\n")
                return r
            def ok(*args, stdin=None):
                r = run(*args, stdin=stdin)
                assert r.returncode == 0, (args, r.stderr.decode())
                return r.stdout.decode()
            log.write("Follow-up: confirm series/codex deletes actually remove objects.\n")
            ok("auth", "login", "--token", "fixture-token", "--json")
            book = json.loads(ok("book", "create", "--title", "Delete Book", "--json"))
            bid = str(book["id"])
            s = json.loads(ok("series", "create", "--title", "Delete Series", "--json"))
            sid = str(s["id"])
            c = json.loads(ok("codex", "create", bid, "--name", "Gone Key", "--details", "Removed.", "--json"))
            cid = str(c["id"])
            r = run("codex", "delete", cid, "--yes", "--json")
            assert r.returncode == 0
            r = run("codex", "show", cid, "--json")
            assert r.returncode == 1, "entry still exists after --yes delete"
            log.write("codex entry gone after --yes delete: OK\n")
            r = run("series", "delete", sid, "--yes", "--json")
            assert r.returncode == 0
            r = run("series", "show", sid, "--json")
            assert r.returncode == 1, "series still exists after --yes delete"
            log.write("series gone after --yes delete: OK\n")
            log.write("DONE-ALL\n")
    try:
        server.shutdown()
    except Exception:
        pass
    return 0

if __name__ == "__main__":
    raise SystemExit(main())
