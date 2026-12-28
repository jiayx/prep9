package coach

import "strings"

// Outline is available before asking Codex, including on web and mobile.
// Its prompts describe one way to group the material, not a scoring rule.
type Outline struct {
	question   string
	task       int
	Topic      Topic
	Paragraphs []Paragraph
	Example    *ExamplePlan
	Reasoning  *Reasoning
}

func OutlineFor(task int, id, kind, question string) Outline {
	topic := TopicFor(task, kind, question)
	var focus [4]string
	var example *ExamplePlan
	if task == 1 {
		chart, matched := chartFor(id, question)
		if matched {
			topic = chart.topic
		}
		focus = chartOutline(topic)
		if matched {
			focus[1], focus[2], focus[3] = chart.overall, chart.first, chart.second
		}
		example = exampleFor(topic, matched && id == "cam18-t3")
	} else {
		focus = essayOutline(topic)
	}
	o := Outline{question: strings.ToLower(strings.Join(strings.Fields(question), " ")), task: task, Topic: topic, Example: example}
	for i, role := range roles(task, false) {
		o.Paragraphs = append(o.Paragraphs, Paragraph{Role: role, Focus: focus[i]})
	}
	if topic == TwoPart {
		parts := strings.SplitN(o.question, "?", 3)
		for i := range 2 {
			// Keep the background statement from determining the first question's purpose.
			q := parts[i][strings.LastIndexByte(parts[i], '.')+1:]
			describeQuestion(&o.Paragraphs[i+1], strings.TrimSpace(q))
		}
	}
	if task == 2 {
		o.Reasoning = o.essayPractice(id)
	}
	return o
}

func chartOutline(topic Topic) [4]string {
	const intro = "改写题干，交代比较对象和范围"
	switch topic {
	case Map:
		return [4]string{"介绍地点和两幅图对应的时间", "概括布局或用途上最大的变化", "选一个区域，对照前后的设施", "换一个区域，写变化和保留之处"}
	case Process:
		return [4]string{"说明图中展示的过程", "交代起点、终点和主要阶段或循环", "从起点写到一个关键步骤", "接着写到成品、结果或下一轮循环"}
	case Line:
		return [4]string{"交代指标、对象和时间段", "概括主要走势和最明显的差异", "把走势相近的线放在一起，用起止值比较", "写其余走势或转折，挑关键数字对照"}
	case Pie:
		return [4]string{intro, "概括主要构成和最明显的差异", "比较占比较大的类别，用比例举证", "归纳其余类别，补充关键差异"}
	case Mixed:
		return [4]string{"分清各图的对象和单位", "从每张图各选一个主要特征", "比较第一组信息，选关键数字支持", "对照其余信息，注意不同单位"}
	default:
		return [4]string{intro, "挑出最明显的趋势或差异，先不列数字", "把相似的对象分成一组，用数字比较", "再写另一组，突出差异或例外"}
	}
}

func essayOutline(topic Topic) [4]string {
	outline := [4]string{"回应题目，说明你的看法", "写第一个理由，解释原因，举个例子", "换一个理由，说明它会带来什么结果", "总结回答，不加新观点"}
	switch topic {
	case Discuss:
		outline[0] = "概括双方观点，说明你更认同哪一方"
		outline[1], outline[2] = "解释第一种观点为何有道理，举一个例子", "解释另一方的理由，说清自己的判断"
	case Balance:
		outline[0] = "说明你认为利大于弊还是弊大于利"
		outline[1], outline[2] = "先讲较次要的一面，说明它影响谁", "用同一标准解释另一面为什么更重要"
	case ProsCons:
		outline[0] = "介绍题目中的做法和要讨论的利弊"
		outline[1], outline[2] = "解释一个好处，举例说明谁会受益", "解释一个弊端，说明它会带来什么代价"
	case Solution:
		outline[0] = "点出题目中的现象和要解决的问题"
		outline[1], outline[2] = "按题目要求说明原因或具体问题", "对应前段，解释谁可以采取什么措施"
	case Evaluate:
		outline[0] = "说明你认为这种变化总体是好是坏"
		outline[1], outline[2] = "解释一个影响，以及它对谁最明显", "补充另一影响，说明为何支持你的判断"
	case TwoPart:
		outline[0] = "点明话题，简要回应两个设问"
		outline[1], outline[2] = "回答第一问，再解释原因或举例", "回答第二问，给出具体依据"
	}
	return outline
}

