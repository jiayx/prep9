"""Synthetic recordings exercise the timing checks without any exam assets."""

import shutil
import subprocess
import tempfile
import unittest
from pathlib import Path

from normalize_listening_pause import normalize_pause


@unittest.skipUnless(shutil.which("ffmpeg") and shutil.which("ffprobe"), "requires FFmpeg")
class NormalizePauseTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.source = Path(tmp.name) / "it's an input.mp3"
        self.output = Path(tmp.name) / "checked.mp3"

    def record(self, duration, *, channels=1, extra=False):
        # Include low-level negative samples to catch checking unsigned bytes
        # instead of signed PCM samples. The second sound is on the right only.
        signal = "0.15*sin(2*PI*440*t)*lt(t,0.5) - 0.0001"
        if channels == 2:
            signal += "|" + signal
        if extra:
            signal += " + 0.15*sin(2*PI*550*t)*between(t,1.3,1.7)"
        subprocess.run([
            "ffmpeg", "-nostdin", "-v", "error", "-f", "lavfi", "-i",
            f"aevalsrc='{signal}':s=44100:d={duration}", "-c:a", "libmp3lame",
            "-b:a", "128k", str(self.source),
        ], check=True)
        self.original = self.source.read_bytes()

    def check_pause(self, duration, target, channels):
        self.record(duration, channels=channels)
        old, new = normalize_pause(self.source, self.output, 0.5, target)
        self.assertAlmostEqual(old, duration - 0.5, delta=0.03)
        self.assertAlmostEqual(new, target, delta=0.055)
        self.assertEqual(self.source.read_bytes(), self.original)
        with self.assertRaises(FileExistsError):
            normalize_pause(self.source, self.output, 0.5, target)

    def test_trim_stereo(self):
        self.check_pause(3, 1, 2)

    def test_extend_mono(self):
        self.check_pause(0.6, 2, 1)

    def test_reject_following_announcement(self):
        self.record(2, channels=2, extra=True)
        with self.assertRaisesRegex(ValueError, "another announcement"):
            normalize_pause(self.source, self.output, 0.5, 0.5)
        self.assertFalse(self.output.exists())
        self.assertEqual(self.source.read_bytes(), self.original)

    def test_reject_invalid_cue(self):
        self.record(1)
        for end in (-1, 2, float("nan")):
            with self.subTest(end=end), self.assertRaises(ValueError):
                normalize_pause(self.source, self.output, end, 1)
        self.assertFalse(self.output.exists())


if __name__ == "__main__":
    unittest.main()
