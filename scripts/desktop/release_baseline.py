"""Discover, verify and persist the latest published Desktop GitHub Release baseline."""

import json
import os
import re
import subprocess
import sys
from dataclasses import asdict, dataclass
from pathlib import Path
from urllib.parse import urlsplit
from urllib.request import Request, urlopen

from release.artifact_download import download_verified_artifact

DEFAULT_REPOSITORY = "databasus/databasus"
GITHUB_API_BASE = "https://api.github.com"
BASELINE_FILENAME = "baseline.json"
VERSIONS_FILENAME = "versions.json"

SEMVER_PATTERN = re.compile(r"^([0-9]+)\.([0-9]+)\.([0-9]+)$")
SHA256_PATTERN = re.compile(r"^sha256:[a-f0-9]{64}$")
COMMIT_PATTERN = re.compile(r"^[a-f0-9]{40}$")

LINUX_METHODS = {"linux-x64": ("deb", "rpm", "pacman"), "linux-arm64": ("deb", "rpm")}


def get_asset_name(target: str, method: str, version: str) -> str:
    if not SEMVER_PATTERN.fullmatch(version):
        raise ValueError("expected Desktop version X.Y.Z")
    if (target, method) == ("win32-x64", "windows"):
        return f"Databasus-{version}-x64.exe"
    if method not in LINUX_METHODS.get(target, ()):
        raise ValueError(f"unsupported {method} target {target}")

    arch = "amd64" if target == "linux-x64" else "arm64"
    suffix = "pkg.tar.zst" if method == "pacman" else method
    return f"databasus-desktop_{version}_{arch}.{suffix}"


def get_required_asset_names(version: str) -> tuple[str, ...]:
    return tuple(
        get_asset_name(target, method, version)
        for target, methods in LINUX_METHODS.items()
        for method in methods
    ) + (get_asset_name("win32-x64", "windows", version),)


@dataclass(frozen=True)
class ReleaseAsset:
    name: str
    browser_download_url: str
    digest: str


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


def get_candidate_version(baseline_version: str, *, release: str = "") -> str:
    match = SEMVER_PATTERN.fullmatch(baseline_version)
    if match is None:
        raise ValueError(f"expected baseline version X.Y.Z, got {baseline_version!r}")

    if not release:
        return f"{int(match.group(1)) + 1}.0.0"

    candidate = SEMVER_PATTERN.fullmatch(release)
    if not candidate or tuple(map(int, candidate.groups())) <= tuple(map(int, match.groups())):
        raise ValueError(f"Desktop version {release!r} must be newer than {baseline_version}")

    return release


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

        if SHA256_PATTERN.fullmatch(digest):
            assets_by_name[name] = ReleaseAsset(name, url, digest)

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
        version = pinned.removeprefix("v")
        if not SEMVER_PATTERN.fullmatch(version):
            raise ValueError(f"expected baseline version X.Y.Z, got {pinned!r}")

        releases = [fetch_json(f"{base}/repos/{repo}/releases/tags/v{version}")]
    else:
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

        if pinned and version != pinned.removeprefix("v"):
            raise ValueError(f"unexpected release tag: {tag}")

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
    download_verified_artifact(
        asset.browser_download_url, destination, asset.digest.removeprefix("sha256:")
    )
    return destination


def write_baseline(directory: Path, baseline: ReleaseBaseline) -> Path:
    directory.mkdir(parents=True, exist_ok=True)
    payload = {
        "version": baseline.version,
        "revision": baseline.revision,
        "assets": [asdict(asset) for asset in baseline.assets.values()],
    }
    destination = directory / BASELINE_FILENAME
    destination.write_text(json.dumps(payload), encoding="utf-8")
    return destination


def read_baseline(directory: Path) -> ReleaseBaseline:
    payload = json.loads((directory / BASELINE_FILENAME).read_text(encoding="utf-8"))
    if not isinstance(payload, dict):
        raise ValueError("invalid baseline.json payload")

    version = payload.get("version")
    revision = payload.get("revision")
    if (
        not isinstance(version, str)
        or not isinstance(revision, str)
        or not COMMIT_PATTERN.fullmatch(revision)
    ):
        raise ValueError("invalid baseline.json fields")

    assets = extract_release_assets(payload, version)
    if not assets:
        raise ValueError("invalid baseline.json assets")

    return ReleaseBaseline(f"v{version}", version, revision, assets)


def load_or_discover_baseline(cache_dir: Path | None = None) -> ReleaseBaseline:
    if cache_dir is not None and (cache_dir / BASELINE_FILENAME).is_file():
        return read_baseline(cache_dir)

    return discover_release_baseline()


def write_versions(directory: Path, versions: PackageVersions) -> Path:
    directory.mkdir(parents=True, exist_ok=True)
    destination = directory / VERSIONS_FILENAME
    destination.write_text(json.dumps(asdict(versions), indent=2) + "\n", encoding="utf-8")
    return destination


def read_versions(directory: Path) -> PackageVersions:
    payload = json.loads((directory / VERSIONS_FILENAME).read_text(encoding="utf-8"))
    if not isinstance(payload, dict):
        raise ValueError("invalid versions.json payload")

    for field in PackageVersions.__annotations__:
        value = payload.get(field)
        pattern = SEMVER_PATTERN if field.endswith("_version") else COMMIT_PATTERN
        if not isinstance(value, str) or not pattern.fullmatch(value):
            raise ValueError(f"invalid {field} in versions.json")

    return PackageVersions(**payload)


if __name__ == "__main__":
    if len(sys.argv) not in (3, 4) or sys.argv[1] != "prepare":
        raise SystemExit("usage: release_baseline.py prepare <directory> [release-version]")

    baseline = discover_release_baseline()
    write_baseline(Path(sys.argv[2]), baseline)
    print(
        get_candidate_version(baseline.version, release=sys.argv[3] if len(sys.argv) == 4 else "")
    )
