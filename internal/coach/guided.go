package coach

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Figures refers only to the visible Task 1 graphics. Read is evaluated after
// an explicit request and only on desktop. No local path goes into the prompt.
type Figures struct {
	Count int
	Read  func(index int) ([]byte, error)
}

// A lesson is a plan for the current question. Only the selected paragraph
// is expanded in the UI. The learner never needs to choose a template.
type Lesson struct {
	Title       string      `json:"title"`
	Paragraphs  []Paragraph `json:"paragraphs"`
	ThirdReason string      `json:"thirdReason"`
	Reasoning   *Reasoning  `json:"reasoning,omitempty"`
}

type Paragraph struct {
	Role    string   `json:"role"`
	Focus   string   `json:"focus"`
	Task    string   `json:"task"`
	Frame   string   `json:"frame"`
	Verbs   []string `json:"verbs"`
	Example string   `json:"example"`
}

func roles(task int, third bool) []string {
	if task == 1 {
		return []string{"Introduction", "Overall", "Body 1", "Body 2"}
	}
	if third {
		return []string{"Introduction", "Body 1", "Body 2", "Body 3", "Conclusion"}
	}
	return []string{"Introduction", "Body 1", "Body 2", "Conclusion"}
}

func (l *Lesson) valid(task int) bool {
	trim := func(v *string, limit int) bool {
		*v = strings.TrimSpace(*v)
		return *v != "" && utf8.RuneCountInString(*v) <= limit && !strings.ContainsAny(*v, "\r\n")
	}
	l.ThirdReason = strings.TrimSpace(l.ThirdReason)
	third := l.ThirdReason != ""
	if !trim(&l.Title, 80) || third && (task != 2 || !trim(&l.ThirdReason, 140)) {
		return false
	}
	want := roles(task, third)
	if len(l.Paragraphs) != len(want) {
		return false
	}
	if task == 2 && !l.Reasoning.valid(len(want)-2) || task == 1 && l.Reasoning != nil {
		return false
	}
	for i := range l.Paragraphs {
		p := &l.Paragraphs[i]
		if !trim(&p.Role, 20) || p.Role != want[i] || !trim(&p.Focus, 100) || !trim(&p.Task, 280) ||
			!trim(&p.Frame, 300) || !trim(&p.Example, 360) || len(p.Verbs) < 2 || len(p.Verbs) > 3 {
			return false
		}
		for j := range p.Verbs {
			if !trim(&p.Verbs[j], 150) {
				return false
			}
		}
		for _, prev := range l.Paragraphs[:i] {
			if prev.Task == p.Task {
				return false
			}
		}
	}
	return true
}

func (e Exercise) taskBrief() string {
	if e.Task == 2 {
		return "Task 2。先看全部设问，判断题目要立场、比较、讨论双方、原因或解决办法。特别注意利弊孰重和多个设问。不要替我决定立场。" + e.topicHint()
	}
	var materials string
	if e.Figures != nil {
		materials = fmt.Sprintf("本题有 %d 张图。先逐张核对题目、图例、单位和时间，识别实际图型。只在缺图或看不清时提醒我补充，不要推测或向我复述核对过程。", e.Figures.Count)
	}
	if e.Tables != "" {
		materials += "材料中的表格是本题的原始数据，先核对所有表头、单位和年份。"
	}
	if materials == "" {
		materials = "你看不到图表。根据题干和我明确给出的观察来教，资料不够时使用占位符或追问，不推断图中内容。"
	}
	return "Task 1。" + materials + "不要编造原图数据、趋势、位置、阶段或原因。" + e.topicHint()
}

func (e Exercise) topicHint() string {
	if e.Topic == "" {
		return ""
	}
	return "本地初判为" + string(e.Topic) + "。若与原图或题目不符，以原材料为准。"
}

