<p align="center">
  <img src="docs/icon-192.png" alt="Prep9" width="96" height="96" />
</p>

<h1 align="center">Prep9</h1>

<p align="center">
  A lightweight, distraction-free IELTS on Computer practice &amp; review app for macOS, Windows, iPadOS, and Web (PWA).
</p>

<p align="center">
  <b>English</b> · <a href="./README.zh-CN.md">简体中文</a>
</p>

<p align="center">
  <a href="https://jiayx.github.io/prep9/">Web App</a> ·
  <a href="https://github.com/jiayx/prep9/releases">Download</a> ·
  <a href="#how-to-add-test-packs">Add Test Packs</a> ·
  <a href="./PACK_FORMAT.md">Pack Format</a>
</p>

---

## Screenshots

<table>
  <tr>
    <td align="center" width="50%">
      <img src="docs/screenshots/library.png" alt="Test Library" width="100%" /><br/>
      <sub><b>Test Library (Cards &amp; List Views)</b></sub>
    </td>
    <td align="center" width="50%">
      <img src="docs/screenshots/store.png" alt="Pack Store" width="100%" /><br/>
      <sub><b>Pack Store</b></sub>
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <img src="docs/screenshots/exam.png" alt="Exam Interface" width="100%" /><br/>
      <sub><b>Exam Interface (Split-Pane &amp; Highlights)</b></sub>
    </td>
    <td align="center" width="50%">
      <img src="docs/screenshots/review.png" alt="Reading Review" width="100%" /><br/>
      <sub><b>Review &amp; Bidirectional Evidence Locate</b></sub>
    </td>
  </tr>
</table>

## Highlights

- **[Writing coach](./docs/writing-coach.md)** offers a four-paragraph plan and three ways to start each paragraph. In Academic Task 2, work through a reason in Chinese, express it in English and try the same reasoning on another question. The coach draws on 12 patterns and can add a third body paragraph when needed. Desktop users can get feedback at their target band through the Codex CLI. Offline practice and copyable prompts also work on the web and iPad. Coaching stays off in full mock tests.
- **Authentic Computer-Delivered Exam Feel**: Split-pane Reading & Writing, countdown alerts, bottom question navigation, 3 text sizes & 3 high-contrast themes, explicit Back button, click-to-zoom diagram/map lightbox, and Listening audio shortcuts (`Space`, `←` / `→`).
- **Full IELTS Question Types**: Single/multiple choice, True/False/Not Given, Yes/No/Not Given, natural single-paragraph inline fill-in-the-blanks, multi-table Writing Task 1, matching tables, and smooth drag-and-drop for List of Headings and Summary Word Banks.
- **Highlights, Notes & Vocabulary Notebook**: Select any text to highlight, attach a note (managed in the side Notes drawer), or save unfamiliar words with their original sentence to the built-in **Vocabulary** notebook with Learning / Mastered tracking.
- **Focused Review & Listening Studio**:
  - **Resizable Split Panes & Text Selection**: Drag to resize passage/transcript vs answer cards, with full text selection & copy coexisting seamlessly with click-to-locate and word-click audio seeking.
  - **Two-Way Locate & Structured Explanations**: Click `Locate` on any answer card to jump to the evidence sentence (with sentence-level fallback matching) or click a `Q#` badge in the passage to jump back to its explanation.
  - **Listening Review** supports variable speed (`0.85x–1.25x`) and keyboard shortcuts (`Space`, `←` / `→`). Click a word to play from its start. Pausing keeps your place. During a gap in speech, the highlight briefly stays on the last word, then only the line stays highlighted. Scroll to read ahead and select **Follow** to return to the speaker.
  - **Instructions** and **Example** let you hide those lines independently when the pack includes them. The recording still plays in full. Question markers stay on the assessed passage. Copying the transcript includes only the selected words, without markers, speaker labels or timestamps.
- **Learning Overview & Polished Workspace**: 22-week practice activity heatmap with hover tooltips, accuracy breakdown by question type, clickable Practice History, quick Light/Dark theme toggle, and a responsive collapsible sidebar (`< 860px`) for iPad and narrow windows.
- **Cross-Platform & Offline-First**: Native Go desktop & iPadOS builds plus an installable WebAssembly PWA — instant startup, full offline practice after downloading packs, and automatic local progress saving.

## Download

Open the web app instantly or grab the latest build from [GitHub Releases](https://github.com/jiayx/prep9/releases):

- **Web App (No Install)**: Open [jiayx.github.io/prep9](https://jiayx.github.io/prep9/) in any modern browser (installable as an offline PWA on desktop or iPad).
- **macOS (Apple Silicon & Intel Universal)**: Download `prep9-*-macos-universal.dmg`, open it, and drag `Prep9.app` into **Applications**.
  > If macOS shows an "unverified developer" or "damaged" warning on first launch, run once in Terminal:
  > ```bash
  > xattr -cr "/Applications/Prep9.app"
  > ```
- **Windows (Portable)**: Download `prep9-*-windows-amd64-portable.exe` and double-click to run directly (data is stored in `%APPDATA%\prep9`).
- **Windows (Installer)**: Download `prep9-*-windows-amd64-setup.exe` for a standard setup wizard with Start Menu shortcuts.
- **iPadOS / iOS (arm64)**: Download `prep9-*-ipados-unsigned.ipa` and sideload it using **AltStore**, **SideStore**, or **Sideloadly** (supports Files app import/export).

## How to Add Test Packs

Prep9 lets you manage your own test library in two ways:

### Option 1: Subscribe to a Source in Pack Store (Recommended)
1. Open **Pack Store** from the sidebar and click **Sources** in the top-right corner.
2. Paste a `catalog.json` URL (or local file path) and click **Add Source**.
3. Filter by `Part`, `Frequency`, or `Month` and click **Download**. Downloaded packs appear immediately in **Library**.

> **Public Reading Pack Source** (pre-configured in the Web PWA via same-origin mirror):
> - Desktop / iPadOS:
>   ```text
>   https://github.com/jiayx/prep9/releases/download/packs-ielts-practice/catalog.json
>   ```
> - Web PWA:
>   ```text
>   https://jiayx.github.io/prep9/packs/catalog.json
>   ```

The public reading catalog refreshes from upstream on Mondays at 03:00 UTC. **Pack Store** shows the generation time in your time zone. Open **Updates** to see **Questions changed** or **Details changed** (such as explanations and tags). Install an update individually or filter the list and confirm a batch. Installed packs only change when you choose to update. **Test Library** lets you filter passages by high, medium or low frequency.

After submission, **History** keeps the original exercise, responses, marks and annotations. Compatible drafts carry over. When the questions or answer key change substantially, the previous draft stays with its edition. Older records with no recoverable answer sheet show the score only. JSON backups include saved responses. Pack files and media stay on the device, so reviewing on another device requires the matching pack version.

### Option 2: Import a Local `.zip` Pack
- Drag and drop any `.zip` / `.ielts` pack directly onto the Prep9 window, or
- Click **+ Import .zip** in **Test Library** to pick a file.

Want to create your own packs or host a custom catalog? See [PACK_FORMAT.md](./PACK_FORMAT.md).

## Run from Source

The current macOS build requires macOS 13 or later.

```bash
go test ./...
go tool mygo dev
```
