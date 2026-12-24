"""Discover, verify and persist the latest published Desktop GitHub Release baseline."""

import json
import os
import re
import subprocess
import sys
from dataclasses import dataclass
from pathlib import Path
from urllib.parse import urlsplit
from urllib.request import Request, urlopen

from release.artifact_download import download_verified_artifact

DEFAULT_REPOSITORY = "databasus/databasus"
GITHUB_API_BASE = "https://api.github.com"
BASELINE_FILENAME = "baseline.json"
VERSIONS_FILENAME = "versions.json"

SEMVER_PATTERN = re.compile(r"^([0-9]+)\.([0-9]+)\.([0-9]+)$")
SHA256_PATTERN = re.compile(r"^[a-f0-9]{64}$")
COMMIT_PATTERN = re.compile(r"^[a-f0-9]{40}$")

REQUIRED_TARGETS: tuple[tuple[str, str], ...] = (
    ("win32-x64", "windows"),
    ("linux-x64", "deb"),
    ("linux-arm64", "deb"),
    ("linux-x64", "rpm"),
    ("linux-arm64", "rpm"),
    ("linux-x64", "pacman"),
)


@dataclass(frozen=True)
class ReleaseAsset:
    name: str
    url: str
    sha256: str


@dataclass(frozen=True)
class ReleaseBaseline:
    tag: str
    version: str
    revision: str
    assets: dict[str, ReleaseAsset]


@dataclass(frozen=True)
class PackageVersions:
    baseline_version: str
    baseline_revision: str
    candidate_version: str
    candidate_revision: str


def get_asset_name(target: str, method: str, version: str) -> str:
    if (target, method) == ("win32-x64", "windows"):
        return f"Databasus-{version}-x64.exe"

    arch_by_target = {"linux-x64": "amd64", "linux-arm64": "arm64"}
    if target not in arch_by_target:
        raise ValueError(f"unsupported Desktop target: {target}")

    suffix_by_method = {"deb": "deb", "rpm": "rpm", "pacman": "pkg.tar.zst"}
    if method not in suffix_by_method:
        raise ValueError(f"unsupported Desktop packaging method: {method}")

    return f"databasus-desktop_{version}_{arch_by_target[target]}.{suffix_by_method[method]}"


def get_required_asset_names(version: str) -> tuple[str, ...]:
    return tuple(get_asset_name(target, method, version) for target, method in REQUIRED_TARGETS)


def get_candidate_version(baseline_version: str) -> str:
    match = SEMVER_PATTERN.fullmatch(baseline_version)
    if match is None:
        raise ValueError(f"expected baseline version X.Y.Z, got {baseline_version!r}")

    return f"{int(match.group(1)) + 1}.0.0"


def get_github_token() -> str:
    token = (os.getenv("GH_TOKEN") or os.getenv("GITHUB_TOKEN") or "").strip()
    if token:
        return token

    try:
        result = subprocess.run(
            ["gh", "auth", "token"],
            capture_output=True,
            text=True,
            check=False,
            timeout=5,
        )
    except OSError, subprocess.TimeoutExpired:
        return ""

    return result.stdout.strip() if result.returncode == 0 else ""


def get_github_headers() -> dict[str, str]:
    headers = {
        "Accept": "application/vnd.github+json",
        "User-Agent": "databasus-desktop-e2e",
    }
    token = get_github_token()
    if token:
        headers["Authorization"] = f"Bearer {token}"

    return headers


def fetch_json(url: str) -> object:
    source = urlsplit(url)
    if (
        source.username
        or source.password
        or source.scheme not in {"http", "https"}
        or (source.scheme == "http" and source.hostname not in {"127.0.0.1", "::1"})
    ):
        raise ValueError("GitHub API request requires a credential-free HTTPS URL")

    request = Request(url, headers=get_github_headers())
    # The scheme allowlist above rejects local files; urllib also rejects redirects to file URLs.
    # nosemgrep: python.lang.security.audit.dynamic-urllib-use-detected.dynamic-urllib-use-detected
    with urlopen(request, timeout=30) as response:
        return json.loads(response.read().decode("utf-8"))


