"""Exploratory pass 2026-11-08-adjacent: series/codex, llm, generate journeys."""
import importlib.util, json, os, shlex, subprocess, sys, tempfile, threading
from pathlib import Path
from urllib.parse import urlsplit, parse_qs

sys.dont_write_bytecode = True
REPO = Path("/Users/jonathanbaldie/Code-2/github.com/jonbaldie/prosie-cli")
spec = importlib.util.spec_from_file_location("fixture", REPO / "docs/exploratory-testing/evidence/2026-10-17/mock-api.py")
fixture = importlib.util.module_from_spec(spec)
spec.loader.exec_module(fixture)

# Extend fixture state with series + codex
fixture.state.setdefault("series", {})
fixture.state.setdefault("codex", {})
_orig_reset = fixture.reset
def extended_reset():
    _orig_reset()
    fixture.state["series"].clear()
    fixture.state["codex"].clear()
fixture.reset = extended_reset

class Handler(fixture.Handler):
    def do_PUT(self):
        self.route("PUT", self.read_body())
    def route(self, method, body):
        path = urlsplit(self.path).path
        if path.startswith("/api/series") or (path.startswith("/api/codex-entries")) or (path.startswith("/api/stories/") and path.endswith("/codex-entries")):
            return self.series_codex(method, path, body)
        return super().route(method, body)
    def series_codex(self, method, path, body):
        st = fixture.state
        parts = [p for p in path.split("/") if p]
        # /api/series
        if parts == ["api", "series"]:
            if method == "GET":
                data = [series_view(s) for s in st["series"].values()]
                return self.send_json(200, {"data": data})
            if method == "POST":
                b = body or {}
                sid = fixture.next_id()
                s = {"id": sid, "name": b.get("name") or b.get("title") or "Untitled",
                     "title": b.get("title") or b.get("name") or "Untitled",
                     "description": b.get("description"), "story_ids": [],
                     "created_at": fixture.now(), "updated_at": fixture.now()}
                st["series"][str(sid)] = s
                return self.send_json(201, {"data": series_view(s)})
        if len(parts) >= 3 and parts[:2] == ["api", "series"]:
            s = st["series"].get(parts[2])
            if s is None:
                return self.send_json(404, {"message": "Not Found"})
            if len(parts) == 3:
                if method == "GET":
                    return self.send_json(200, {"data": series_view(s)})
                if method == "PATCH":
                    if body and body.get("name"): s["name"] = body["name"]
                    if body and body.get("title"): s["title"] = body["title"]
                    if body and "description" in body: s["description"] = body["description"]
                    s["updated_at"] = fixture.now()
                    return self.send_json(200, {"data": series_view(s)})
                if method == "DELETE":
                    del st["series"][str(s["id"])]
                    for e in st["codex"].values():
                        if e.get("series_id") == s["id"]: e["series_id"] = None
                    return self.send_json(200, {"deleted": True})
            if len(parts) == 5 and parts[3] == "stories":
                bid = parts[4]
                if method == "PUT":
                    book = st["books"].get(bid)
                    if book is None: return self.send_json(404, {"message": "Not Found"})
                    if s["id"] not in [x for x in s["story_ids"]]: s["story_ids"].append(s["id"])
                    book["series_id"] = s["id"]
                    if bid not in [str(x) for x in s["story_ids"]]: pass
                    ids = [int(bid)] + [x for x in s["story_ids"] if x != int(bid)]
                    # keep story_ids as book ids
                    s["story_ids"] = ids
                    return self.send_json(200, {"data": fixture.book_view(book, False)})
                if method == "DELETE":
                    book = st["books"].get(bid)
                    if book is None: return self.send_json(404, {"message": "Not Found"})
                    s["story_ids"] = [x for x in s["story_ids"] if x != int(bid)]
                    if book.get("series_id") == s["id"]: book["series_id"] = None
                    return self.send_json(200, {"detached": True})
            if len(parts) == 4 and parts[3] == "codex-entries" and method == "GET":
                data = [e for e in st["codex"].values() if e.get("series_id") == s["id"]]
                return self.send_json(200, {"data": data})
        if len(parts) == 3 and parts[:2] == ["api", "codex-entries"]:
            e = st["codex"].get(parts[2])
            if e is None: return self.send_json(404, {"message": "Not Found"})
            if method == "GET": return self.send_json(200, {"data": e})
            if method == "PATCH":
                for k in ("name", "category", "content", "aliases", "order"):
                    if body and k in body and body[k] is not None:
                        e[k] = body[k]
                if body and body.get("category"): e["type"] = body["category"]
                e["updated_at"] = fixture.now()
                return self.send_json(200, {"data": e})
            if method == "DELETE":
                del st["codex"][str(e["id"])]
                return self.send_json(200, {"deleted": True})
        # /api/stories/{id}/codex-entries
        if len(parts) == 4 and parts[:2] == ["api", "stories"] and parts[3] == "codex-entries":
            bid = parts[2]
            if bid not in st["books"]: return self.send_json(404, {"message": "Not Found"})
            if method == "GET":
                data = [e for e in st["codex"].values() if e.get("story_id") == int(bid)]
                return self.send_json(200, {"data": data})
            if method == "POST":
                b = body or {}
                eid = fixture.next_id()
                cat = b.get("category") or "lore"
                e = {"id": eid, "story_id": int(bid), "series_id": None, "parent_id": None,
                     "category": cat, "type": cat, "name": b.get("name") or "",
                     "aliases": b.get("aliases"), "content": b.get("content") or "",
                     "details": b.get("content") or "", "order": b.get("order") or 0,
                     "created_at": fixture.now(), "updated_at": fixture.now()}
                st["codex"][str(eid)] = e
                return self.send_json(201, {"data": e})
        return self.send_json(404, {"message": "Not Found"})

