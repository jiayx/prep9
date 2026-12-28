package coach

import (
	"fmt"
	"math"
	"strings"
)

const DefaultTarget = 6.0

// Target is a training preference, never a score inferred from the draft.
func Target(band float64) float64 {
	if band >= 4 && band <= 9 && math.Trunc(band*2) == band*2 {
		return band
	}
	return DefaultTarget
}

// Half-band goals are coaching priorities, not additional scoring criteria.
func Priority(band float64) string {
	switch b := Target(band); {
	case b == 4:
		return "先找谁在做什么，用一个常见动词写出主干。"
	case b == 4.5:
		return "写完整的短句，练主语、动词和基本语序。"
	case b == 5:
		return "先把一件事说清楚，重点检查时态和主谓一致。"
	case b == 5.5:
		return "用常见词把两句话连起来，先练准确和连贯。"
	case b == 6:
		return "先用常用词把意思说清楚，有需要再加一个从句。"
	case b == 6.5:
		return "在清楚准确的基础上，把比较或理由再说具体一点。"
	case b == 7:
		return "把关键信息组织好，练准确搭配和自然的句式变化。"
	case b == 7.5:
		return "让衔接更自然，练细致比较、限定范围和有依据的推论。"
	case b == 8:
		return "精确概括和取舍信息，灵活组织句子，保持简洁。"
	case b == 8.5:
		return "用最贴切的动词和结构保留细微差别，删去冗余。"
	default:
		return "自然、严谨、凝练地组织复杂信息，保持语气和逻辑一致。"
	}
}

func targetBrief(band float64, task int) string {
	b := Target(band)
	policy := fmt.Sprintf("目标 %.1f 分。%s", b, Priority(b))
	switch {
	case b <= 5.5:
		policy += "一次解决一个障碍。先用完整短句，逐步练 and、but、because。检查基本时态和主谓一致。"
	case b == 6:
		policy += "用日常、准确的动词和搭配。以清楚的主谓结构为起点，在确有逻辑关系时才用 because、while 或 although 等一层从句，也可拆成两个短句。避免嵌套长句、生僻同义替换和套话。清楚、准确就肯定它，不为显得高级而改写。"
	case b == 6.5:
		policy += "保留常见表达，增加一个恰当的限定或具体细节。尽量用一层从句，先纠正反复出现的搭配和语法问题。"
	case b <= 7.5:
		policy += "用两种自然结构表达同一逻辑，说明信息重心的区别。练精准搭配和句间衔接，优先处理影响展开和准确度的问题。"
	default:
		policy += "考察信息取舍、语义边界和精确性。练不同组织方式的细微差异，警惕泛化、机械衔接和不必要的修饰。"
	}
	if task == 1 {
		policy += "小作文先抓主要特征。数据图练比较，地图练方位和变化，流程图交代起止和步骤。教会我反复用一个句型，指出常用动词的时态、主语、介词或主动被动。"
		if b >= 7 {
			policy += "再练如何按规律分组、合并比较、交代例外。"
		}
	} else {
		policy += "大作文先弄清要回答几个问题，再保证立场清楚，一次把一条理由讲通。"
		if b >= 7 {
			policy += "用具体机制、条件或反例来限定和支持主张。"
		}
	}
	return policy
}

type Topic string

const (
	Line     Topic = "折线图"
	Bar      Topic = "柱状图"
	Pie      Topic = "饼图"
	Table    Topic = "表格"
	Mixed    Topic = "组合图表"
	Map      Topic = "地图与平面图"
	Process  Topic = "流程与原理图"
	Data     Topic = "数据图表"
	Opinion  Topic = "观点题"
	Discuss  Topic = "双边讨论"
	Balance  Topic = "利弊权衡"
	ProsCons Topic = "利弊分析"
	Solution Topic = "问题与对策"
	Evaluate Topic = "正负影响"
	TwoPart  Topic = "多问任务"
	Essay    Topic = "议论文"
)

// TopicFor uses only type labels and the question. A generic "chart" is
// ambiguous. Leave the final identification to the model looking at the figure.
func TopicFor(task int, kind, question string) Topic {
	text := strings.ToLower(strings.Join(strings.Fields(question), " "))
	has := func(parts ...string) bool {
		for _, part := range parts {
			if strings.Contains(text, part) {
				return true
			}
		}
		return false
	}
	if task == 1 {
		kind = strings.ToLower(strings.TrimSpace(kind))
		text = " " + text + " "
		if kind == "map" || has(" map ", " maps ", " plans ", "floor plan", "site plan", "layout of") {
			return Map
		}
		table := kind == "table" || has(" table ", " tables ")
		line := kind == "line" || has("line graph", "line chart")
		bar := kind == "bar" || has("bar graph", "bar chart", "bar diagram")
		pie := kind == "pie" || has("pie chart", "pie graph")
		if kind == "mixed" || table && (line || bar || pie || has("chart", "graph")) || line && (bar || pie) || bar && pie {
			return Mixed
		}
		switch {
		case table:
			return Table
		case line:
			return Line
		case bar:
			return Bar
		case pie:
			return Pie
		case kind == "process" || has("process of", "diagram", "life cycle", "how to produce", "manufacturing process") ||
			has("illustration", "drawings") && has("shows how", "show how") && !has("how many", "how much", "how long"):
			return Process
		}
		return Data
	}
	switch {
	case has("discuss both", "discuss these two"):
		return Discuss
	case has("solutions", "solve this", "what can be done", "measures can", "how can this", "how could this"):
		return Solution
	case strings.Count(text, "?") > 1:
		return TwoPart
	case has("outweigh"):
		return Balance
	case has("advantages and disadvantages", "benefits and drawbacks"):
		return ProsCons
	case has("positive or negative", "positive or a negative"):
		return Evaluate
	case has("agree or disagree", "to what extent", "do you agree", "your opinion", "do you think") || strings.HasPrefix(text, "should "):
		return Opinion
	default:
		return Essay
	}
}