def resolve_tag_revision(repository: str, tag: str, *, api_base: str = GITHUB_API_BASE) -> str:
    base = api_base.rstrip("/")
    payload = fetch_json(f"{base}/repos/{repository}/git/ref/tags/{tag}")
    if not isinstance(payload, dict) or not isinstance(payload.get("object"), dict):
        raise ValueError(f"invalid GitHub tag ref payload for {tag}")

    target_object: dict[str, object] = payload["object"]
    for _ in range(4):
        object_type = target_object.get("type")
        object_sha = target_object.get("sha")
        if not isinstance(object_sha, str) or not COMMIT_PATTERN.fullmatch(object_sha):
            raise ValueError(f"invalid commit SHA for tag {tag}: {object_sha!r}")

        if object_type == "commit":
            return object_sha

        if object_type != "tag":
            raise ValueError(f"unexpected tag target type for {tag}: {object_type!r}")

        tag_payload = fetch_json(f"{base}/repos/{repository}/git/tags/{object_sha}")
        if not isinstance(tag_payload, dict) or not isinstance(tag_payload.get("object"), dict):
            raise ValueError(f"invalid annotated tag payload for {tag}")

        target_object = tag_payload["object"]

    raise ValueError(f"tag {tag} did not resolve to a commit")


def extract_release_assets(
    release: dict[str, object], version: str
) -> dict[str, ReleaseAsset] | None:
    raw_assets = release.get("assets")
    if not isinstance(raw_assets, list):
        return None

    assets_by_name: dict[str, ReleaseAsset] = {}
    for entry in raw_assets:
        if not isinstance(entry, dict):
            continue

        name = entry.get("name")
        url = entry.get("browser_download_url")
        digest = entry.get("digest")
        if not isinstance(name, str) or not isinstance(url, str) or not isinstance(digest, str):
            continue

        if not digest.startswith("sha256:"):
            continue

        sha256 = digest.removeprefix("sha256:")
        if not SHA256_PATTERN.fullmatch(sha256):
            continue

        assets_by_name[name] = ReleaseAsset(name=name, url=url, sha256=sha256)

    required_names = get_required_asset_names(version)
    if not all(name in assets_by_name for name in required_names):
        return None

    return {name: assets_by_name[name] for name in required_names}


def discover_release_baseline(
    *,
    repository: str | None = None,
    pinned_version: str | None = None,
    api_base: str = GITHUB_API_BASE,
) -> ReleaseBaseline:
    repo = repository or os.getenv("DATABASUS_DESKTOP_RELEASE_REPO") or DEFAULT_REPOSITORY
    pinned = pinned_version or os.getenv("DATABASUS_DESKTOP_BASELINE_VERSION")
    base = api_base.rstrip("/")

    if pinned:
        version = pinned.lstrip("v")
        if SEMVER_PATTERN.fullmatch(version) is None:
            raise ValueError(f"expected baseline version X.Y.Z, got {pinned!r}")

        tag = f"v{version}"
        release = fetch_json(f"{base}/repos/{repo}/releases/tags/{tag}")
        if not isinstance(release, dict):
            raise ValueError(f"invalid GitHub release payload for {tag}")

        assets = extract_release_assets(release, version)
        if assets is None:
            raise ValueError(
                f"release {tag} is missing required Desktop installers or SHA256 digests"
            )

        revision = resolve_tag_revision(repo, tag, api_base=base)
        return ReleaseBaseline(tag=tag, version=version, revision=revision, assets=assets)

    releases = fetch_json(f"{base}/repos/{repo}/releases?per_page=30")
    if not isinstance(releases, list):
        raise ValueError("invalid GitHub releases list payload")

    for release in releases:
        if not isinstance(release, dict) or release.get("draft") or release.get("prerelease"):
            continue

        tag = release.get("tag_name")
        if not isinstance(tag, str) or not tag.startswith("v"):
            continue

        version = tag.removeprefix("v")
        if SEMVER_PATTERN.fullmatch(version) is None:
            continue

        assets = extract_release_assets(release, version)
        if assets is None:
            continue

        revision = resolve_tag_revision(repo, tag, api_base=base)
        return ReleaseBaseline(tag=tag, version=version, revision=revision, assets=assets)

    raise ValueError(f"no published GitHub release in {repo} contains all six Desktop installers")


def download_release_asset(
    baseline: ReleaseBaseline, target: str, method: str, destination_dir: Path
) -> Path:
    asset_name = get_asset_name(target, method, baseline.version)
    asset = baseline.assets.get(asset_name)
    if asset is None:
        raise ValueError(f"baseline {baseline.tag} does not include {asset_name}")

    destination_dir.mkdir(parents=True, exist_ok=True)
    destination = destination_dir / asset.name
    download_verified_artifact(asset.url, destination, asset.sha256)
    return destination


