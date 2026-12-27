#!/usr/bin/env python3
"""Set the silent tail after a verified, final spoken cue in a pack MP3.

Find the end of the announcement in the decoded audio first. For a file with
another announcement later, measure the interval to that announcement instead.
This tool intentionally rejects a tail containing more speech.
"""

from __future__ import annotations

import argparse
import array
import hashlib
import json
import math
import os
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

if __package__:
    from .listening_mp3 import repair_start
else:
    from listening_mp3 import repair_start


def ffmpeg(*args: object) -> bytes:
    return subprocess.check_output(
        ["ffmpeg", "-nostdin", "-v", "error", "-xerror", *map(str, args)]
    )


def copy_mp3_segment(output: Path, *inputs_and_trim: object) -> None:
    """Copy into a working file, then make the first audio frame independent."""
    ffmpeg(*inputs_and_trim, "-map", "0:a:0", "-map_metadata", -1,
           "-c:a", "copy", "-write_xing", 1, output)
    repair_start(output)


def inspect_pcm(path: Path, end: float, rate: int, channels: int) -> tuple[float, bytes]:
    """Hash the spoken prefix and check silence using bounded memory."""
    stride = 2 * channels
    cut = round(end * rate) * stride
    # Allow for the release of the last consonant. Any later sound above
    # -50 dBFS needs a human check before changing the tail.
    quiet = cut + round(0.15 * rate) * stride
    signature = hashlib.sha256()
    size = 0
    has_sound = False
    cmd = ["ffmpeg", "-nostdin", "-v", "error", "-xerror", "-i", str(path),
           "-map", "0:a:0", "-f", "s16le", "-"]
    with subprocess.Popen(cmd, stdout=subprocess.PIPE) as proc:
        assert proc.stdout is not None
        while block := proc.stdout.read(256 * 1024):
            if size < cut:
                signature.update(block[:cut - size])
            if not has_sound and size + len(block) > quiet:
                tail = array.array("h")
                tail.frombytes(block[max(0, quiet - size):])
                if sys.byteorder != "little":
                    tail.byteswap()
                has_sound = max(tail) > 103 or min(tail) < -103
            size += len(block)
        if proc.wait():
            raise subprocess.CalledProcessError(proc.returncode, cmd)
    duration = size / (stride * rate)
    if end > duration:
        raise ValueError(f"cue ends at {end:.3f}s, past the audio end at {duration:.3f}s")
    if has_sound:
        raise ValueError("audio after the cue is not silent, check for another announcement")
    return duration, signature.digest()


def normalize_pause(src: Path, dst: Path, cue_end: float, seconds: float) -> tuple[float, float]:
    """Copy existing MP3 frames, verify the entire spoken prefix, and publish a new file."""
    if not (math.isfinite(cue_end) and cue_end > 0 and 0.2 <= seconds <= 120):
        raise ValueError("invalid cue end or requested pause")
    src = src.resolve(strict=True)
    if dst.exists() or dst.is_symlink():
        raise FileExistsError(dst)
    probe = subprocess.check_output([
        "ffprobe", "-v", "error", "-select_streams", "a:0", "-show_entries",
        "stream=codec_name,sample_rate,channels,bit_rate", "-of", "json", str(src),
    ])
    streams = json.loads(probe)["streams"]
    if not streams or streams[0]["codec_name"] != "mp3":
        raise ValueError("expected an MP3 recording")
    info = streams[0]
    rate, channels = int(info["sample_rate"]), int(info["channels"])
    before, signature = inspect_pcm(src, cue_end, rate, channels)
    target = cue_end + seconds
    dst.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=dst.parent) as directory:
        work = Path(directory).resolve()
        result = work / "result.mp3"
        inputs = ["-i", str(src)]
        if before < target:
            # Only the new silence is encoded. Fixed local names keep the concat
            # list independent of quoting or metacharacters in the source path.
            shutil.copyfile(src, work / "source.mp3")
            layout = "mono" if channels == 1 else "stereo"
            bitrate = round(int(info["bit_rate"]) / 1000)
            ffmpeg(
                "-f", "lavfi", "-i", f"anullsrc=r={rate}:cl={layout}",
                "-t", target - before + 0.25, "-c:a", "libmp3lame", "-b:a", f"{bitrate}k",
                "-write_xing", 0, "-id3v2_version", 0, work / "silence.mp3",
            )
            playlist = work / "join.txt"
            playlist.write_text("file source.mp3\nfile silence.mp3\n", encoding="ascii")
            inputs = ["-f", "concat", "-i", str(playlist)]
        copy_mp3_segment(result, *inputs, "-t", target)
        after, actual = inspect_pcm(result, cue_end, rate, channels)
        if actual != signature:
            raise ValueError("decoded speech changed, refusing to publish")
        if abs(after - target) > 2 * 1152 / rate:
            raise ValueError(f"expected {target:.3f}s of audio, decoded {after:.3f}s")
        # Both paths are on the same filesystem. A hard link publishes the
        # checked file atomically and fails if the output already exists.
        os.link(result, dst)
    return before - cue_end, after - cue_end


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("output", type=Path)
    parser.add_argument("--cue-end", required=True, type=float, help="end of speech in seconds")
    parser.add_argument("--seconds", required=True, type=float, help="announced checking time")
    args = parser.parse_args()
    try:
        old, new = normalize_pause(args.source, args.output, args.cue_end, args.seconds)
    except (OSError, ValueError, subprocess.CalledProcessError) as err:
        parser.error(str(err))
    print(f"Silent tail changed from {old:.3f}s to {new:.3f}s. Decoded speech is identical.")


if __name__ == "__main__":
    main()
