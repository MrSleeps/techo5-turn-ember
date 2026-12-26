#!/usr/bin/env python3
"""Generate a TECHO5 self-install entry from the actual build artifacts."""
import argparse
import hashlib
import json
import re
from pathlib import Path
from urllib.parse import urlsplit

DEFAULT_REPOSITORY = "MrSleeps/techo5-turn-ember"
ADDON_ID = "techo5-turn-ember"
CAPABILITIES = ["turn.style", "voice.events"]


def pin(path: Path, base_url: str) -> dict:
    data = path.read_bytes()
    if not data:
        raise ValueError(f"empty artifact: {path}")
    return {
        "url": f"{base_url}/{path.name}",
        "sha256": hashlib.sha256(data).hexdigest(),
        "size": len(data),
    }


def make_entry(dist: Path, repository: str = DEFAULT_REPOSITORY,
               base_url: str | None = None) -> dict:
    if not re.fullmatch(r"[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+", repository):
        raise ValueError("repository must be owner/name")
    manifest_path = dist / "addon.json"
    manifest = json.loads(manifest_path.read_bytes())
    version = manifest["version"]
    if not isinstance(version, str) or not re.fullmatch(r"\d+\.\d+\.\d+(?:-[A-Za-z0-9.-]+)?", version):
        raise ValueError("expected a version without a leading v")
    if (manifest["id"] != ADDON_ID or manifest["command"] != [ADDON_ID]
            or manifest["root"] is not False or manifest["ports"] != []
            or manifest["api"] != 1 or manifest["capabilities"] != CAPABILITIES):
        raise ValueError("unexpected manifest permissions or identity; review entry requirements")
    repo_url = f"https://github.com/{repository}"
    base_url = (base_url or f"{repo_url}/releases/download/v{version}").rstrip("/")
    parsed = urlsplit(base_url)
    if (parsed.scheme not in ("http", "https") or not parsed.hostname
            or parsed.username or parsed.password or parsed.query or parsed.fragment):
        raise ValueError("base URL must be HTTP(S), with no credentials, query or fragment")
    return {
        "id": ADDON_ID,
        "name": "Ember",
        "author": repository.split("/")[0],
        "summary": "Warm amber, antique gold and champagne ring lighting for voice turns.",
        "repo": repo_url,
        "page": f"{repo_url}#readme",
        "versions": [{
            "version": version,
            "requires": ["api1", "turn1", "voice1"],
            "min_techo5": {"dot": "v1.0.100"},
            "binaries": {
                arch: pin(dist / f"{ADDON_ID}-{arch}", base_url)
                for arch in ("arm", "arm64")
            },
            "manifest": pin(manifest_path, base_url),
            "ports": manifest["ports"],
            "root": manifest["root"],
            "memory_mb": manifest["memory_mb"],
            "disk_mb": 8,
            "api": manifest["api"],
            "capabilities": manifest["capabilities"],
        }],
    }


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--dist", type=Path, default=Path("dist"))
    parser.add_argument("--repository", default=DEFAULT_REPOSITORY)
    parser.add_argument("--base-url", help="Override asset origin for local development")
    args = parser.parse_args()
    entry = make_entry(args.dist, args.repository, args.base_url)
    output = args.dist / "entry.json"
    output.write_text(json.dumps(entry, indent=2) + "\n", encoding="utf-8")
    print(f"Wrote {output}")


if __name__ == "__main__":
    main()