def write_baseline(directory: Path, baseline: ReleaseBaseline) -> Path:
    directory.mkdir(parents=True, exist_ok=True)
    payload = {
        "tag": baseline.tag,
        "version": baseline.version,
        "revision": baseline.revision,
        "assets": {
            name: {"name": asset.name, "url": asset.url, "sha256": asset.sha256}
            for name, asset in baseline.assets.items()
        },
    }
    destination = directory / BASELINE_FILENAME
    destination.write_text(json.dumps(payload, indent=2) + "\n", encoding="utf-8")
    return destination


def read_baseline(directory: Path) -> ReleaseBaseline:
    payload = json.loads((directory / BASELINE_FILENAME).read_text(encoding="utf-8"))
    if not isinstance(payload, dict):
        raise ValueError("invalid baseline.json payload")

    tag = payload.get("tag")
    version = payload.get("version")
    revision = payload.get("revision")
    raw_assets = payload.get("assets")
    if (
        not isinstance(tag, str)
        or not isinstance(version, str)
        or SEMVER_PATTERN.fullmatch(version) is None
        or not isinstance(revision, str)
        or COMMIT_PATTERN.fullmatch(revision) is None
        or not isinstance(raw_assets, dict)
    ):
        raise ValueError("invalid baseline.json fields")

    assets: dict[str, ReleaseAsset] = {}
    for name, entry in raw_assets.items():
        if (
            not isinstance(name, str)
            or not isinstance(entry, dict)
            or not isinstance(entry.get("name"), str)
            or not isinstance(entry.get("url"), str)
            or not isinstance(entry.get("sha256"), str)
            or SHA256_PATTERN.fullmatch(entry["sha256"]) is None
        ):
            raise ValueError(f"invalid baseline.json asset entry: {name!r}")

        assets[name] = ReleaseAsset(name=entry["name"], url=entry["url"], sha256=entry["sha256"])

    return ReleaseBaseline(tag=tag, version=version, revision=revision, assets=assets)


def load_or_discover_baseline(cache_dir: Path | None = None) -> ReleaseBaseline:
    if cache_dir is not None and (cache_dir / BASELINE_FILENAME).is_file():
        return read_baseline(cache_dir)

    return discover_release_baseline()


def write_versions(directory: Path, versions: PackageVersions) -> Path:
    directory.mkdir(parents=True, exist_ok=True)
    payload = {
        "baseline_version": versions.baseline_version,
        "baseline_revision": versions.baseline_revision,
        "candidate_version": versions.candidate_version,
        "candidate_revision": versions.candidate_revision,
    }
    destination = directory / VERSIONS_FILENAME
    destination.write_text(json.dumps(payload, indent=2) + "\n", encoding="utf-8")
    return destination


def read_versions(directory: Path) -> PackageVersions:
    payload = json.loads((directory / VERSIONS_FILENAME).read_text(encoding="utf-8"))
    if not isinstance(payload, dict):
        raise ValueError("invalid versions.json payload")

    fields: dict[str, str] = {}
    for key in (
        "baseline_version",
        "baseline_revision",
        "candidate_version",
        "candidate_revision",
    ):
        value = payload.get(key)
        if not isinstance(value, str) or not value:
            raise ValueError(f"missing {key} in versions.json")

        fields[key] = value

    if SEMVER_PATTERN.fullmatch(fields["baseline_version"]) is None:
        raise ValueError(f"invalid baseline_version: {fields['baseline_version']!r}")

    if SEMVER_PATTERN.fullmatch(fields["candidate_version"]) is None:
        raise ValueError(f"invalid candidate_version: {fields['candidate_version']!r}")

    if COMMIT_PATTERN.fullmatch(fields["baseline_revision"]) is None:
        raise ValueError(f"invalid baseline_revision: {fields['baseline_revision']!r}")

    if COMMIT_PATTERN.fullmatch(fields["candidate_revision"]) is None:
        raise ValueError(f"invalid candidate_revision: {fields['candidate_revision']!r}")

    return PackageVersions(
        baseline_version=fields["baseline_version"],
        baseline_revision=fields["baseline_revision"],
        candidate_version=fields["candidate_version"],
        candidate_revision=fields["candidate_revision"],
    )


def main(args: list[str]) -> int:
    if len(args) == 2 and args[0] == "prepare":
        baseline = discover_release_baseline()
        write_baseline(Path(args[1]), baseline)
        print(get_candidate_version(baseline.version))
        return 0

    print("Usage: release_baseline.py prepare <directory>", file=sys.stderr)
    return 2


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
