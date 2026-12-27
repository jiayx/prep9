"""MP3 boundary checks using synthetic frames and FFmpeg stream copies."""

import shutil
import tempfile
import unittest
import zipfile
from pathlib import Path
from unittest.mock import patch

import listening_mp3 as mp3
from build_listening_pack import package
from normalize_listening_pause import copy_mp3_segment, ffmpeg


def frame(back=0, *, mono=False, crc=False, tag=b"", nonempty=None):
    # MPEG-1 Layer III, 128 kb/s, 44.1 kHz. Set private/scfsi bits to
    # nonzero values to detect an over-wide edit of main_data_begin.
    buf = bytearray(417)
    buf[:4] = bytes((255, 250 if crc else 251, 144, 192 if mono else 0))
    start = 6 if crc else 4
    buf[start:start + 2] = ((back << 7) | 0x55).to_bytes(2, "big")
    if nonempty is not None:
        bit = (18 if mono else 20) + 59 * nonempty + 11
        buf[start + bit // 8] |= 1 << (7 - bit % 8)
    pos = 21 if mono else 36
    buf[pos:pos + len(tag)] = tag
    return bytes(buf)


class FirstFrameTest(unittest.TestCase):
    def test_id3v1_must_begin_after_a_complete_frame(self):
        trailer = b"TAG" + bytes(125)
        stream = frame(tag=b"Info") + frame() + frame()
        mp3.check_track(stream[:-128] + trailer)
        with self.assertRaisesRegex(ValueError, "ID3v1"):
            mp3.check_track(stream + trailer)
        with self.assertRaisesRegex(ValueError, "truncated"):
            mp3.check_track(stream[:-129] + trailer)

    def test_only_the_unused_pointer_changes(self):
        id3 = b"ID3\x04\x00\x10\x00\x00\x01\x01" + bytes(129) + b"3DI" + bytes(7)
        for mono in (True, False):
            for tag in (b"", b"Xing", b"Info", b"VBRI"):
                for back in (1, 129, 130, 511):
                    with self.subTest(mono=mono, tag=tag, back=back):
                        prefix = id3
                        if tag:
                            prefix += frame(mono=mono and tag != b"VBRI", tag=tag)
                        following = frame(123, mono=mono, nonempty=0)
                        bad = prefix + frame(back, mono=mono) + following
                        good = prefix + frame(mono=mono) + following
                        with self.assertRaisesRegex(ValueError, "main_data_begin"):
                            mp3.check_start(bad)
                        self.assertEqual(mp3._fixed(bad), good)
                        self.assertIs(mp3._fixed(good), good)
                        mp3.check_start(good)

    def test_never_guess_on_missing_audio_or_crc(self):
        for mono in (True, False):
            for i in range(2 if mono else 4):
                with self.subTest(mono=mono, granule_channel=i):
                    with self.assertRaisesRegex(ValueError, "unsafe MP3 cut"):
                        mp3._fixed(frame(129, mono=mono, nonempty=i))
        with self.assertRaisesRegex(ValueError, "unsafe MP3 cut"):
            mp3._fixed(frame(129, crc=True))
        mp3.check_start(frame(crc=True))
        mpeg2 = b"\xff\xf3\x80\x00" + bytes(204)
        mp3.check_start(mpeg2)
        with self.assertRaisesRegex(ValueError, "unsafe MP3 cut"):
            mp3._fixed(mpeg2[:4] + b"\x01" + mpeg2[5:])

    def test_reject_invalid_headers(self):
        for data in (b"", b"ID3", b"ID3\x04\x00\x00\xff\x00\x00\x00",
                     b"\x00\x00\x00 ftypM4A ", frame(129)[:-1], frame(tag=b"Info")):
            with self.subTest(prefix=data[:10]):
                with self.assertRaises(ValueError):
                    mp3._fixed(data)

    def test_later_frame_cannot_reach_before_the_cut(self):
        # Only 381 bytes of a 417-byte stereo frame are main data.
        mp3.check_start(frame() + frame(381))
        with self.assertRaisesRegex(ValueError, "only 381"):
            mp3.check_start(frame(tag=b"Info") + frame() + frame(382))


class ListeningPackTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.stage = self.root / "stage"
        (self.stage / "audio").mkdir(parents=True)
        for name in ("test.json", "manifest.json", "timings.json"):
            (self.stage / name).write_bytes(b"{}\n")
        for number in range(1, 5):
            (self.stage / "audio" / f"p{number}.mp3").write_bytes(frame())
        self.track = self.stage / "audio/p2.mp3"
        self.output = self.root / "test.zip"

    def test_rejected_repair_preserves_original_and_previous_pack(self):
        package(self.stage, self.output)
        previous = self.output.read_bytes()
        self.track.write_bytes(frame(129))
        with patch.object(mp3, "_pcm_hash", side_effect=[b"before", b"after"]):
            with self.assertRaisesRegex(ValueError, "decoded audio changed"):
                package(self.stage, self.output)
        self.assertEqual(self.track.read_bytes(), frame(129))
        self.track.write_bytes(frame(129, nonempty=3))
        with self.assertRaisesRegex(ValueError, "p2.mp3.*unsafe MP3 cut"):
            package(self.stage, self.output)
        self.assertEqual(self.output.read_bytes(), previous)

    def test_reject_stale_archive(self):
        with zipfile.ZipFile(self.output, "w") as archive:
            archive.writestr("audio/p2.mp3", frame(129))
        with zipfile.ZipFile(self.output) as archive:
            with self.assertRaisesRegex(ValueError, "p2.mp3.*main_data_begin"):
                mp3.check_archive(archive)

    def test_staged_trailer_removal_requires_identical_audio(self):
        tagged = frame() + b"TAG" + bytes(125)
        self.track.write_bytes(tagged)
        with patch.object(mp3, "_pcm_hash", side_effect=[b"before", b"after"]):
            with self.assertRaisesRegex(ValueError, "decoded audio changed"):
                package(self.stage, self.output)
        self.assertEqual(self.track.read_bytes(), tagged)
        self.assertFalse(self.output.exists())

    @unittest.skipUnless(shutil.which("ffmpeg"), "requires FFmpeg")
    def test_staged_trailer_removal_preserves_audio_and_header(self):
        ffmpeg("-f", "lavfi", "-i", "sine=frequency=460:duration=1",
               "-c:a", "libmp3lame", "-y", self.track)
        original = self.track.read_bytes()
        self.track.write_bytes(original + b"TAG" + bytes(125))
        self.assertFalse(mp3.repair_start(self.track))
        package(self.stage, self.output)
        self.assertEqual(self.track.read_bytes(), original)
        self.assertFalse(mp3.prepare_track(self.track))
        with zipfile.ZipFile(self.output) as archive:
            self.assertEqual(archive.read("audio/p2.mp3"), original)

    @unittest.skipUnless(shutil.which("ffmpeg"), "requires FFmpeg")
    def test_stream_copy_and_cached_cut(self):
        original = self.root / "first second silent.mp3"
        ffmpeg("-f", "lavfi", "-i", "aevalsrc=0.2*sin(2*PI*360*t)*gt(t\\,1):s=44100:d=2",
               "-ac", 2, "-c:a", "libmp3lame", "-b:a", "128k", original)
        options = ("-i", original, "-ss", 0.35)
        raw = self.root / "cut.mp3"
        ffmpeg(*options, "-map", "0:a:0", "-map_metadata", -1, "-c:a", "copy", "-write_xing", 1, raw)
        copy_mp3_segment(self.track, "-y", *options)
        clean = self.track.read_bytes()
        mp3.check_start(clean)
        self.assertEqual(mp3._pcm_hash(raw), mp3._pcm_hash(self.track))
        self.assertFalse(mp3.repair_start(self.track))

        # Some encoders already make the cut independent. Force the same
        # unused 129-byte reference in the cached file on every platform.
        header = mp3._first_audio(clean)
        self.assertTrue(header.empty_mpeg1_granules())
        pos = header.side_start
        self.track.write_bytes(clean[:pos] + bytes((64, clean[pos + 1] | 128)) + clean[pos + 2:])
        package(self.stage, self.output)
        self.assertEqual(self.track.read_bytes(), clean)
        with zipfile.ZipFile(self.output) as archive:
            mp3.check_archive(archive)
            self.assertEqual(archive.read("audio/p2.mp3"), clean)
            self.assertEqual(archive.read("timings.json"), b"{}\n")


if __name__ == "__main__":
    unittest.main()
