"""Check the start and end of staged listening MP3s before packaging."""

from __future__ import annotations

import argparse
import os
import stat
import subprocess
import tempfile
import zipfile
from dataclasses import dataclass
from pathlib import Path


@dataclass(frozen=True)
class _Frame:
    start: int
    end: int
    mpeg1: bool
    channels: int
    crc: bool
    side: bytes

    @property
    def side_start(self) -> int:
        return self.start + (6 if self.crc else 4)

    @property
    def back(self) -> int:
        # Layer III main_data_begin counts bytes, using 9 bits in MPEG-1.
        if self.mpeg1:
            return self.side[0] << 1 | self.side[1] >> 7
        return self.side[0]

    def empty_mpeg1_granules(self) -> bool:
        # Skip main_data_begin, private bits and scfsi. Each granule/channel
        # record is 59 bits. Require zero part2_3_length, big_values and
        # scalefac_compress on every channel, including the second granule.
        bits = "".join(f"{n:08b}" for n in self.side)
        first = 18 if self.channels == 1 else 20
        return all(
            int(bits[i:i + 21], 2) == 0 and int(bits[i + 29:i + 33], 2) == 0
            for i in range(first, len(bits), 59)
        )


def _frame(data: bytes, start: int) -> _Frame:
    h = data[start:start + 4]
    if len(h) != 4 or h[0] != 0xFF or h[1] & 0xE6 != 0xE2:
        raise ValueError(f"expected MPEG Layer III frame at byte {start}")
    version = (h[1] >> 3) & 3
    bitrate_index = h[2] >> 4
    rate_index = (h[2] >> 2) & 3
    if version == 1 or bitrate_index in (0, 15) or rate_index == 3:
        raise ValueError(f"invalid or unsupported MP3 header at byte {start}")
    mpeg1 = version == 3
    if mpeg1:
        rates = (0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320)
    else:
        rates = (0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160)
    rate = (44100, 48000, 32000)[rate_index] // {3: 1, 2: 2, 0: 4}[version]
    length = (144000 if mpeg1 else 72000) * rates[bitrate_index] // rate + ((h[2] >> 1) & 1)
    channels = 1 if h[3] >> 6 == 3 else 2
    crc = h[1] & 1 == 0
    pos = start + (6 if crc else 4)
    size = (17 if channels == 1 else 32) if mpeg1 else (9 if channels == 1 else 17)
    if pos + size > start + length or start + length > len(data):
        raise ValueError(f"truncated MP3 frame at byte {start}")
    return _Frame(start, start + length, mpeg1, channels, crc, data[pos:pos + size])


def _first_audio(data: bytes) -> _Frame:
    start = 0
    while data.startswith(b"ID3", start):
        tag = data[start:start + 10]
        if len(tag) < 10 or tag[3] not in (2, 3, 4) or any(b & 0x80 for b in tag[6:]):
            raise ValueError("invalid ID3v2 header")
        size = 0
        for b in tag[6:]:
            size = size << 7 | b
        start += 10 + size
        if tag[3] == 4 and tag[5] & 0x10:
            start += 10

    frame = _frame(data, start)
    # The Xing/Info or VBRI frame describes the stream. It cannot supply
    # reservoir bytes to a decoder starting at the first audio frame.
    xing = start + 4 + len(frame.side)
    if data[xing:xing + 4] in (b"Info", b"Xing") or data[start + 36:start + 40] == b"VBRI":
        frame = _frame(data, frame.end)
    return frame


def check_start(data: bytes) -> None:
    """Reject leading frames that still point to bytes before the cut."""
    frame = _first_audio(data)
    available = 0
    while True:
        if frame.back > available:
            raise ValueError(
                f"MP3 frame at byte {frame.start} has main_data_begin={frame.back}, "
                f"only {available} preceding audio bytes available"
            )
        # At low bitrates even a second or third frame can reach across
        # the cut. Count payload bytes only, up to the maximum back-pointer.
        available += frame.end - frame.side_start - len(frame.side)
        if available >= (511 if frame.mpeg1 else 255) or data[frame.end:frame.end + 1] != b"\xff":
            return
        frame = _frame(data, frame.end)