func (e Exercise) lessonBrief() string {
	base := "按雅思 Academic 这道题带我分段写。默认四段，依次是 " + strings.Join(roles(e.Task, false), " → ") +
		"。这是便于练习的顺序，不是考试规定。按题目、目标分和我的想法直接安排，不要求我先选择题型。每段先用一句短中文点明具体内容，再教我这一段第一句怎么写、下一句怎么接。不要替我写出本题的英文答案。每段都要告诉我怎么开头。引言教我选题干里的核心名词、换一个动词重新组织，避免空泛背景和机械换词。后续段落按实际关系承接上文，例如补充、转折、换对象、按阶段继续或回到题目。不要每段都硬加连接词。"
	if e.Section != "" {
		base += "我目前想练 " + e.Section + "。仍按原顺序列出所有段落，所选段的提示请针对我的困难。"
	}
	if e.Skill != "" {
		base += "结合上次需要巩固的地方调整练习，新的要求优先。"
	}
	if e.Task == 1 {
		return base + "固定四段，不写结论。Introduction 一句改写题干，交代对象、范围、时间或地点。Overall 用一两句概括最突出的特征，先不堆数字。Body 1 和 Body 2 各写一组细节，说明为什么这样分，用代表性数据支撑概述，不逐项报数。" +
			"数据图看趋势、差异和转折。按相似走势、类别或时期分组，同向比幅度，反向比方向。静态图不写涨跌。区分上升到和上升了，比例之差用百分点，预测以题目为准。组合图覆盖各图，分清单位。地图按区域或功能对照前后，流程图按阶段分段，概述交代起止或循环，分清自然动作和被动加工。" +
			"有图或表格时用核实过的本题信息引导我。没图时教我如何挑选，先问我看到了什么，不虚构具体分组。用常用动词搭配练习改写、概括、举证和比较。"
	}
	return base + "Introduction 直接回应所有设问，需要表态时说清立场。Body 1 和 Body 2 各讲清一个中心，教我从观点写到为什么，再用具体例子或结果支撑。Conclusion 简短总结回答，不引入新论点。" +
		"观点题可以用两个理由，双边讨论分别解释双方并贯穿个人看法，利弊题按要求权衡，多问任务逐问回应，措施要对准问题。没有给出立场时给我可选择的角度，不擅自替我决定。" +
		"优先用两段正文。只有题目确实有第三个需要单独展开的任务，或我明确要求三段正文时，才在 Conclusion 前加 Body 3，并简短解释原因。举例、让步、个人立场或更高目标分本身不需要单独加一段。" +
		"先审题，点出对象、限制词、比较范围和必须回答的问题。每个正文段推荐一种能支持本段的不同思路。\n" + argumentBrief()
}

const lessonOutput = "按 JSON 返回纯文本。title 用简短中文概括本题怎么分段。thirdReason 仅在有 Body 3 时填加段原因，否则填空字符串。paragraphs 按顺序每段一项，role 使用给定的英文段名。focus 用约 16 字中文写本段具体写什么，不重复段名。task 用两句以内的中文教我先写什么、怎么接，给我一个能立刻动笔的小任务。frame 给一个能直接引出这一段的英文起句，用 [中文提示] 标出可替换部分。verbs 给 2 到 3 个相关常用英文动词搭配及简短中文用法。example 用同一句型另换话题自拟一句英文示范，便于我照着写，不能冒充范文或原题事实。不要编号或使用 Markdown。"

// Brief is a single offline starting point for the current task. It also
// explains what the model can work on before any material is shared.
func Brief(task int, topic Topic, band float64) string {
	var line string
	switch topic {
	case Line:
		line = "先选一个指标练起点和终点，再用同一个动词描述变化幅度。"
	case Pie:
		line = "先找整体和其中的一部分，练占比和两类之间的差距。"
	case Bar:
		line = "先看横轴和单位，再练同一指标在不同组之间的比较。"
	case Table:
		line = "先读表头和单位，挑出一对可以直接比较的数字。"
	case Mixed:
		line = "先分清各图的指标与单位，再用一句话概括它们的联系。"
	case Map:
		line = "找一个没变的地标，练位置、设施变化和时态。"
	case Process:
		line = "选相邻的两步，判断主语是在做动作还是被处理。"
	case Opinion:
		line = "先表明同意到什么程度，再用一个理由解释你的立场。"
	case Discuss:
		line = "找出双方各自的理由，再说明你更支持哪一方。"
	case Balance:
		line = "先确定比较利弊的标准，再解释哪一边更重要。"
	case ProsCons:
		line = "各找一个好处和代价，说明它们分别影响谁。"
	case Solution:
		line = "先明确问题是怎么发生的，再让措施针对这个环节。"
	case Evaluate:
		line = "先判断变化的影响，再用一个具体后果解释你的判断。"
	case TwoPart:
		line = "把题目拆成两个问题，先各用一句话直接回答。"
	default:
		if task == 1 {
			line = "哪两组数据的差别最明显？"
		} else {
			line = "读清每个设问，练习把一个观点、原因和例子连起来。"
		}
	}
	return line + Priority(band)
}
