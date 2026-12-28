package coach

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Reasoning is the reading of one Task 2 prompt and one possible line
// of argument per body paragraph. It never contains the learner's drafts.
type Reasoning struct {
	Reading string     `json:"reading"`
	Bodies  []Argument `json:"bodies"`
}

type Argument struct {
	Chain      Chain  `json:"chain"`
	FromResult bool   `json:"fromResult"`
	Start      string `json:"start"`
	Bridge     string `json:"bridge"`
	Result     string `json:"result"`
	open       bool   // An unknown topic has prompts only, no facts or suggested stance.
}

// In a question about effects, follow a concrete change. Where the
// question names a result, work backwards to find the missing explanation.
func (a Argument) Given() string {
	if a.FromResult {
		return a.Result
	}
	return a.Start
}

func (a Argument) Premise() string {
	if a.FromResult && !a.open {
		return a.Start
	}
	return ""
}

func (a Argument) Direction() string {
	if a.open {
		return "本段任务"
	}
	if a.FromResult {
		return "要说明的结论"
	}
	return "从这个变化出发"
}

func (a Argument) Ask(band float64) string {
	question := "顺着这个变化往下想，谁会做什么？这又会带来什么影响？"
	if a.FromResult {
		question = "从这个起点到上面的结论，中间发生了什么？"
	}
	if a.open {
		question = "先选一个具体的情形。谁会怎么做？结果怎样支持你的回答？"
	}
	if Target(band) >= 7 {
		question += "再想想，什么条件下这个说法才成立？"
	}
	return question
}

func (a Argument) English(band float64) string {
	switch {
	case Target(band) <= 5.5:
		return "[谁] may [做什么]. As a result, [会发生什么]."
	case Target(band) >= 7:
		if a.FromResult {
			return "[谁] may [出现的变化], particularly when [条件]. This is because [具体原因]."
		}
		return "When [具体条件], [谁] may [行动], which can [进一步的影响]."
	case a.FromResult:
		return "[谁] may [发生的变化] because [具体原因]. For example, [具体情形]."
	default:
		return "When [发生的变化], [谁] may [行动]. As a result, [带来的影响]."
	}
}

func (r *Reasoning) valid(count int) bool {
	if r == nil || len(r.Bodies) != count || count < 2 || count > 3 {
		return false
	}
	clean := func(s *string, limit int) bool {
		*s = strings.TrimSpace(*s)
		return *s != "" && !strings.ContainsAny(*s, "\r\n") && utf8.RuneCountInString(*s) <= limit
	}
	if !clean(&r.Reading, 140) {
		return false
	}
	for i := range r.Bodies {
		a := &r.Bodies[i]
		if _, ok := patterns[a.Chain]; !ok || !clean(&a.Start, 100) || !clean(&a.Bridge, 120) ||
			!clean(&a.Result, 100) || a.Start == a.Bridge || a.Bridge == a.Result || a.Start == a.Result {
			return false
		}
		for _, prev := range r.Bodies[:i] {
			if prev.Given() == a.Given() || prev.Bridge == a.Bridge {
				return false
			}
		}
	}
	return true
}

type Chain string

const (
	perspective Chain = "换位思考"
	friendship  Chain = "建立友谊"
	community   Chain = "社区合作"
	choice      Chain = "自主选择"
	history     Chain = "了解过去"
	teamwork    Chain = "团队协作"
	tradition   Chain = "文化认同"
	creativity  Chain = "激发创意"
	timeSaved   Chain = "节省时间"
	demand      Chain = "需求与就业"
	output      Chain = "效率与产出"
	pollution   Chain = "空气与健康"
	direct      Chain = "就题分析"
)

type Pattern struct {
	Path     string
	Check    string
	Phrases  [2]string
	Frame    string
	Example  string
	Question string
	Practice Argument
}

func (c Chain) Pattern() Pattern { return patterns[c] }

