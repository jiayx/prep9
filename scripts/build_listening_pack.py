"""Package a staged four-part listening test after checking its MP3 starts."""

from __future__ import annotations

import argparse
import subprocess
import tempfile
import zipfile
from pathlib import Path

if __package__:
    from .listening_mp3 import check_archive, repair_start
else:
    from listening_mp3 import check_archive, repair_start


def package(folder: Path, output: Path) -> None:
    """Repair safe cuts in the staging directory, then publish a verified ZIP."""
    folder = folder.resolve(strict=True)
    if output.resolve().is_relative_to(folder):
        raise ValueError("write the pack outside its staging directory")
    files = {p.relative_to(folder).as_posix(): p for p in sorted(folder.rglob("*")) if p.is_file()}
    for name in ("manifest.json", "test.json", *(f"audio/p{i}.mp3" for i in range(1, 5))):
        if name not in files:
            raise ValueError(f"missing staged file: {name}")
    for path in files.values():
        if path.suffix.lower() == ".mp3":
            try:
                repair_start(path)
            except ValueError as err:
                raise ValueError(f"{path}: {err}") from err

    output.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=output.parent) as directory:
        candidate = Path(directory) / output.name
        with zipfile.ZipFile(candidate, "w") as archive:
            for name, path in files.items():
                compression = zipfile.ZIP_DEFLATED if path.suffix == ".json" else zipfile.ZIP_STORED
                archive.write(path, name, compress_type=compression)
        with zipfile.ZipFile(candidate) as archive:
            check_archive(archive)
            for name, path in files.items():
                if archive.read(name) != path.read_bytes():
                    raise ValueError(f"staged file changed during packaging: {path}")
        candidate.replace(output)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("folder", type=Path, help="working copy of the test to package")
    parser.add_argument("output", type=Path, help="output ZIP or .ielts path")
    args = parser.parse_args()
    try:
        package(args.folder, args.output)
    except (OSError, ValueError, zipfile.BadZipFile, subprocess.CalledProcessError) as error:
        parser.error(str(error))
