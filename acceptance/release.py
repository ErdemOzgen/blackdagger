"""Build and independently check the offline management manifest. No publication."""

import os
import json
import subprocess
import sys
import unittest
import zipfile
from pathlib import Path
import build

out = build.OUT.parent
app = build.OUT / "blackdagger.exe"
manifest = out / "release-manifest.json"
sbom = out / "windows-components.cdx.json"


def read(f):
    return json.loads(f.read_text())


def sha(f):
    if not f.is_file() or f.is_symlink() or not f.stat().st_size:
        raise ValueError("MISSING_INPUT")
    return build.digest(f)


def require(ok):
    if not ok:
        raise ValueError("RELEASE_DRIFT")


def components():
    info = subprocess.check_output(["go", "version", "-m", app], text=True)
    require(
        all(
            s in info
            for s in [
                "path\t" + build.DIST_MODULE + "/cmd/management",
                "GOOS=windows",
                "GOARCH=amd64",
                "CGO_ENABLED=0",
                build.PIN,
            ]
        )
    )
    libraries = []
    locked = set((build.ROOT / "go.sum").read_text().splitlines())
    for line in info.splitlines():
        if line.strip().startswith("dep\t"):
            _, name, version, checksum = line.split()
            require(" ".join([name, version, checksum]) in locked)
            libraries.append(
                dict(
                    type="library",
                    name=name,
                    version=version,
                    properties=[{"name": "go:sum", "value": checksum}],
                )
            )
    require(bool(libraries))
    return dict(
        bomFormat="CycloneDX",
        specVersion="1.5",
        version=1,
        metadata={
            "component": dict(
                type="application",
                name="blackdagger",
                version=build.RELEASE,
                hashes=[{"alg": "SHA-256", "content": sha(app)}],
            )
        },
        components=libraries,
    )


def snapshot():
    report = read(build.OUT / "build-report.json")
    source = out / "candidate-source.json"
    require(sha(source) == report["sourceManifestSha256"])
    require(all(sha(build.ROOT / p) == h for p, h in read(source).items()))
    require(
        report["releaseVersion"] == build.RELEASE and report["toolchain"] == build.PIN
    )
    require(
        report["exeSha256"] == sha(app) and report["exeBytes"] == app.stat().st_size
    )
    require(
        report["uiManifestSha256"] == sha(build.LOCK)
        and build.assets() == read(build.LOCK)
    )
    require(build.RELEASE.encode() in app.read_bytes())
    require(read(sbom) == components())
    require(
        (build.OUT / "blackdagger.exe.sha256").read_text()
        == sha(app) + "  blackdagger.exe\n"
    )
    require(
        (build.OUT / "windows-owner.csv").read_text()
        == (build.PLAN / "windows-owner.csv")
        .read_text()
        .replace("PENDING_DIGEST", sha(app))
    )
    linux = build.ROOT / "blackdagger-linux"
    require(sha(linux) == sha(build.ROOT.parent / "blackcart/blackdagger-linux"))
    archive = out / "companion.zip"
    extension = build.ROOT.parent / "blackdagger-web-kit"
    require(sha(archive) == sha(extension / "dist/companion.zip"))
    with zipfile.ZipFile(archive) as z:
        info = json.loads(z.read("manifest.json"))
        require(info["version"] == read(extension / "package.json")["version"])
        for entry in z.namelist():
            require(not Path(entry).is_absolute() and ".." not in Path(entry).parts)
            require(z.read(entry) == (extension / "src" / entry).read_bytes())
        # Standalone builds use a pinned copy. Verify it against the source in this release.
        require(
            (build.WEB / "blackdagger.png").read_bytes()
            == (build.ROOT / "assets/images/blackdaggerReadme.png").read_bytes()
        )
        shared = {
            "workspace.js",
            "workspace.css",
            "blackdagger.png",
            "Inter-LICENSE.txt",
        }
        shared.update(f.name for f in build.WEB.glob("*.woff2"))
        for name in shared:
            require(z.read("companion/" + name) == (build.WEB / name).read_bytes())
    version = subprocess.check_output(
        [build.ROOT / "bin/management", "version"], text=True
    ).strip()
    require(version == build.RELEASE)
    distribution = read(out / "docker-distribution.json")
    rows = distribution["results"]
    require(distribution["status"] == "PASS" and len(rows) == 4)
    require(
        {(r["repo"], r["layout"]) for r in rows}
        == {
            (name, layout)
            for name in ("blackdagger", "blackcart")
            for layout in ("home", "xdg")
        }
    )
    for r in rows:
        require(
            r["binarySha256"] == sha(linux)
            and r["processes"] == 1
            and r["starts"] == 2
            and r["layers"] > 0
            and r["originalFiles"] == 6
        )
        require(
            r["priorReaderSha256"]
            == sha(
                Path(
                    os.environ.get(
                        "QA_PREVIOUS_LINUX", out / "archive/linux-2.1/blackdagger-linux"
                    )
                )
            )
        )
        require(
            r["image"].startswith("sha256:")
            and len(r["image"]) == 71
            and len(r["workspaceDigest"]) == 64
        )
    return dict(
        version=version,
        toolchain=build.PIN,
        windowsSha256=sha(app),
        linuxSha256=sha(linux),
        hostSha256=sha(build.ROOT / "bin/management"),
        sourceSha256=sha(source),
        embeddedUiSha256=sha(build.LOCK),
        apiSchema=2,
        workspaceSchema=2,
        inventorySchema=read(build.ROOT / "inventory.json")["schema"],
        sbomSha256=sha(sbom),
        companionSha256=sha(archive),
        companionVersion=info["version"],
        dockerImages=rows,
        dockerReportSha256=sha(out / "docker-distribution.json"),
        promotion=False,
    )


def compare_embedded():
    files = {build.WEB / key: value for key, value in read(build.LOCK).items()}
    library = build.WEB.parent / "library.json"
    files[library] = read(out / "candidate-source.json")[
        "internal/management/library.json"
    ]
    release = read(manifest)
    results = []
    for target, path in [
        ("windows", app),
        ("linux", build.ROOT / "blackdagger-linux"),
        ("host", build.ROOT / "bin/management"),
    ]:
        require(sha(path) == release[target + "Sha256"])
        raw = path.read_bytes()
        for asset, expected in files.items():
            require(sha(asset) == expected and asset.read_bytes() in raw)
        results.append(
            dict(
                target=target,
                binarySha256=sha(path),
                resources=len(files),
                status="PASS",
            )
        )
    return dict(
        executionClass="STATIC_EMBEDDED_BYTES",
        results=results,
        assets={p.name: h for p, h in files.items()},
    )


def verify(data):
    require(data == snapshot())


class Release(unittest.TestCase):
    def test_W03_binary_resources(self):
        results = compare_embedded()
        self.assertEqual(len(results["results"]), 3)
        build.dump(out / "embedded-parity.json", results)

    def test_K09_identity(self):
        verify(read(manifest))

    def test_K09_tamper(self):
        altered = dict(read(manifest), windowsSha256="0" * 64)
        with self.assertRaisesRegex(ValueError, "RELEASE_DRIFT"):
            verify(altered)
        verify(read(manifest))


if __name__ == "__main__":
    if sys.argv[1:] == ["stage"]:
        if manifest.exists() or (sbom.exists() and read(sbom) != components()):
            raise SystemExit("FRESH_OUTPUT_REQUIRED")
        build.dump(sbom, components())
        build.dump(manifest, snapshot())
    else:
        unittest.main(verbosity=2)
