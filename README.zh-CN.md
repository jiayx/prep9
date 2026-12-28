<p align="center">
  <img src="docs/icon-192.png" alt="Prep9" width="96" height="96" />
</p>

<h1 align="center">Prep9</h1>

<p align="center">
  轻量、专注的雅思机考练习与复盘应用，支持 macOS、Windows、iPadOS 与在线网页版（PWA）。
</p>

<p align="center">
  <a href="./README.md">English</a> · <b>简体中文</b>
</p>

<p align="center">
  <a href="https://jiayx.github.io/prep9/">在线网页版</a> ·
  <a href="https://github.com/jiayx/prep9/releases">下载安装包</a> ·
  <a href="#如何导入题库">导入题库</a> ·
  <a href="./PACK_FORMAT.md">题库格式说明</a>
</p>

---

## 界面预览

<table>
  <tr>
    <td align="center" width="50%">
      <img src="docs/screenshots/library.png" alt="Test Library" width="100%" /><br/>
      <sub><b>题库列表（双列卡片 / 紧凑列表视图）</b></sub>
    </td>
    <td align="center" width="50%">
      <img src="docs/screenshots/store.png" alt="Pack Store" width="100%" /><br/>
      <sub><b>题库商店（Pack Store）</b></sub>
    </td>
  </tr>
  <tr>
    <td align="center" width="50%">
      <img src="docs/screenshots/exam.png" alt="Exam Interface" width="100%" /><br/>
      <sub><b>沉浸式机考界面（阅读分屏 / 高亮批注）</b></sub>
    </td>
    <td align="center" width="50%">
      <img src="docs/screenshots/review.png" alt="Reading Review" width="100%" /><br/>
      <sub><b>复盘解析（可拖拽分栏 / 证据句双向定位）</b></sub>
    </td>
  </tr>
</table>

## 核心功能

- **[写作教练](./docs/writing-coach.md)** 在 Academic Writing 单项练习里显示四段提纲，每段提供三种常用开头及自拟例句。小作文练分组、比较和常用动词。大作文结合 12 组逻辑链，先用中文想清理由，再用英文表达，还可以换题练习。需要时可加第三段正文。桌面端可用已登录的 Codex 按目标分生成练习、检查试写。网页版和 iPad 可离线练习、复制提问。完整模考关闭教练。
- **高度还原官方机考体验**：左右分屏阅读与写作、倒计时提醒、底部题号导航、三档字号与高对比度护眼主题，配备显式返回按钮、图表/地图点击放大灯箱，以及听力键盘快捷键（`Space`、`←` / `→`）。
- **完整题型支持**：覆盖单选、多选、判断（TFNG / YNNG）、单段落自然内联填空、多表格 Writing Task 1、表格匹配，以及支持鼠标拖拽的段落标题匹配（List of Headings）与摘要选词填空。
- **高亮、笔记与生词本**：划词即可添加高亮、写笔记（右侧抽屉集中管理），或一键加入内置 **Vocabulary** 生词本（自动保留原句语境，支持 Learning / Mastered 状态追踪）。
- **高效复盘与精听**：
  - **可拖拽分栏与划词复制**：左右分栏支持自由拖拽调整宽度，文字选中复制与整卡点击定位、点击单词跳转音频互不冲突。
  - **双向定位与结构化解析**：点击解析卡片即可跳转对应段落并高亮证据句（无引用原句时自动进行句级回退匹配）；点击原文 `Q#` 徽章也可反向定位解析。
  - **听力精听**支持 `0.85x–1.25x` 变速不变调播放和快捷键（`Space`、`←` / `→`）。点击单词从词首起播，暂停时保留当前高亮。录音中短暂停顿时，紫色高亮留在上一个词，停顿较长时只保留行高亮。手动滚动可提前阅读，勾选 **Follow** 回到播放位置。
  - 题包包含完整录音原文时，用 **Instructions** 和 **Example** 分别收起报幕和例题。录音仍完整播放，题号始终定位到正式答题段。复制原文只保留选中的文字，自动略过题号标记、说话人标签和时间。
