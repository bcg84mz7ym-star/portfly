"""Build release downloads from a verified tag, without publishing anything."""

import argparse
import hashlib
import os
import re
import shutil
import subprocess
import tarfile
import tempfile
from pathlib import Path
from zipfile import ZIP_DEFLATED, ZipFile


TAG_PATTERN = r"v[0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z]+(?:[.-][0-9A-Za-z]+)*)?"
GO_VERSION = "go1.24.4"


def command(*args, cwd=None, env=None):
    return subprocess.check_output(args, cwd=cwd, env=env, encoding="utf-8").strip()


def resolve_tag(repo, tag, sha):
    if not re.fullmatch(TAG_PATTERN, tag) or not re.fullmatch(r"[0-9a-f]{40}", sha):
        raise ValueError("expected a version tag and a full lowercase commit SHA")
    resolved = command("git", "rev-parse", "--verify", f"refs/tags/{tag}^{{commit}}", cwd=repo)
    if resolved != sha:
        raise ValueError(f"tag {tag} resolves to {resolved}, not {sha}")
    return resolved


def archive_name(tag, platform):
    suffix = {"linux": "tar.gz", "windows": "zip"}[platform]
    return f"portfly-{tag}-{platform}-x64.{suffix}"


def verify_notices(stage, metadata):
    notices = stage / "third-party"
    required = [stage / "LICENSE", notices / "go-toolchain/LICENSE", notices / "go-toolchain/PATENTS"]
    for path in required:
        if not path.is_file():
            raise ValueError(f"missing notice: {path.name}")
    for line in metadata.splitlines():
        fields = line.split()
        if fields and fields[0] == "dep":
            _, module, version, *_ = fields
            folder = notices / module
            if not any(path.is_file() for path in folder.glob("LICENSE*")):
                raise ValueError(f"missing notice for {module} {version}")


def archive(stage, output, platform):
    files = sorted(path for path in stage.rglob("*") if path.is_file())
    if platform == "linux":
        with tarfile.open(output, "x:gz") as tar:
            for path in files:
                tar.add(path, arcname=path.relative_to(stage).as_posix())
    elif platform == "windows":
        with ZipFile(output, "x", compression=ZIP_DEFLATED) as z:
            for path in files:
                z.write(path, path.relative_to(stage).as_posix())
    else:
        raise ValueError(f"unsupported platform: {platform}")


def checksums(dist, tag):
    lines = []
    for platform in ("linux", "windows"):
        path = dist / archive_name(tag, platform)
        with path.open("rb") as asset:
            digest = hashlib.file_digest(asset, "sha256").hexdigest()
        lines.append(f"{digest}  {path.name}\n")
    manifest = dist / "SHA256SUMS-binaries.txt"
    with manifest.open("x", encoding="ascii", newline="\n") as stream:
        stream.writelines(lines)
    return manifest


def build(repo, dist, tag, sha, platform):
    commit = resolve_tag(repo, tag, sha)
    env = dict(os.environ, GOTOOLCHAIN="local", GOFLAGS="-mod=readonly", CGO_ENABLED="0")
    actual = command("go", "env", "GOHOSTOS", "GOHOSTARCH", "GOOS", "GOARCH", "GOVERSION", env=env).splitlines()
    if actual != [platform, "amd64", platform, "amd64", GO_VERSION]:
        raise ValueError(f"expected native {platform}/amd64 with {GO_VERSION}; got {actual}")
    dist.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=os.environ.get("RUNNER_TEMP") or os.environ.get("TMPDIR")) as tmp:
        root = Path(tmp)
        # Export the verified commit, not files from the workflow checkout.
        source_zip = root / "source.zip"
        subprocess.run(["git", "archive", "--format=zip", "-o", str(source_zip), commit], cwd=repo, check=True)
        source = root / "source"
        with ZipFile(source_zip) as z:
            z.extractall(source)
        stage = root / "stage"
        stage.mkdir()
        binary = stage / ("portfly.exe" if platform == "windows" else "portfly")
        for args in (("mod", "download"), ("mod", "verify"), ("test", "-count=1", "./..."), ("vet", "./..."),
                     ("build", "-trimpath", "-ldflags=-s -w", "-o", str(binary), ".")):
            subprocess.run(["go", *args], cwd=source, env=env, check=True)
        metadata = command("go", "version", "-m", str(binary), env=env)
        shutil.copyfile(source / "LICENSE", stage / "LICENSE")
        shutil.copytree(source / "third-party", stage / "third-party")
        shutil.copyfile(source / "README.md", stage / "README.md")
        verify_notices(stage, metadata)
        provenance = metadata.splitlines()[1:]
        (stage / "BUILDINFO.txt").write_text(f"Tag: {tag}\nCommit: {commit}\n" + "\n".join(provenance) + "\n", encoding="utf-8")
        if platform == "linux":
            binary.chmod(0o755)
        archive(stage, dist / archive_name(tag, platform), platform)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("command", choices=("build", "checksums"))
    parser.add_argument("--tag", required=True)
    parser.add_argument("--dist", type=Path, required=True)
    parser.add_argument("--repo", type=Path, default=Path.cwd())
    parser.add_argument("--sha")
    parser.add_argument("--platform", choices=("linux", "windows"))
    args = parser.parse_args()
    if not re.fullmatch(TAG_PATTERN, args.tag):
        parser.error("invalid version tag")
    if args.command == "build":
        if not args.sha or not args.platform:
            parser.error("build requires --sha and --platform")
        build(args.repo.resolve(), args.dist.resolve(), args.tag, args.sha, args.platform)
    else:
        checksums(args.dist, args.tag)


if __name__ == "__main__":
    main()
