//go:build !js && !ios && !android

package coach

import (
	"context"
	"encoding/json/v2"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"
)

// Finder doesn't normally inherit the user's terminal PATH. Only consider
// absolute executable paths, never a "codex" in a pack or the working directory.
func LocalCodex() AskFunc {
	path, err := exec.LookPath("codex")
	if err == nil && filepath.IsAbs(path) {
		return codexCLI(path).ask
	}
	if runtime.GOOS == "darwin" {
		home, _ := os.UserHomeDir()
		for _, base := range []string{"/Applications", filepath.Join(home, "Applications")} {
			for _, app := range []string{
				"ChatGPT.app/Contents/Resources/codex-cli/CodexCLI.app/Contents/MacOS/codex",
				"Codex.app/Contents/Resources/codex",
			} {
				if path, err := exec.LookPath(filepath.Join(base, app)); err == nil && filepath.IsAbs(path) {
					return codexCLI(path).ask
				}
			}
		}
		for _, path := range []string{"/opt/homebrew/bin/codex", "/usr/local/bin/codex"} {
			if _, err := exec.LookPath(path); err == nil {
				return codexCLI(path).ask
			}
		}
	}
	return nil
}

type codexCLI string

const lessonFields = `
		"title":{"type":"string"},
		"thirdReason":{"type":"string"},
		"paragraphs":{"type":"array","minItems":4,"maxItems":5,"items":{
			"type":"object","additionalProperties":false,
			"required":["role","focus","task","frame","verbs","example"],
			"properties":{
				"role":{"type":"string","enum":["Introduction","Overall","Body 1","Body 2","Body 3","Conclusion"]},
				"focus":{"type":"string"},
				"task":{"type":"string"},
				"frame":{"type":"string"},
				"verbs":{"type":"array","items":{"type":"string"},"minItems":2,"maxItems":3},
				"example":{"type":"string"}
			}
		}}`

const lessonSchema = `{
	"type":"object","additionalProperties":false,
	"required":["title","thirdReason","paragraphs"],
	"properties":{` + lessonFields + `}
}`

func essaySchema() string {
	names, _ := json.Marshal(chainNames())
	return `{
	"type":"object","additionalProperties":false,
	"required":["title","thirdReason","paragraphs","reasoning"],
	"properties":{` + lessonFields + `,
		"reasoning":{"type":"object","additionalProperties":false,
			"required":["reading","bodies"],
			"properties":{
				"reading":{"type":"string"},
				"bodies":{"type":"array","minItems":2,"maxItems":3,"items":{
					"type":"object","additionalProperties":false,
					"required":["chain","fromResult","start","bridge","result"],
					"properties":{
						"chain":{"type":"string","enum":` + string(names) + `},
						"fromResult":{"type":"boolean"},
						"start":{"type":"string"},
						"bridge":{"type":"string"},
						"result":{"type":"string"}
					}
				}}
			}
		}
	}
}`
}

const schema = `{
	"type":"object","additionalProperties":false,
	"required":["focus","frame","chunks","next","example","practice"],
	"properties":{
		"focus":{"type":"string"},
		"frame":{"type":"string"},
		"chunks":{"type":"array","items":{"type":"string"}},
		"next":{"type":"string"},
		"example":{"type":"string"},
		"practice":{"type":"string"}
	}
}`

var (
	errSetup  = errors.New("无法准备临时练习，请检查本机的临时目录")
	errFormat = errors.New("没有收到完整的提示。请重试，或复制提问到 Codex")
)

