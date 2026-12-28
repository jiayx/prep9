# Prep9 Pack Format Specification (`v1`)

`Prep9` is a pure-Go native exam client shell built with [MyGo](https://github.com/egoist/mygo).
**No exam questions, audio, or copyrighted assets are bundled in this repository.**
All exam content is loaded dynamically from self-contained `.zip` (or `.ielts`) packs, either subscribed via a remote `catalog.json` store URL or imported from local `.zip` files.

---

## 1. Store Catalog (`catalog.json`)

A catalog is a lightweight JSON index hosted at any HTTP(S) URL (e.g. Cloudflare R2, S3/OSS, GitHub Releases, NAS, or local HTTP server). Users may subscribe to one or more catalog URLs in the client's **Store** tab.

```json
{
  "schemaVersion": 1,
  "sourceName": "My IELTS Pack Store",
  "updatedAt": "2026-11-27T00:00:00Z",
  "packs": [
    {
      "id": "cam11-t1",
      "kind": "full-test",
      "book": "Cambridge IELTS 11",
      "testNumber": 1,
      "title": "Cambridge IELTS 11 — Test 1",
      "year": 2016,
      "version": "1.0.0",
      "sizeBytes": 31800000,
      "sha256": "optional-lowercase-hex-sha256",
      "tags": ["Academic", "Hiring a Public Room", "Fiddy Heritage Farm"],
      "downloadUrl": "https://example.com/packs/cam11-t1.zip"
    }
  ]
}
```

Use an RFC 3339 timestamp in `updatedAt` for the time the catalog was generated. Keep each pack's `id` stable across updates. The reading publisher adds `facets` for `Part`, `Frequency` (高频, 中频 or 低频) and `Month` (YYYY-MM) to both the catalog entry and its manifest.

### Comparing revisions

- `sha256` is the lowercase hexadecimal SHA-256 of the final ZIP. The client verifies it before installation.
- `contentSha256` identifies the exact test and review files. Exclude `manifest.json` and hidden files. For each file in ascending UTF-8 path order, concatenate its pack-relative path, one zero byte and the 32 raw bytes of its SHA-256 digest. Hash the concatenation with SHA-256 and use lowercase hex.
- `questionsSha256` identifies the assessed material. For single-passage reading packs, use the same path-and-digest algorithm on all `images/` files and a virtual file named `reading`. Its content is the reading section encoded as compact UTF-8 JSON with sorted keys. Omit passage subtitles, group IDs and layouts, and question explanations. Strip the trailing ` _____` from matching prompts. See `question_digest` in [the publisher](scripts/build_ielts_practice_packs.py).

Include the two revision hashes in both the catalog entry and the manifest when publishing them. The client derives them from the installed files and checks any supplied values. The same exercise can keep its draft when only explanations or metadata change.

### Supported `kind` Values
- `reading-passage` for one reading passage with its question groups.
- `full-test`: Full Listening + Reading + Writing mock test (40 L + 40 R + 2 W tasks).
- `reading-pack`: Reading-only practice pack (e.g. single or multiple high-frequency reading passages).
- `listening-pack`: Listening-only practice pack.

---

## 2. Single Pack Archive (`<packId>.zip`)

Each pack is a standard ZIP archive with the following layout at the archive root:

```text
cam11-t1.zip
├── manifest.json          # Required: pack metadata & schemaVersion
├── test.json              # Required: structured test content (see schema below)
├── timings.json           # Optional: word-level forced alignment timestamps per listening part
├── audio/                 # Optional: original MP3 recordings referenced by test.json
│   ├── p1.mp3
│   ├── p2.mp3
│   ├── p3.mp3
│   └── p4.mp3
└── images/                # Optional: diagrams, maps, and Writing Task 1 charts
    ├── l2-map.png
    └── w1-chart.png
```

All media paths inside `test.json` are **pack-relative** (e.g. `"audio/p1.mp3"`, `"images/l2-map.png"`). Set each listening part's `audioUrl` to its recording. Omitting it leaves the part without audio.

Give each matching question its own `options` list. Put each labelled explanation section on a separate line. For Writing Task 1, use `visual.tables` for any number of tables, including a single table. Each item contains its own `title`, `headers` and `rows`.

Use `layout` set to `notes` or `flowchart` with a `notesBlocks` array for structured reading notes. Each block has a `heading` and a list of `bullets`. Keep unnumbered lines in order. Place a marker such as `{{7}}` in the heading or bullet where the answer belongs, directly beside its context. Keep the corresponding question in `questions` for grading.

The optional `headingBoldRunes` sets how many Unicode code points at the start of a block heading appear in bold. Count each inline answer as one character. Omit the field for a bold title, use `0` for an ordinary timeline entry, or use `9` to emphasize only the date in `1911–1915 — travelled abroad`. This presentation field affects `contentSha256` only. It leaves the question identity and annotation offsets unchanged.

### `manifest.json`
```json
{
  "schemaVersion": 1,
  "id": "cam11-t1",
  "kind": "full-test",
  "book": "Cambridge IELTS 11",
  "testNumber": 1,
  "title": "Cambridge IELTS 11 — Test 1",
  "year": 2016,
  "version": "1.0.0",
  "tags": ["Academic"]
}
```

### Spoken instructions and worked examples

Keep transcript rows in playback order. Set the optional `kind` on each row of spoken instructions to `"instruction"`. For the sample conversation and its explanation played before the test, use `"example"`. Omit `kind` for the assessed recording, including any dialogue repeated from the sample.

Both types of introductory material support word timing and can be hidden separately in review. The player skips them when locating question evidence. Hiding rows leaves the recording and original timing indices intact.

### `timings.json` (Optional, for Word-Synced Listening Review)
Omit this file for a text-only transcript. When present, it must map each listening part number (`"1"`–`"4"`) to an array matching `part.transcript` one to one. Opening the test reports an error if any line lacks complete word timings.
```json
{
  "1": [
    {
      "s": 184.28,
      "e": 185.10,
      "w": [[184.28, 185.10]]
    }
  ]
}
```
- `s` and `e` are the start of the first word and the end of the last word, in seconds from the beginning of the packaged recording.
- `w` contains one `[startSec, endSec]` pair per word returned by `strings.Fields(line.Text)`. Each interval must satisfy `0 <= startSec < endSec <= audioDuration`. Intervals may touch but must never overlap, including across lines.
- Use the playable timeline reported by the decoder, including intentional leading silence. MyGo handles gapless MP3 decoding and seeking. Applying a second offset in the client or in the word timings shifts the highlighting.

### Verifying a listening pack

Compare the dialogue to the entire recording, including the first and last utterances and any speech either side of a reading break. Align the corrected text against the audio. Recheck the timestamps whenever the audio start, speaking order or transcript changes. The client renders the supplied intervals directly.

Measure checking time from the end of the spoken instruction to the next announcement or the end of the recording. Use the duration announced in that recording. Check the next part for excess leading silence during continuous playback. Preserve closing instructions and any time allocated for transferring answers.

For a **final** announcement followed only by silence, this example adjusts a copy of the MP3. Supply the measured cue end and the announced checking time in seconds. The script requires FFmpeg and FFprobe. It checks the tail for later sounds and compares decoded speech before publishing the copy.

```sh
python3 scripts/normalize_listening_pause.py input.mp3 checked.mp3 --cue-end 350.5 --seconds 30
```

After a stream-copy cut, check that the first audio frame after any ID3 and Xing/Info or VBRI metadata can be decoded without the previous file. A nonzero `main_data_begin` can make different decoders disagree about the start time or fail when seeking back to zero.

```sh
python3 scripts/listening_mp3.py staging/cam20-t2/audio/*.mp3
python3 scripts/listening_mp3.py --fix staging/cam20-t2/audio/*.mp3
python3 scripts/build_listening_pack.py staging/cam20-t2 output/cam20-t2.zip
python3 scripts/listening_mp3.py output/cam20-t2.zip
```

Use a working copy. Both `--fix` and the four-part pack builder repair an unused pointer only in an empty, unprotected MPEG-1 Layer III first frame. They also remove a trailing ID3v1 tag when it starts exactly after a complete MP3 frame. With go-mp3/pcm v0.4.0 this tag can cause the last frame to be skipped. Both tools verify the entire decoded float32 audio with FFmpeg before replacing a file. An unsafe cut stops the build. Choose an independent cut point or re-encode from the original, then recheck the timings. The builder verifies the ZIP before publishing it. Recompute the catalog size and SHA-256 from the final ZIP.

Run the native checks against a directory containing extracted, word-synced listening packs. These check transcript structure, timing bounds, highlight visibility, question markers, decoding at each marker and the last playable frame. A file without a frame count can have an estimated duration. If the end check fails, compare a full sequential decode with the reported length and verify the MP3 frame count in the pack. Keep word timings on the original playable clock. Check missing sentences and the meaning of each marker against the recording separately.

```sh
PREP9_LISTENING_PACKS=/path/to/packs go test ./internal/app -run '^TestListeningPacks$' -count=1 -v
```

For release checks, prefix this command with `PREP9_FULL_DECODE=1`. This decodes every track from the start, compares the frame count with the advertised length and checks that seeking to the middle and back to zero reproduces the same samples as sequential playback.

---

## 3. Local Installation Layout

When downloaded from a catalog or imported locally, `Prep9` extracts packs into the OS user data directory:
- **macOS**: `~/Library/Application Support/prep9/packs/<packId>/`
- **Windows**: `%AppData%\prep9\packs\<packId>\`
- **Linux**: `~/.config/prep9/packs/<packId>/`

Desktop builds store user state in the SQLite database `prep9.db` beside the `packs` directory. The web app stores packs in IndexedDB and user state in localStorage. Both export and import JSON backups.