// Chains lists the twelve reusable ideas, in teaching order. Direct
// reasoning is always available but is not a thirteenth topic to learn.
func Chains() []Chain {
	return []Chain{perspective, friendship, community, choice, history, teamwork,
		tradition, creativity, timeSaved, demand, output, pollution}
}

// Keep the schema and the instructions in sync with the available exercises.
func chainNames() []Chain { return append(Chains(), direct) }

func argumentBrief() string {
	var b strings.Builder
	b.WriteString("写影响时从具体差异往下推。已有起因和结论时，追问两者之间少了哪一步。")
	b.WriteString("先用中文讲清具体情形、谁的行为为什么改变、怎样回到设问，再练英文。用短问题帮我补出中间一步。")
	b.WriteString("想清楚后，把本段结论概括成主题句放在段首，再解释过程。")
	b.WriteString("以下是可供参考的逻辑链，也可以反过来分析代价。问原因时别把影响当原因。题目不搭就选「就题分析」，不要硬套。")
	for _, c := range chainNames() {
		fmt.Fprintf(&b, "\n%s　%s", c, patterns[c].Path)
	}
	return b.String()
}

const reasoningOutput = "reasoning.reading 用一句简短中文提醒我这道题最容易漏掉的要求。bodies 依次对应每段正文，每段恰好一条，和该段 focus、task、frame 方向一致。chain 用上文提供的名称。start 是题目条件下的具体情形或差异，bridge 是连接两端的动作或机制，result 是扣题的影响或结论。三项各写一句简短的中文陈述，不写标签、英文或箭头，不虚构数据。要解释给定的主张或结论时 fromResult 为 true，展示起点和结论让我补中间一步。要练习从变化推导利弊或影响时为 false，只给起点。"

// An alternate prompt is either an explicitly opened local question or
// an original exercise. Its answer and the previous question stay separate.
type Transfer struct {
	Source, Question, Reading string
	Role                      string
	Argument                  Argument
}

func (a Argument) Transfer() Transfer {
	p := a.Chain.Pattern()
	if a.Chain == direct {
		p.Practice.FromResult = a.FromResult
	}
	return Transfer{Source: "自拟练习", Question: p.Question, Reading: p.Check, Role: "Body 1", Argument: p.Practice}
}

type ArgumentStep string

const (
	Reason  ArgumentStep = "中文推导"
	Express ArgumentStep = "英文表达"
)

// Only the visible exercise and the current trial are needed to check a
// step. The learner may opt into an explicit comparison with their Chinese.
func (a Argument) Exercise(step ArgumentStep, band float64, question, role, text string) Exercise {
	task := string(a.Chain) + " · " + a.Direction() + "　" + a.Given()
	if start := a.Premise(); start != "" {
		task += "　起点　" + start
	}
	return Exercise{
		Task: 2, Mode: Review, Band: Target(band), Step: step,
		Question: question, Section: role, Topic: TopicFor(2, "", question),
		Text:  strings.TrimSpace(text),
		Skill: task,
	}
}

func (e Exercise) argumentInstructions() string {
	base := "只看本题的 " + e.Section + " 和当前试写。核对题干里的对象、限定条件、要回答的问题和因果方向。" +
		"把想法分成具体情形、中间发生的事、扣题的结果。优先指出中间缺的一步或没有依据的跳跃，热心但不迎合。接受合理的其他思路，不强求和提示相同。"
	if e.Step == Reason {
		return base + "先用中文检查思路，不做英译或语法批改。不要替我补完整条逻辑链。只用一个具体问题让我补出关键动作。已经连贯时明确肯定，提示怎样把它写成英文。"
	}
	base += "检查英文是否把每一步接清楚，逻辑通顺后再看主语、常用动词和连接方式。给可替换的句型和两个本题实用的英文搭配。"
	if e.Intent != "" {
		base += "对照附带的中文思路，检查我的英文有没有漏掉关键一步或改变原意。"
	}
	return base + "最多示范修改一句，不写整段。"
}