def series_view(s):
    return dict(s)

def main():
    binary = str(Path(sys.argv[1]).resolve())
    server = fixture.ThreadingHTTPServer(("127.0.0.1", 0), Handler)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    HERE = Path(__file__).resolve().parent
    findings = []
    with tempfile.TemporaryDirectory(prefix="prosie-et-", dir=os.environ["TMPDIR"]) as scratch:
        scratch = Path(scratch)
        env = {k: v for k, v in os.environ.items() if not k.startswith("PROSIE_")}
        env.update(PROSIE_API_URL=f"http://127.0.0.1:{server.server_port}", PROSIE_CONFIG_PATH=str(scratch / "config.json"))
        with (HERE / "transcript.txt").open("w") as log:
            def note(t):
                log.write(t + "\n"); log.flush()
            def run(*args, stdin=None, extra_env=None, expected=None):
                e = dict(env); e.update(extra_env or {})
                r = subprocess.run([binary, *args], input=stdin, capture_output=True, env=e, cwd=scratch, timeout=20)
                note("$ prosie " + shlex.join(args) + f"  exit={r.returncode}")
                note("stdout=" + repr(r.stdout.decode("utf-8", errors="backslashreplace"))[:2000])
                note("stderr=" + repr(r.stderr.decode("utf-8", errors="backslashreplace"))[:2000])
                return r
            def ok(*args, stdin=None, extra_env=None):
                r = run(*args, stdin=stdin, extra_env=extra_env)
                assert r.returncode == 0, (args, r.returncode, r.stderr.decode())
                return r.stdout.decode()
            def jout(*args, **kw):
                return json.loads(ok(*args, **kw))
            note("Source: " + subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=REPO, text=True).strip())
            try:
                ok("auth", "login", "--token", "fixture-token", "--json")

                note("JOURNEY 1: series and codex lifecycle")
                book1 = jout("book", "create", "--title", "Series Book One", "--json")
                b1 = str(book1["id"]); note(f"book1={b1}")
                book2 = jout("book", "create", "--title", "Series Book Two", "--json")
                b2 = str(book2["id"]); note(f"book2={b2}")
                # series create variations
                r = run("series", "create", "--json"); note(f"no-title series create exit={r.returncode}")
                s1 = jout("series", "create", "--title", "The Door Cycle", "--description", "Two books and a closed door.", "--json")
                sid = str(s1["id"]); note(f"series1={sid} name={s1.get('name')} title={s1.get('title')}")
                show1 = jout("series", "show", sid, "--json"); note(f"show1 desc={show1.get('description')}")
                # attach
                att = jout("series", "attach", sid, b1, "--json"); note(f"attach b1 ok id={att.get('id')}")
                att2 = jout("series", "attach", sid, b2, "--json"); note(f"attach b2 ok id={att2.get('id')}")
                lst = jout("series", "list", "--json"); note(f"list={json.dumps(lst)[:600]}")
                show2 = jout("series", "show", sid, "--json"); note(f"show2={json.dumps(show2)[:800]}")
                # re-attach same book (variation)
                r = run("series", "attach", sid, b1, "--json"); note(f"re-attach b1 exit={r.returncode} stdout={r.stdout[:300]!r} stderr={r.stderr[:300]!r}")
                # attach bad ids
                r = run("series", "attach", "99999", b1, "--json"); note(f"attach bad series exit={r.returncode}")
                r = run("series", "attach", sid, "99999", "--json"); note(f"attach bad book exit={r.returncode}")
                # codex create
                r = run("codex", "create", b1, "--name", "No Details Entry", "--json"); note(f"codex no-details exit={r.returncode} stdout={r.stdout[:400]!r}")
                c1 = jout("codex", "create", b1, "--name", "The Brass Key", "--details", "Opens the winter door.", "--type", "lore", "--json")
                cid = str(c1["id"]); note(f"codex1={cid} name={c1.get('name')} details={c1.get('details')}")
                r = run("codex", "create", b1, "--name", "Bad Order", "--details", "x", "--order", "-1", "--json"); note(f"codex neg order exit={r.returncode} stdout={r.stdout[:400]!r} stderr={r.stderr[:400]!r}")
                r = run("codex", "create", b1, "--name", "Bad Type", "--details", "x", "--type", "galaxy", "--json"); note(f"codex bad type exit={r.returncode} stdout={r.stdout[:400]!r}")
                cl = jout("codex", "list", b1, "--json"); note(f"codex list={json.dumps(cl)[:600]}")
                cs = jout("codex", "show", cid, "--json"); note(f"codex show={json.dumps(cs)[:400]}")
                # codex update: no flags (empty PATCH probe)
                r = run("codex", "update", cid, "--json"); note(f"codex update no-flags exit={r.returncode} stdout={r.stdout[:500]!r}")
                cu = jout("codex", "update", cid, "--name", "The Silver Key", "--json"); note(f"codex renamed={cu.get('name')}")
                cs2 = jout("codex", "show", cid, "--json"); note(f"after rename name={cs2.get('name')} details={cs2.get('details')}")
                # series update: no flags probe
                r = run("series", "update", sid, "--json"); note(f"series update no-flags exit={r.returncode} stdout={r.stdout[:500]!r}")
                su = jout("series", "update", sid, "--title", "The Door Cycle II", "--json"); note(f"series renamed={su.get('name')}/{su.get('title')}")
                # detach
                r = run("series", "detach", sid, b2, "--json"); note(f"detach b2 exit={r.returncode}")
                r = run("series", "detach", sid, b2, "--json"); note(f"detach non-member exit={r.returncode} stdout={r.stdout[:300]!r}")
                show3 = jout("series", "show", sid, "--json"); note(f"show3={json.dumps(show3)[:600]}")
                # codex delete + show after delete
                r = run("codex", "delete", cid, "--json"); note(f"codex delete exit={r.returncode} stdout={r.stdout[:200]!r} stderr={r.stderr[:200]!r}")
                r = run("codex", "show", cid, "--json"); note(f"codex show deleted exit={r.returncode}")
                # series delete + list
                r = run("series", "delete", sid, "--json"); note(f"series delete exit={r.returncode}")
                r = run("series", "show", sid, "--json"); note(f"series show deleted exit={r.returncode}")

                note("JOURNEY 2: llm settings")
                sh = jout("llm", "show", "--json"); note(f"llm show={sh}")
                md = jout("llm", "models", "--json"); note(f"llm models={json.dumps(md)[:500]}")
                r = run("llm", "update", "--json"); note(f"llm update no-flags exit={r.returncode} stdout={r.stdout[:500]!r} stderr={r.stderr[:200]!r}")
                up = jout("llm", "update", "--provider", "openai", "--model", "gpt-test", "--json"); note(f"llm updated={up}")
                sh2 = jout("llm", "show", "--json"); note(f"llm show2={sh2}")
                EXTRA = {"PROSIE_OPENROUTER_API_KEY": "sk-secret-should-not-leak"}
                upk = jout("llm", "update", "--json", extra_env=EXTRA); note(f"llm key update={upk}")
                assert "sk-secret" not in json.dumps(upk), "LEAK in update output"
                sh3 = ok("llm", "show", "--json", extra_env=EXTRA)
                note(f"llm show3={sh3[:400]}")
                assert "sk-secret" not in sh3, "LEAK in show output"
                r = run("llm", "update", "--provider", "bogus", "--json"); note(f"llm bad provider exit={r.returncode} stdout={r.stdout[:400]!r} stderr={r.stderr[:200]!r}")
                r = run("llm", "update", "--model", "no-such-model-xyz", "--json"); note(f"llm bad model exit={r.returncode} stdout={r.stdout[:400]!r}")
                sh4 = jout("llm", "show", "--json"); note(f"llm show after bad={sh4}")
                # key via arg must be rejected
                r = run("llm", "update", "--provider", "openai", "sk-cliflag", "--json"); note(f"llm key-as-arg exit={r.returncode}")

                note("JOURNEY 3: generate lifecycle")
                gbook = jout("book", "create", "--title", "Generate Book", "--json")
                gb = str(gbook["id"]); gc = str(gbook["chapters"][0]["id"])
                note(f"gen book={gb} chapter={gc}")
                cont = jout("generate", "continue", gc, "--json"); note(f"continue={json.dumps(cont)[:800]}")
                ch_after = jout("chapter", "show", gc, "--json"); note(f"chapter after continue content={ch_after.get('content','')[:200]!r}")
                # no-persist variation
                cont2 = jout("generate", "continue", gc, "--no-persist", "--json"); note(f"continue no-persist keys={list(cont2.keys())}")
                ch_after2 = jout("chapter", "show", gc, "--json"); note(f"chapter after no-persist same_length={len(ch_after.get('content',''))} vs {len(ch_after2.get('content',''))}")
                # invalid words/length
                r = run("generate", "continue", gc, "--words", "0", "--json"); note(f"continue words0 exit={r.returncode} stdout={r.stdout[:300]!r}")
                r = run("generate", "continue", gc, "--words", "-5", "--json"); note(f"continue words-neg exit={r.returncode}")
                r = run("generate", "continue", gc, "--length", "bogus", "--json"); note(f"continue bad length exit={r.returncode} stdout={r.stdout[:300]!r}")
                # rewrite needs selection
                r = run("generate", "rewrite", gc, "--json"); note(f"rewrite no-selection exit={r.returncode} stdout={r.stdout[:300]!r}")
                rw = jout("generate", "rewrite", gc, "--selection", "some prose", "--prompt", "tighten", "--json"); note(f"rewrite={json.dumps(rw)[:600]}")
                rws = jout("generate", "rewrite", gc, "--selection-file", "-", "--prompt", "tighten", "--json", stdin=b"stdin selection"); note(f"rewrite stdin ok={bool(rws)}")
                # summarize
                sm = jout("generate", "summarize", gc, "--json"); note(f"summarize={json.dumps(sm)[:500]}")
                ch_sum = jout("chapter", "show", gc, "--json"); note(f"summary after={ch_sum.get('summary')!r}")
                # undo / reject
                r = run("generate", "undo", gc, "--json"); note(f"undo exit={r.returncode} stdout={r.stdout[:400]!r}")
                r = run("generate", "reject", gc, "--json"); note(f"reject exit={r.returncode} stdout={r.stdout[:400]!r}")
                # book duplicate + chapter reorder
                dup = jout("book", "duplicate", gb, "--json"); note(f"duplicate={dup.get('id')} title={dup.get('title')}")
                r = run("book", "duplicate", "99999", "--json"); note(f"dup bad id exit={r.returncode}")
                ch2 = jout("chapter", "create", gb, "--title", "Chapter 2", "--content", "Second.", "--json"); note(f"ch2={ch2.get('id')}")
                r = run("chapter", "reorder", gb, f"{ch2['id']},{gc}", "--json"); note(f"reorder exit={r.returncode}")
                chlist = jout("chapter", "list", gb, "--json"); note(f"ch list={json.dumps(chlist)[:500]}")
                note("DONE-ALL")
            finally:
                server.shutdown()
    return 0

if __name__ == "__main__":
    raise SystemExit(main())