- **学习概览与响应式工作台**：22 周练习活动热力图（带悬停提示）、按题型拆分正确率、可整行点击回看的练习历史、侧边栏快捷明暗主题切换，以及 `< 860px` 窄屏可折叠抽屉侧边栏（适配 iPad 分屏）。
- **跨平台且离线优先**：原生 Go 桌面/iPadOS 客户端叠加可安装的 WebAssembly PWA，启动迅速、题库下载后全程离线使用，进度自动本地保存。

## 下载安装

可直接使用在线网页版，或前往 [GitHub Releases](https://github.com/jiayx/prep9/releases) 下载对应平台安装包：

- **在线网页版（免安装）**：直接访问 [jiayx.github.io/prep9](https://jiayx.github.io/prep9/)（支持添加到桌面/iPad 主屏幕作为离线 PWA 使用）。
- **macOS（Apple Silicon / Intel 通用）**：下载 `prep9-*-macos-universal.dmg`，双击打开后将 `Prep9.app` 拖入「应用程序」文件夹即可。
  > 首次打开若提示「已损坏」或「无法验证开发者」，在终端执行一次：
  > ```bash
  > xattr -cr "/Applications/Prep9.app"
  > ```
- **Windows 免安装版**：下载 `prep9-*-windows-amd64-portable.exe`，双击直接运行（题库与记录自动保存在 `%APPDATA%\prep9`）。
- **Windows 安装包**：下载 `prep9-*-windows-amd64-setup.exe`，按向导完成安装。
- **iPadOS / iOS（arm64 未签名版）**：下载 `prep9-*-ipados-unsigned.ipa`，使用 **AltStore**、**SideStore** 或 **Sideloadly** 侧载安装（支持系统「文件」App 导入导出）。

## 如何导入题库

Prep9 支持以下两种方式自由添加和管理题库：

### 方式一：在 Pack Store 订阅题库源（推荐）
1. 打开左侧 **Pack Store**，点击右上角 **Sources**；
2. 在底部输入框粘贴题库源地址（`catalog.json` 链接或本地文件路径）并点击 **Add Source**；
3. 按 `Part` / `高低频` / `月份` 筛选并一键下载，完成后即可在 **Library** 开始练习。

> **公开阅读题库源**（网页版已内置同源镜像源，开箱即用）：
> - 桌面端 / iPadOS：
>   ```text
>   https://github.com/jiayx/prep9/releases/download/packs-ielts-practice/catalog.json
>   ```
> - 网页版（PWA）：
>   ```text
>   https://jiayx.github.io/prep9/packs/catalog.json
>   ```

公开阅读题库每周一北京时间 11 点从上游重新生成。**Pack Store** 的 **Generated** 按本地时间显示生成时间。进入 **Updates** 可查看题目发生变化的 **Questions changed** 和仅解析、标签等信息变化的 **Details changed**。可以逐篇更新，也可以筛选后确认批量更新。已安装的题包由你选择何时更新。**Test Library** 支持按高频、中频、低频筛选。

提交后，**History** 会保留当时的原题、答案、批改结果和标注。更新后，能确认仍适用的草稿会继续使用。题目或答案有实质变化时会单独保存旧进度。无法还原原始答卷的旧记录只显示成绩。JSON 备份含作答记录，题包和媒体单独保存在本机。换设备复盘时需要相应版本的题包。

### 方式二：导入本地 `.zip` 题库包
- 直接将本地 `.zip` / `.ielts` 题库包**拖拽到 Prep9 窗口内**即可自动导入；
- 或在 **Test Library** 点击右上角 **+ Import .zip** 手动选择文件导入。

如需制作自己的题库包或搭建题库源，请参考 [PACK_FORMAT.md](./PACK_FORMAT.md)。

## 本地运行（开发者）

当前 macOS 版本需要 macOS 13 或更高版本。

```bash
go test ./...
go tool mygo dev
```
