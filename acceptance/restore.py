"""Copy an offline legacy snapshot to a new directory. No credentials are activated."""

import hashlib, tempfile, shutil, unittest, os
from pathlib import Path


def inventory(root):
    result = {}
    for path in root.rglob("*"):
        if path.is_symlink():
            raise ValueError("SYMLINK")
        if path.is_file():
            result[path.relative_to(root).as_posix()] = hashlib.sha256(
                path.read_bytes()
            ).hexdigest()
    return result


def restore(root, dest):
    before = inventory(root)
    if not before or root.resolve() in dest.resolve().parents:
        raise ValueError("INVALID_SOURCE")
    dest.mkdir(mode=0o700)
    for name in before:
        target = dest / name
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(root / name, target)
        target.chmod(0o600)
    if before != inventory(dest) or before != inventory(root):
        raise IOError("RESTORE_MISMATCH")
    return before


class Restore(unittest.TestCase):
    def test_G09(self):
        for config, data, history in [
            (".blackdagger", ".blackdagger", "data"),
            (".config/blackdagger", ".local/share/blackdagger", "history"),
        ]:
            with tempfile.TemporaryDirectory() as d:
                src = Path(d) / "offline"
                dest = Path(d) / "copy"
                for name, text in [
                    (config + "/config.yaml", "port: 8080"),
                    (config + "/dags/a.yaml", "name: example"),
                    (data + "/logs/a", "done"),
                    (data + "/" + history + "/a.dat", '{"RequestId":"run-1"}'),
                    (data + "/suspend/a", "true"),
                ]:
                    path = src / name
                    path.parent.mkdir(parents=True, exist_ok=True)
                    path.write_text(text)
                self.assertEqual(len(restore(src, dest)), 5)
                self.assertEqual(
                    (dest / data / history / "a.dat").read_text(),
                    '{"RequestId":"run-1"}',
                )
                self.assertEqual((dest / data / "suspend/a").read_text(), "true")


if __name__ == "__main__":
    unittest.main()
