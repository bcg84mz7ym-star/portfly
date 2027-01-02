import tempfile
import unittest
from pathlib import Path
from zipfile import ZipFile
import tarfile
import re

from package_release import archive, checksums, verify_notices


class PackagingTests(unittest.TestCase):
    def test_platform_archives_keep_notices_and_linux_execute_bit(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            stage = root / "stage"
            stage.mkdir()
            (stage / "LICENSE").write_text("project notice", encoding="utf-8")
            (stage / "third-party").mkdir()
            (stage / "third-party" / "LICENSE").write_text("dependency notice", encoding="utf-8")
            linux = stage / "portfly"
            linux.write_bytes(b"elf fixture")
            linux.chmod(0o644)  # Hosts without Unix execute bits must still produce a runnable tar member.
            archive(stage, root / "linux.tar.gz", "linux")
            with tarfile.open(root / "linux.tar.gz") as tar:
                self.assertEqual(tar.getnames(), ["LICENSE", "portfly", "third-party/LICENSE"])
                self.assertEqual(tar.getmember("portfly").mode, 0o755)
            linux.rename(stage / "portfly.exe")
            archive(stage, root / "windows.zip", "windows")
            with ZipFile(root / "windows.zip") as z:
                self.assertEqual(z.namelist(), ["LICENSE", "portfly.exe", "third-party/LICENSE"])
                self.assertIsNone(z.testzip())

    def test_archive_launch_instructions_and_toolchain(self):
        from package_release import stage_docs

        cases = (
            ("linux", "portfly", "./portfly", "sh", "/tmp/private-stage/portfly"),
            ("windows", "portfly.exe", r".\portfly.exe", "powershell", r"C:\build temp\private-stage\portfly.exe"),
        )
        for platform, binary, launch, shell, build_path in cases:
            with self.subTest(platform=platform), tempfile.TemporaryDirectory() as tmp:
                root = Path(tmp)
                stage = root / "stage"
                stage.mkdir()
                (stage / binary).touch()
                metadata = f"{build_path}: go1.26.12\n\tpath\tportfly\n\tbuild\tGOARCH=amd64"
                stage_docs(stage, "v1.2.3", "a" * 40, platform, metadata)
                destination = root / ("release.tar.gz" if platform == "linux" else "release.zip")
                archive(stage, destination, platform)
                if platform == "linux":
                    with tarfile.open(destination) as tar:
                        members = tar.getnames()
                        readme = tar.extractfile("README.md")
                        buildinfo = tar.extractfile("BUILDINFO.txt")
                        assert readme is not None and buildinfo is not None
                        with readme, buildinfo:
                            docs = readme.read().decode()
                            info = buildinfo.read().decode()
                else:
                    with ZipFile(destination) as z:
                        members = z.namelist()
                        docs = z.read("README.md").decode()
                        info = z.read("BUILDINFO.txt").decode()
                self.assertEqual(re.findall(rf"```{shell}\n(.+)\n```", docs), [launch])
                self.assertIn(launch[2:], members)
                for stale in ("bin/", "bin\\", "captures/", "TEST-RESULTS.md"):
                    self.assertNotIn(stale, docs)
                self.assertIn("Go toolchain: go1.26.12\n", info)
                self.assertIn("\tbuild\tGOARCH=amd64", info)
                self.assertNotIn("private-stage", info)

    def test_windows_only_module_without_notice_fails(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            dep = "github.com/mattn/go-localereader"
            metadata = f"\tdep\t{dep}\tv0.0.1\n"
            (root / "LICENSE").touch()
            toolchain = root / "third-party/go-toolchain"
            toolchain.mkdir(parents=True)
            (toolchain / "LICENSE").touch()
            (toolchain / "PATENTS").touch()
            with self.assertRaisesRegex(ValueError, "go-localereader"):
                verify_notices(root, metadata)
            notice = root / "third-party" / dep / "LICENSE"
            notice.parent.mkdir(parents=True)
            notice.write_text("notice", encoding="utf-8")
            verify_notices(root, metadata)

    def test_manifest_requires_both_platforms_and_uses_final_bytes(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            linux = root / "portfly-v1.2.3-linux-x64.tar.gz"
            windows = root / "portfly-v1.2.3-windows-x64.zip"
            linux.write_bytes(b"abc")
            with self.assertRaises(FileNotFoundError):
                checksums(root, "v1.2.3")
            windows.write_bytes(b"abc")
            manifest = checksums(root, "v1.2.3")
            digest = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
            self.assertEqual(manifest.read_text(), f"{digest}  {linux.name}\n{digest}  {windows.name}\n")
