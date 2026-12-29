from pathlib import Path
from zipfile import ZIP_DEFLATED, ZipFile


ROOT = Path(__file__).resolve().parents[1]
PACKAGE = ROOT / "build" / "deckmate-plugin.zip"
FILES = {
    "bin/deckmate-core": "build/linux-amd64/deckmate-core",
    "dist/index.js": "decky-plugin/dist/index.js",
    "dist/index.js.map": "decky-plugin/dist/index.js.map",
    "main.py": "decky-plugin/main.py",
    "package.json": "decky-plugin/package.json",
    "plugin.json": "decky-plugin/plugin.json",
    "LICENSE": "LICENSE",
    "README.md": "README.md",
}

for source in FILES.values():
    if not (ROOT / source).is_file():
        raise SystemExit(f"Build input missing: {source}")

with ZipFile(PACKAGE, "w", ZIP_DEFLATED) as archive:
    for destination, source in FILES.items():
        archive.write(ROOT / source, f"deckmate-plugin/{destination}")

with ZipFile(PACKAGE) as archive:
    if (bad_entry := archive.testzip()) is not None:
        raise SystemExit(f"Invalid archive entry: {bad_entry}")
    binary = archive.getinfo("deckmate-plugin/bin/deckmate-core")
    if not (binary.external_attr >> 16) & 0o111:
        raise SystemExit("Packaged core is not executable")

print(PACKAGE.relative_to(ROOT))
