"""Tests of upstream_watch.py and check_provenance.py against real local git repositories. No network."""
import contextlib
import hashlib
import io
import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import check_provenance  # noqa: E402
import upstream_watch  # noqa: E402

SUBMODULES = [["viperserver", "silicon", "silicon"], ["viperserver", "carbon", "carbon"],
              ["silicon", "silver", "silver"], ["carbon", "silver", "silver"]]
NAMES = ("silver", "silicon", "carbon", "viperserver")


def git(repo, *args):
    return subprocess.run(["git", "-C", str(repo), "-c", "user.name=t", "-c", "user.email=t@example.invalid",
                           "-c", "commit.gpgsign=false", "-c", "core.hooksPath=/dev/null", *args],
                          check=True, capture_output=True, text=True).stdout.strip()


class Fixture(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.dir = Path(temporary.name)
        self.up = self.dir / "up"
        for name in NAMES:
            (self.up / name).mkdir(parents=True)
            git(self.up / name, "init", "-q", "-b", "master")
        silver = self.commit("silver", {"src/main/A.scala": "a1", "src/test/T.vpr": "t1"})
        silicon = self.commit("silicon", {"src/main/B.scala": "b1"}, {"silver": silver})
        carbon = self.commit("carbon", {"src/main/C.scala": "c1"}, {"silver": silver})
        server = self.commit("viperserver", {"src/main/D.scala": "d1"}, {"silicon": silicon, "carbon": carbon})
        self.base = {"silver": silver, "silicon": silicon, "carbon": carbon, "viperserver": server}
        self.root = self.dir / "port"
        for sub in ("upstream", "provenance", "silver"):
            (self.root / sub).mkdir(parents=True)
        git(self.root, "init", "-q")
        (self.root / "silver/a.go").write_text("package silver\n")
        self.write_rows(hashlib.sha256(b"a1").hexdigest())
        (self.root / "provenance/unported.tsv").write_text("component\torigin\treason\n")
        self.write_ahead()
        self.write_baseline(self.base)
        git(self.root, "add", "-A")
        self.state = self.dir / "state/reported.json"

    def commit(self, name, files=(), links=()):
        repo = self.up / name
        for path, text in dict(files).items():
            (repo / path).parent.mkdir(parents=True, exist_ok=True)
            (repo / path).write_text(text)
            git(repo, "add", "--", path)
        for path, commit in dict(links).items():
            git(repo, "update-index", "--add", "--cacheinfo", f"160000,{commit},{path}")
        git(repo, "commit", "-q", "-m", "change")
        return git(repo, "rev-parse", "HEAD")

    def write_baseline(self, commits):
        components = {name: {"url": (self.up / name).as_uri(), "commit": commits[name]} for name in NAMES}
        (self.root / "upstream/baseline.json").write_text(
            json.dumps({"format": 1, "components": components, "submodules": SUBMODULES}))

    def write_rows(self, sha):
        (self.root / "provenance/files.tsv").write_text(
            "\t".join(check_provenance.FIELDS) + f"\nsilver/a.go\ttranslation\tMPL-2.0\tsilver\tsrc/main/A.scala\t{sha}\n")

    def write_ahead(self, commit=None, origin="src/main/A.scala"):
        row = f"silver\t{origin}\t{commit}\tchange\n" if commit else ""
        (self.root / "provenance/ahead.tsv").write_text("component\torigin\tcommit\tchange\n" + row)

    def call(self, function, *args):
        out, err = io.StringIO(), io.StringIO()
        with contextlib.redirect_stdout(out), contextlib.redirect_stderr(err):
            status = function([str(arg) for arg in args])
        return status, out.getvalue(), err.getvalue()

    def watch(self, expected=0):
        report = self.dir / "report.json"
        report.unlink(missing_ok=True)
        baseline = (self.root / "upstream/baseline.json").read_bytes()
        status, out, err = self.call(upstream_watch.main, "--baseline", self.root / "upstream/baseline.json", "--provenance",
                                     self.root / "provenance/files.tsv", "--ahead", self.root / "provenance/ahead.tsv", "--state", self.state, "--json", report)
        self.assertEqual(status, expected, err)
        self.assertEqual((self.root / "upstream/baseline.json").read_bytes(), baseline)
        self.text = out + err
        return json.loads(report.read_text())["candidates"] if report.exists() else None

    def check(self, upstream=True):
        args = ["--root", self.root] + (["--upstream", self.up] if upstream else [])
        status, _, err = self.call(check_provenance.main, *args)
        return status, err


class WatchTest(Fixture):
    def move_graph(self, silver):
        silicon = self.commit("silicon", {"src/main/B.scala": "b2"}, {"silver": silver})
        carbon = self.commit("carbon", (), {"silver": silver})
        server = self.commit("viperserver", (), {"silicon": silicon, "carbon": carbon})
        return {"silver": silver, "silicon": silicon, "carbon": carbon, "viperserver": server}

    def test_no_drift(self):
        self.assertEqual(self.watch(), [])
        self.assertIn("No drift", self.text)

    def test_standalone_commit_is_not_a_graph(self):
        head = self.commit("silver", {"src/main/A.scala": "a2", "src/test/T.vpr": "t2"})
        [item] = self.watch()
        self.assertEqual((item["kind"], item["compatible"], item["commits"]), ("standalone", False, {"silver": head}))
        [change] = item["changes"]
        self.assertEqual((change["source_files"], change["tests_changed"]), (1, 1))
        self.assertEqual(change["review"][0]["go"], ["silver/a.go"])

    def test_graph_and_newer_standalone_are_separate(self):
        graph = self.move_graph(self.commit("silver", {"src/main/A.scala": "a2"}))
        newer = self.commit("silver", {"src/main/New.scala": "n"})
        first, second = self.watch()
        self.assertEqual((first["kind"], first["compatible"], first["commits"]), ("graph", True, graph))
        self.assertEqual((second["kind"], second["commits"]), ("standalone", {"silver": newer}))
        self.assertIn("no Go counterpart", self.text)

    def test_components_that_disagree_are_a_conflict(self):
        silicon = self.commit("silicon", (), {"silver": self.commit("silver", {"src/main/A.scala": "a2"})})
        self.commit("viperserver", (), {"silicon": silicon})
        item = self.watch()[0]
        self.assertEqual((item["kind"], item["compatible"]), ("graph", False))
        self.assertTrue(item["conflicts"])

    def test_each_candidate_is_new_once(self):
        self.commit("silver", {"src/main/A.scala": "a2"})
        self.assertTrue(self.watch()[0]["new"])
        self.assertFalse(self.watch()[0]["new"])
        self.commit("silver", {"src/main/A.scala": "a3"})
        self.assertTrue(self.watch()[0]["new"])
        self.assertEqual(len(json.loads(self.state.read_text())["reported"]), 2)

    def test_failed_fetch_keeps_the_state(self):
        self.commit("silver", {"src/main/A.scala": "a2"})
        self.watch()
        before = self.state.read_bytes()
        self.commit("silver", {"src/main/A.scala": "a3"})
        (self.up / "carbon").rename(self.up / "gone")
        self.assertIsNone(self.watch(expected=1))
        self.assertEqual(self.state.read_bytes(), before)
        (self.up / "gone").rename(self.up / "carbon")
        self.assertTrue(self.watch()[0]["new"])

    def test_rewritten_upstream_history_fails(self):
        repo = self.up / "silver"
        git(repo, "checkout", "-q", "--orphan", "other")
        git(repo, "commit", "-q", "-m", "other")
        git(repo, "branch", "-q", "-M", "master")
        self.assertIsNone(self.watch(expected=1))
        self.assertIn("not on the fetched default branch", self.text)

    def test_baseline_must_be_one_graph(self):
        silver = self.commit("silver", {"src/main/A.scala": "a2"})
        self.write_baseline({**self.base, "silver": silver})
        self.assertIsNone(self.watch(expected=1))
        self.assertIn("not one compatible graph", self.text)

    def test_damaged_state_fails(self):
        self.state.parent.mkdir()
        self.state.write_text('{"format": 1}')
        self.assertIsNone(self.watch(expected=1))

    def test_file_ported_ahead_is_marked_until_it_changes_again(self):
        self.write_ahead(self.commit("silver", {"src/main/A.scala": "a2"}))
        self.assertTrue(self.watch()[0]["changes"][0]["review"][0]["ported"])
        self.assertIn("already ported", self.text)
        self.commit("silver", {"src/main/A.scala": "a3"})
        self.assertFalse(self.watch()[0]["changes"][0]["review"][0]["ported"])

    def test_unknown_ahead_commit_fails(self):
        self.commit("silver", {"src/main/A.scala": "a2"})
        self.write_ahead("0" * 40)
        self.assertIsNone(self.watch(expected=1))

    def test_upstream_file_names_are_inert(self):
        self.commit("silver", {"src/main/x`\n::error::<img>.scala": "x"})
        self.watch()
        self.assertNotIn("\n::error", self.text)
        self.assertNotIn("<img>", self.text)


class ProvenanceTest(Fixture):
    def test_clean(self):
        self.assertEqual(self.check(), (0, ""))

    def test_moving_a_pin_without_porting_fails(self):
        self.write_baseline({**self.base, "silver": self.commit("silver", {"src/main/A.scala": "a2"})})
        status, err = self.check()
        self.assertEqual(status, 1)
        self.assertIn("changed upstream since it was reviewed: src/main/A.scala", err)
        self.write_rows(hashlib.sha256(b"a2").hexdigest())
        self.assertEqual(self.check(), (0, ""))

    def test_file_ported_ahead_of_the_pin(self):
        newer = self.commit("silver", {"src/main/A.scala": "a2"})
        self.write_rows(hashlib.sha256(b"a2").hexdigest())
        self.assertIn("changed upstream since it was reviewed", self.check()[1])
        self.write_ahead(newer)
        self.assertEqual(self.check(), (0, ""))
        self.write_rows(hashlib.sha256(b"a1").hexdigest())
        self.assertIn("differs from the commit it was ported from", self.check()[1])

    def test_ahead_row_must_be_removed_when_the_pin_catches_up(self):
        newer = self.commit("silver", {"src/main/A.scala": "a2"})
        self.write_rows(hashlib.sha256(b"a2").hexdigest())
        self.write_ahead(newer)
        self.write_baseline({**self.base, "silver": newer})
        self.assertIn("no longer ahead of the pin", self.check()[1])

    def test_ahead_row_needs_a_ported_file(self):
        self.write_ahead(self.base["silver"], "src/main/Other.scala")
        self.assertIn("listed as ported ahead but not ported", self.check()[1])

    def test_new_upstream_file_must_be_ported_or_listed(self):
        self.write_baseline({**self.base, "silver": self.commit("silver", {"src/main/New.scala": "n"})})
        self.assertIn("neither ported nor listed", self.check()[1])
        with open(self.root / "provenance/unported.tsv", "a") as stream:
            stream.write("silver\tsrc/main/New.scala\tnot yet\n")
        self.assertEqual(self.check(), (0, ""))

    def test_source_without_provenance_and_binaries_fail(self):
        (self.root / "silver/b.go").write_text("package silver\n")
        (self.root / "blob").write_bytes(b"\0")
        git(self.root, "add", "-A")
        status, err = self.check(upstream=False)
        self.assertEqual(status, 1)
        self.assertIn("no provenance: silver/b.go", err)
        self.assertIn("binary or archive: blob", err)


if __name__ == "__main__":
    unittest.main()
