"""Tests for the snapshots latest-manifest builder."""

import importlib.util
import json
import os
import sys
import tempfile
import unittest
from unittest import mock

SCRIPT = os.path.join(os.path.dirname(__file__), "build-latest-manifest.py")
SPEC = importlib.util.spec_from_file_location("build_latest_manifest", SCRIPT)
manifest_mod = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(manifest_mod)


def write_json(path, payload):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w") as f:
        json.dump(payload, f)


class BuildLatestManifestTest(unittest.TestCase):
    def setUp(self):
        self.root = tempfile.TemporaryDirectory()
        self.addCleanup(self.root.cleanup)
        self.tree = self.root.name

    def snapshot(self, date, platform, run_number, components):
        snap = os.path.join(self.tree, "output", date, platform, date)
        write_json(os.path.join(snap, "snapshot-metadata.json"), {
            "version": date,
            "platform": platform,
            "workflow_run_number": run_number,
            "workflow_run_attempt": 1,
            "timestamp": f"{date}T10:00:00Z",
        })
        for short, repo in components:
            repo_dir = os.path.join(snap, "raw", short)
            write_json(os.path.join(repo_dir, "component-architecture.json"), {
                "component": short,
                "repo": repo,
                "commit_sha": f"sha-{short}",
                "analyzer_version": "v0.2.5",
            })
            write_json(os.path.join(repo_dir, "agent-context.json"), {"component": short})
            write_json(os.path.join(repo_dir, "security-findings.json"), [])
        return snap

    def test_picks_newest_snapshot_per_platform(self):
        self.snapshot("2026-12-01", "odh", 100, [("comp-a", "org/comp-a")])
        self.snapshot("2026-12-14", "odh", 200, [("comp-a", "org/comp-a"), ("comp-b", "org/comp-b")])
        self.snapshot("2026-12-01", "rhoai", 100, [("comp-c", "org/comp-c")])

        manifest = manifest_mod.build_manifest(self.tree)

        self.assertEqual(manifest["schema_version"], 1)
        self.assertEqual(sorted(manifest["platforms"]), ["odh", "rhoai"])
        odh = manifest["platforms"]["odh"]
        rhoai = manifest["platforms"]["rhoai"]
        self.assertEqual(odh["version"], "2026-12-14")
        self.assertEqual(odh["workflow_run_number"], 200)
        self.assertEqual([c["component"] for c in odh["components"]], ["comp-a", "comp-b"])
        self.assertEqual(rhoai["version"], "2026-12-01")
        self.assertEqual([c["component"] for c in rhoai["components"]], ["comp-c"])

        comp_a = odh["components"][0]
        self.assertEqual(comp_a["repo"], "org/comp-a")
        self.assertEqual(comp_a["commit_sha"], "sha-comp-a")
        prefix = "output/2026-12-14/odh/2026-12-14/raw/comp-a"
        self.assertEqual(comp_a["files"]["architecture"], f"{prefix}/component-architecture.json")
        self.assertEqual(comp_a["files"]["agent_context"], f"{prefix}/agent-context.json")
        self.assertEqual(comp_a["files"]["findings"], f"{prefix}/security-findings.json")
        self.assertNotIn("context_dir", comp_a["files"])

    def test_context_dir_listed_when_present(self):
        snap = self.snapshot("2026-12-14", "odh", 200, [("comp-a", "org/comp-a")])
        os.makedirs(os.path.join(snap, "raw", "comp-a", "context"))
        with open(os.path.join(snap, "raw", "comp-a", "context", "security.srclg"), "w") as f:
            f.write("bundle\n")

        manifest = manifest_mod.build_manifest(self.tree)
        comp_a = manifest["platforms"]["odh"]["components"][0]
        self.assertEqual(
            comp_a["files"]["context_dir"],
            "output/2026-12-14/odh/2026-12-14/raw/comp-a/context",
        )

    def test_main_writes_manifest_file(self):
        self.snapshot("2026-12-14", "odh", 200, [("comp-a", "org/comp-a")])
        argv = [SCRIPT, self.tree]
        with mock.patch.object(sys, "argv", argv):
            rc = manifest_mod.main(argv)
        self.assertEqual(rc, 0)
        path = os.path.join(self.tree, "output", "latest", "manifest.json")
        self.assertTrue(os.path.isfile(path))
        with open(path) as f:
            data = json.load(f)
        self.assertIn("odh", data["platforms"])

    def test_empty_tree_produces_empty_platforms(self):
        manifest = manifest_mod.build_manifest(self.tree)
        self.assertEqual(manifest["platforms"], {})


if __name__ == "__main__":
    unittest.main()