func (cli codexCLI) ask(ctx context.Context, e Exercise) (Hint, error) {
	if err := e.Validate(); err != nil {
		return Hint{}, err
	}
	dir, err := os.MkdirTemp("", "prep9-coach-")
	if err != nil {
		return Hint{}, errSetup
	}
	defer os.RemoveAll(dir)
	// The private directory holds the schema and explicitly attached figures.
	// Text goes over stdin, never through arguments or saved chat sessions.
	name := filepath.Join(dir, "hint.json")
	format := schema
	if e.Mode == Guided {
		format = lessonSchema
		if e.Task == 2 {
			format = essaySchema()
		}
	}
	if err := os.WriteFile(name, []byte(format), 0600); err != nil {
		return Hint{}, errSetup
	}
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	args := []string{"exec",
		"--ephemeral", "--skip-git-repo-check", "--sandbox", "read-only",
		"--ignore-user-config", "--no-read-memories", "--no-subagents",
		"--web-search", "disabled", "--disable", "shell_tool", "--disable", "apps",
		"--disable", "plugins", "--disable", "hooks", "--effort", "low",
		"--color", "never", "--output-schema", name}
	if e.Figures != nil {
		files, err := e.Figures.prepare(ctx, dir)
		if err != nil {
			return Hint{}, err
		}
		for _, filename := range files {
			args = append(args, "--image", filename)
		}
	}
	cmd := exec.CommandContext(ctx, string(cli), append(args, "-")...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(e.structuredPrompt())
	cmd.WaitDelay = 2 * time.Second
	raw, err := cmd.Output()
	if ctx.Err() != nil {
		return Hint{}, ctx.Err()
	}
	if err != nil {
		// The CLI can echo request text and machine information to stderr.
		// Never forward it to the UI, logs or practice history.
		if exit, ok := errors.AsType[*exec.ExitError](err); ok {
			return Hint{}, cliError(string(exit.Stderr))
		}
		return Hint{}, errors.New("无法启动 Codex。请检查安装，或复制提问")
	}
	return decodeHint(raw, e)
}

func cliError(stderr string) error {
	detail := strings.ToLower(stderr)
	switch {
	case strings.Contains(detail, "unexpected argument"), strings.Contains(detail, "unknown feature"):
		return errors.New("Codex 版本不支持当前选项，请更新 Codex 或复制提问")
	case strings.Contains(detail, "usage limit"), strings.Contains(detail, "rate limit"), strings.Contains(detail, "quota"):
		return errors.New("Codex 已达使用限额，请稍后再试，或先练下方句型")
	case strings.Contains(detail, "unauthorized"), strings.Contains(detail, "login"), strings.Contains(detail, "sign in"), strings.Contains(detail, "401"):
		return errors.New("请先在本机登录 Codex，再获取提示")
	default:
		return errors.New("Codex 暂时无法回复，请检查网络和登录状态，或复制提问")
	}
}

func decodeHint(raw []byte, e Exercise) (Hint, error) {
	mode := e.Mode
	if mode == Guided {
		var lesson Lesson
		if len(raw) > 32<<10 || json.Unmarshal(raw, &lesson) != nil || !lesson.valid(e.Task) {
			return Hint{}, errFormat
		}
		return Hint{Lesson: &lesson}, nil
	}
	var h Hint
	if len(raw) > 32<<10 || json.Unmarshal(raw, &h) != nil {
		return Hint{}, errFormat
	}
	h.Focus, h.Frame, h.Next = strings.TrimSpace(h.Focus), strings.TrimSpace(h.Frame), strings.TrimSpace(h.Next)
	// A clarification can be useful before the learner has provided enough
	// information for a frame, especially for a chart the model cannot see.
	if h.Focus == "" || h.Next == "" || utf8.RuneCountInString(h.Focus) > 380 ||
		utf8.RuneCountInString(h.Frame) > 300 || utf8.RuneCountInString(h.Next) > 180 {
		return Hint{}, errFormat
	}
	if e.Step == Reason {
		return Hint{Focus: h.Focus, Next: h.Next}, nil
	}
	var chunks []string
	for _, phrase := range h.Chunks {
		if phrase = strings.TrimSpace(phrase); phrase != "" && utf8.RuneCountInString(phrase) <= 110 {
			chunks = append(chunks, phrase)
		}
		if len(chunks) == 3 {
			break
		}
	}
	h.Chunks = chunks
	h.Example = strings.TrimSpace(h.Example)
	if mode != Review || utf8.RuneCountInString(h.Example) > 360 || strings.ContainsAny(h.Example, "\r\n") {
		h.Example = ""
	}
	h.Practice = strings.TrimSpace(h.Practice)
	if mode != Review || e.Step == Express || utf8.RuneCountInString(h.Practice) > 120 || strings.ContainsAny(h.Practice, "\r\n") {
		h.Practice = ""
	}
	return h, nil
}
