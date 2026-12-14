#!/usr/bin/env python3
"""Build the stable latest-manifest on the snapshots branch.

Walks output/<version>/<platform>/<version>/ snapshot directories in a
snapshots worktree, picks the newest snapshot per platform using the same
ranking as the carry-forward and freshness logic (workflow run number,
run attempt, timestamp), and writes output/latest/manifest.json listing
every component's raw-data paths. Consumers resolve current data at a
fixed path instead of probing date-stamped directories.

Usage:
    python3 scripts/build-latest-manifest.py <snapshots-worktree>
"""

import json
import os
import sys
from datetime import datetime, timezone

SCHEMA_VERSION = 1
DATE_RE_LENGTH = 10


def parse_timestamp(value):
    if not isinstance(value, str) or not value:
        return 0
    try:
        parsed = datetime.fromisoformat(value.replace("Z", "+00:00"))
        if parsed.tzinfo is not None and parsed.utcoffset() is not None:
            return parsed.astimezone(timezone.utc).timestamp()
    except ValueError:
        pass
    return 0


def load_metadata(snapshot_dir):
    path = os.path.join(snapshot_dir, "snapshot-metadata.json")
    try:
        with open(path) as f:
            data = json.load(f)
        return data if isinstance(data, dict) else {}
    except (OSError, ValueError):
        return {}


def snapshot_rank(metadata):
    try:
        run_number = int(metadata.get("workflow_run_number", 0))
        run_attempt = int(metadata.get("workflow_run_attempt", 0))
    except (TypeError, ValueError):
        run_number = run_attempt = 0
    return (run_number, run_attempt, parse_timestamp(metadata.get("timestamp")))


def is_date_label(name):
    if len(name) != DATE_RE_LENGTH:
        return False
    try:
        datetime.strptime(name, "%Y-%m-%d")
    except ValueError:
        return False
    return True


def find_platform_snapshots(output_dir):
    """Map platform -> newest snapshot directory under output/."""
    best = {}
    if not os.path.isdir(output_dir):
        return best
    for version in sorted(os.listdir(output_dir)):
        version_dir = os.path.join(output_dir, version)
        if not os.path.isdir(version_dir):
            continue
        for platform in sorted(os.listdir(version_dir)):
            platform_dir = os.path.join(version_dir, platform)
            snapshot_dir = os.path.join(platform_dir, version)
            if not os.path.isdir(snapshot_dir):
                continue
            rank = snapshot_rank(load_metadata(snapshot_dir))
            current = best.get(platform)
            if current is None or rank > current[0]:
                best[platform] = (rank, snapshot_dir, version)
    return best


def rel(root, path):
    return os.path.relpath(path, root).replace(os.sep, "/")


def collect_components(root, snapshot_dir):
    raw_dir = os.path.join(snapshot_dir, "raw")
    components = []
    if not os.path.isdir(raw_dir):
        return components
    for name in sorted(os.listdir(raw_dir)):
        repo_dir = os.path.join(raw_dir, name)
        if not os.path.isdir(repo_dir):
            continue
        arch_path = os.path.join(repo_dir, "component-architecture.json")
        entry = {
            "component": name,
            "repo": "",
            "commit_sha": "",
            "analyzer_version": "",
            "files": {},
        }
        try:
            with open(arch_path) as f:
                arch = json.load(f)
            if isinstance(arch, dict):
                entry["component"] = arch.get("component", name)
                entry["repo"] = arch.get("repo", "")
                entry["commit_sha"] = arch.get("commit_sha", "")
                entry["analyzer_version"] = arch.get("analyzer_version", "")
        except (OSError, ValueError):
            pass
        for key, filename in (
            ("architecture", "component-architecture.json"),
            ("agent_context", "agent-context.json"),
            ("findings", "security-findings.json"),
        ):
            full = os.path.join(repo_dir, filename)
            if os.path.isfile(full):
                entry["files"][key] = rel(root, full)
        context_dir = os.path.join(repo_dir, "context")
        if os.path.isdir(context_dir):
            entry["files"]["context_dir"] = rel(root, context_dir)
        components.append(entry)
    return components


def build_manifest(root):
    output_dir = os.path.join(root, "output")
    best = find_platform_snapshots(output_dir)
    manifest = {
        "schema_version": SCHEMA_VERSION,
        "generated_at": datetime.now(timezone.utc).isoformat(timespec="seconds").replace("+00:00", "Z"),
        "platforms": {},
    }
    for platform, (rank, snapshot_dir, version) in sorted(best.items()):
        metadata = load_metadata(snapshot_dir)
        manifest["platforms"][platform] = {
            "version": version,
            "workflow_run_number": metadata.get("workflow_run_number", rank[0]),
            "workflow_run_attempt": metadata.get("workflow_run_attempt", rank[1]),
            "updated_at": metadata.get("timestamp", ""),
            "snapshot_path": rel(root, snapshot_dir),
            "components": collect_components(root, snapshot_dir),
        }
    return manifest


def main(argv):
    if len(argv) != 2:
        print(f"Usage: {argv[0]} <snapshots-worktree>", file=sys.stderr)
        return 1
    root = argv[1]
    manifest = build_manifest(root)
    latest_dir = os.path.join(root, "output", "latest")
    os.makedirs(latest_dir, exist_ok=True)
    out_path = os.path.join(latest_dir, "manifest.json")
    with open(out_path, "w") as f:
        json.dump(manifest, f, indent=2, sort_keys=False)
        f.write("\n")
    total = sum(len(p["components"]) for p in manifest["platforms"].values())
    print(f"Latest manifest written to {out_path} "
          f"({len(manifest['platforms'])} platform(s), {total} component(s))")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
