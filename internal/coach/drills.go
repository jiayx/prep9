package coach

// Warmup gives one small starting point before requesting a lesson or when
// offline. Avoid a catalogue of exercise types the learner has to navigate.
func Warmup(task int, topic Topic, band float64) Hint {
	if task == 1 {
		var frame, next string
		var verbs []string
		switch topic {
		case Map:
			frame = "The [原设施] was replaced by [新设施]."
			verbs = []string{"replace A with B · 用 B 替换 A", "remain unchanged · 保持不变", "be converted into · 被改建为"}
			next = "找出一处改建和一处保留的设施。先判断图中是过去的变化还是未来的计划。"
			if band >= 7 {
				frame = "While [保留的地标] remained unchanged, the [原设施] was converted into [新用途]."
			}
		case Process:
			frame = "After [第一步], [材料] is [过去分词]."
			verbs = []string{"pass through · 通过", "be heated · 被加热", "be transported to · 被送到"}
			next = "用两步描述一段过程。自然发生的动作用主动语态，需要加工的材料可以作被动句的主语。"
			if band >= 7 {
				frame = "Once [材料] has been [加工], it passes through [下一阶段]."
			}
		case Line:
			frame = "The [指标] rose from [起点] to [终点]."
			verbs = []string{"rise → rose · 上升", "fall → fell · 下降", "increase by · 增加了多少"}
			next = "模拟数据　乘车比例从 20% 升至 35%。试着用 to 写终值，再用 by 写增加了多少个百分点。"
			if band >= 7 {
				frame = "After rising from [起点] to [中间值], [指标] levelled off at [终值]."
				next = "模拟数据　乘车比例先从 20% 升至 35%，随后保持不变。把两段变化合在一句里。"
			}
		case Pie:
			frame = "[类别] accounted for [比例] of [整体]."
			verbs = []string{"account for · 占", "make up · 构成", "represent · 占比为"}
			next = "模拟数据　食品和交通分别占家庭开支的 30% 和 15%。先说清哪一项占多少。"
			if band >= 7 {
				frame = "[类别] accounted for [比例] of [整体], twice the share of [另一项]."
			}
		case Mixed:
			frame = "The [图 A] shows [指标 A], while the [图 B] shows [指标 B]."
			verbs = []string{"show · 展示", "compare · 比较", "account for · 占"}
			next = "先用一句话区分图和表各自展示的指标。留意百分比和实际人数的区别。"
		default:
			frame = "The figure for [对象 A] was [数值], compared with [数值] for [对象 B]."
			verbs = []string{"stand at · 数值为", "exceed · 超过", "reach · 达到"}
			next = "找两项单位相同的数据，先用一句话比较。只有看到时间变化，才用上升或下降的动词。"
			if band >= 7 {
				frame = "At [数值], the figure for [对象 A] exceeded that for [对象 B] by [差值]."
			}
		}
		return Hint{Focus: Brief(task, topic, band), Next: next, Frame: frame, Chunks: verbs}
	}
	frame := "I [立场] because [一个理由]."
	next := "先直接回答题目，再说清楚这件事对谁产生了什么影响。"
	verbs := []string{"help someone do something · 帮助某人做某事", "reduce the need for · 减少对某物的需求"}
	switch topic {
	case Discuss:
		frame = "Some people [观点 A] because [理由]. Others [观点 B] because [理由]."
		next = "先为双方各找一个理由，最后补上自己的判断。"
	case Balance, ProsCons:
		frame = "One benefit is that [好处]. However, [具体代价]."
		verbs = []string{"benefit someone · 使某人受益", "lead to · 导致", "outweigh · 比…更重要"}
		if topic == Balance {
			next = "用同一标准比较两边，补上一句说明为什么一边更重要。"
		}
	case Solution:
		frame = "One cause is [原因]. To address this, [谁] can [措施]."
		verbs = []string{"cause · 引起", "address a problem · 处理问题", "prevent someone from doing · 阻止某人做某事"}
	case TwoPart:
		frame = "[问题一的回答] because [理由]. As for [问题二], [回答]."
		next = "先把题目里的两个问号圈出来，分别用一句话回应。"
	case Evaluate:
		frame = "I see this as a [positive / negative] change because [具体影响]."
	default:
		if band >= 7 {
			frame = "Although [承认的理由], I believe [立场] because [更有力的理由]."
		}
	}
	return Hint{Focus: Brief(task, topic, band), Next: next, Frame: frame, Chunks: verbs}
}
