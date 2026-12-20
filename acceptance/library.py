"""Verify the explicit offline library against sibling flow checkouts. Never execute YAML."""

from pathlib import Path
import hashlib, json, sys

root = Path(__file__).resolve().parents[2]
dest = root / "blackdagger/internal/management/library.json"


def generate():
    data = []
    for category in ("default", "cart", "devsecops"):
        folder = root / "flow" / ("blackdagger-" + category) / "portable"
        index = json.loads((folder / "index.json").read_text())
        if folder.is_symlink() or index["version"] != 1:
            raise ValueError("UNSAFE_LIBRARY")
        for r in index["templates"]:
            key = r["id"]
            if (
                not key.isascii()
                or not key.replace("-", "").isalnum()
                or any(t["id"] == key for t in data)
            ):
                raise ValueError("INVALID_NAME")
            path = folder / (key + ".yaml")
            if path.is_symlink() or not path.is_file() or path.stat().st_size > 8192:
                raise ValueError("INVALID_TEMPLATE")
            raw = path.read_bytes()
            if hashlib.sha256(raw).hexdigest() != r["sha256"]:
                raise ValueError("UNREVIEWED_TEMPLATE")
            data.append(dict(**r, category=category, yaml=raw.decode()))
    return json.dumps(data, indent=2) + "\n"


if __name__ == "__main__":
    text = generate()
    if sys.argv[1:] == ["--sync"]:
        dest.write_text(text)
    if dest.read_text() != text:
        sys.exit("LIBRARY_OUT_OF_DATE")
    print("LIBRARY_OK", len(json.loads(text)))