def _has_id3v1(data: bytes) -> bool:
    # A TAG inside the last frame belongs to the audio. Only remove a
    # complete 128-byte trailer starting exactly on a frame boundary.
    end = len(data) - 128
    if end <= 0 or not data.startswith(b"TAG", end):
        return False
    frame = _first_audio(data)
    while frame.end < end:
        frame = _frame(data, frame.end)
    return frame.end == end


def check_track(data: bytes) -> None:
    check_start(data)
    if _has_id3v1(data):
        raise ValueError("trailing ID3v1 tag can hide the last MP3 frame during playback")


def check_archive(archive: zipfile.ZipFile) -> None:
    """Check what will actually be distributed, including previously staged files."""
    audio = [entry for entry in archive.infolist() if entry.filename.lower().endswith(".mp3")]
    if not audio:
        raise ValueError(f"{archive.filename}: missing MP3 audio")
    for entry in audio:
        try:
            check_track(archive.read(entry))
        except ValueError as err:
            raise ValueError(f"{archive.filename}/{entry.filename}: {err}") from err


def _fixed(data: bytes) -> bytes:
    frame = _first_audio(data)
    if not frame.back:
        return data
    if frame.crc or not frame.mpeg1 or not frame.empty_mpeg1_granules():
        raise ValueError(
            f"unsafe MP3 cut at byte {frame.start}, main_data_begin={frame.back}. "
            "Choose an independent frame or re-encode the cut."
        )
    # Only the unused pointer changes. In particular the low seven bits
    # of its second byte hold unrelated private and scfsi bits.
    pos = frame.side_start
    return data[:pos] + bytes((0, data[pos + 1] & 0x7F)) + data[pos + 2:]


def _pcm_hash(path: Path) -> bytes:
    return subprocess.check_output([
        "ffmpeg", "-nostdin", "-v", "error", "-xerror", "-threads", "1",
        "-i", str(path), "-map", "0:a:0", "-c:a", "pcm_f32le",
        "-f", "hash", "-hash", "sha256", "-",
    ])


def repair_start(path: Path) -> bool:
    """Repair only the leading reservoir pointer of a stream-copy cut."""
    return _repair(path, strip_id3v1=False)


def prepare_track(path: Path) -> bool:
    """Prepare a staging copy for gapless playback, verifying all decoded PCM."""
    return _repair(path, strip_id3v1=True)


def _repair(path: Path, *, strip_id3v1: bool) -> bool:
    if path.is_symlink() or not path.is_file():
        raise ValueError(f"expected a regular MP3 file: {path}")
    original = path.read_bytes()
    fixed = _fixed(original)
    check_start(fixed)
    # go-mp3/pcm v0.4.0 can skip the last audio frame when an ID3v1
    # trailer follows it. The playable length then disagrees with Len.
    if strip_id3v1 and _has_id3v1(fixed):
        fixed = fixed[:-128]
    if fixed is original:
        return False
    with tempfile.TemporaryDirectory(dir=path.parent, prefix=".mp3-check-") as directory:
        candidate = Path(directory) / "candidate.mp3"
        candidate.write_bytes(fixed)
        if _pcm_hash(path) != _pcm_hash(candidate):
            raise ValueError(f"decoded audio changed in {path}, refusing repair")
        if path.is_symlink() or path.read_bytes() != original:
            raise ValueError(f"file changed during verification: {path}")
        candidate.chmod(stat.S_IMODE(path.stat().st_mode))
        os.replace(candidate, path)
    return True


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--fix", action="store_true", help="repair empty first frames and strip trailing ID3v1 from staging copies")
    parser.add_argument("files", type=Path, nargs="+", help="MP3 files or pack archives to check")
    args = parser.parse_args()
    failures = repaired = 0
    for path in args.files:
        try:
            if path.suffix.lower() in (".zip", ".ielts"):
                if args.fix:
                    raise ValueError("repair the staged MP3 files and rebuild the pack")
                with zipfile.ZipFile(path) as archive:
                    check_archive(archive)
            elif args.fix:
                if prepare_track(path):
                    print(f"Repaired {path}")
                    repaired += 1
            else:
                check_track(path.read_bytes())
        except (OSError, ValueError, zipfile.BadZipFile, subprocess.CalledProcessError) as err:
            print(f"{path}: {err}")
            failures += 1
    print(f"Checked {len(args.files)} files, repaired {repaired}, failed {failures}")
    if failures:
        raise SystemExit(1)


if __name__ == "__main__":
    main()