// A multi-part question often combines two different writing skills. Match
// each clause separately, keeping the general outline for unfamiliar wording.
func describeQuestion(p *Paragraph, q string) {
	has := func(s string) bool { return strings.Contains(q, s) }
	switch {
	case has("why "), has("reasons for"), has("how has "), has("causes of"):
		p.Focus = "解释原因，写清它怎样导致这个现象"
		p.Frame = "One reason for [现象] is that [原因]."
		p.Example = "One reason for rising rents is that too few homes are being built."
		p.Task = "接着解释这个原因怎样影响了人们的选择或行为。"
	case has("positive") && has("negative"):
		p.Focus = "判断影响是好是坏，用具体后果说明"
		p.Frame = "I see this as a [positive / negative] change because [具体影响]."
		p.Example = "I see this as a positive change because more people can find work."
		p.Task = "先给出判断，再说谁受到了什么影响，别重复上一段的原因。"
	case has("outweigh"):
		p.Focus = "比较利弊，说明哪一面更重要"
		p.Frame = "I believe the [benefits / drawbacks] outweigh the [另一方] because [理由]."
		p.Example = "I believe the benefits outweigh the drawbacks because flexible hours allow more parents to work."
		p.Task = "选一个双方都适用的标准，比如影响人数或持续时间。"
	case has("disadvantages") && !has("advantages and"):
		p.Focus = "指出不利之处，举例说明谁会受影响"
		p.Frame = "One drawback of [做法] is that [不利影响]."
		p.Example = "One drawback of self-employment is that income can vary from month to month."
		p.Task = "具体写出做这件事需要付出什么代价。"
	case has("how important"):
		p.Focus = "说明有多重要，用具体例子支持判断"
		p.Frame = "[活动] is important for [人群] because [理由]."
		p.Example = "Play is important for children because it teaches them to cooperate."
		p.Task = "可以用 especially 说明在什么情况下这点特别重要。"
	case has("agree"):
		p.Focus = "说清同意到什么程度，解释你的理由"
		p.Frame = "I [agree / partly agree / disagree] with this view because [理由]."
		p.Example = "I partly agree with this view because traditional lessons still have a place in schools."
		p.Task = "如果只同意一部分，明确指出你认可的那一点。"
	case has("what is the value"), has("what are the benefits"):
		p.Focus = "说明好处，解释谁能从中受益"
		p.Frame = "One benefit of [做法] is that it allows [人群] to [能做的事]."
		p.Example = "One benefit of a longer break is that it allows children to spend more time with their families."
		p.Task = "用 allow someone to do something 说明这件事给了谁什么机会。"
	case has("arguments in favour"), has("arguments in favor"):
		p.Focus = "解释支持这一做法的人有哪些理由"
		p.Frame = "Supporters of [做法] argue that [理由]."
		p.Example = "Supporters of shorter breaks argue that pupils forget less between terms."
		p.Task = "把做法换成名词或动名词短语，再讲一个能支持理由的例子。"
	case has("how can"), has("how could"):
		p.Focus = "提出具体做法，说明它怎样起作用"
		p.Frame = "[人群] can [实现目标] by [动名词短语]."
		p.Example = "Residents can learn about their neighbourhood by visiting the local archives."
		p.Task = "用 by doing 交代具体方法，接着说这种方法为什么有用。"
	}
}
