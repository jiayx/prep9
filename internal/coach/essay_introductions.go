package coach

func (o Outline) essayOpenings(role string, advanced bool) Openings {
	switch role {
	case "Introduction":
		return o.essayIntroduction(advanced)
	case "Conclusion":
		return o.essayConclusion()
	case "Body 3":
		return Openings{"第三段正文要有单独的任务。直接点明还没回答的那一问。", [3]Opening{
			{"转到第三个问题", "As for [新话题], [具体回答].", "As for employers, they can help by providing reliable equipment."},
			{"补充另一个影响", "A further concern is that [新的问题].", "A further concern is that remote staff may feel isolated."},
			{"从影响转到做法", "To tackle [前文的问题], [谁] could [措施].", "To tackle isolation, managers could organise regular team meetings."},
		}}
	}
	return o.essayBody(role == "Body 1")
}

func (o Outline) essayIntroduction(advanced bool) Openings {
	switch o.Topic {
	case Opinion:
		set := Openings{"先改写题目的主张，再说明你同意到什么程度。", [3]Opening{
			{"改写主张，再给立场", "Some people believe that [题目主张]. I [agree / disagree] because [主要理由].", "Some people believe that working hours should be shorter. I agree because this would give parents more time with their children."},
			{"直接表达不同意见", "I disagree with the view that [题目主张] because [反对的理由].", "I disagree with the view that all lessons should be online because some skills require practical training."},
			{"部分同意", "Although [认可的一点], I believe [你的主要判断].", "Although online lessons are convenient, I believe children still need regular contact with teachers."},
		}}
		if advanced && o.mentions("to what extent") {
			set.Tip = "先确定同意的范围。有条件时可以用 although，完全同意也可以用两句短句。"
		}
		return set
	case Discuss:
		return Openings{"先说双方分歧，再给你的判断。题目要求个人观点时，引言里就可以表态。", [3]Opening{
			{"两边各有主张", "Some people favour [方案一], while others prefer [方案二]. I support [你的选择] because [理由].", "Some people favour longer school days, while others prefer shorter ones. I support shorter days because children need time to rest."},
			{"把争议写成一个问题", "People disagree about whether [方案一] or [方案二]. In my view, [你的判断].", "People disagree about whether schools should teach cooking or leave it to parents. In my view, both have a role to play."},
			{"先承认一方，再给判断", "While [第一种做法] can [好处], I believe [第二种做法] is more effective.", "While fines can discourage littering, I believe improving access to bins is more effective."},
		}}
	case Balance:
		return Openings{"题目问哪边更重要。直接给出权衡结果，后面再解释比较标准。", [3]Opening{
			{"认为利大于弊", "[做法] can [具体好处]. I believe this benefit outweighs [代价].", "Working from home can save hours of travel each week. I believe this benefit outweighs the loss of daily contact with colleagues."},
			{"认为弊大于利", "Although [做法] can [好处], I believe its drawbacks outweigh its benefits.", "Although a longer school day can give pupils more time to study, I believe its drawbacks outweigh its benefits."},
			{"直接比较具体影响", "In my view, [主要好处] is more important than [具体代价].", "In my view, the time saved by remote work is more important than the loss of daily contact with colleagues."},
		}}
	case ProsCons:
		return Openings{"先点明题目中的做法，再概括一个好处和一个代价。只问利弊时不必判断孰重。", [3]Opening{
			{"一句写出利弊", "[做法] can [好处], but it can also [弊端].", "Studying abroad can improve language skills, but it can also put pressure on family finances."},
			{"先写现象，再写两面", "[现象]. This can benefit [人群] by [好处], but it may also [代价].", "More people are working from home. This can benefit parents by saving time, but it may also make teamwork harder."},
			{"从受影响的人入手", "For [人群], [做法] offers [好处] as well as [挑战].", "For students, a part-time job offers valuable experience as well as the challenge of managing their time."},
		}}
	case Solution:
		set := Openings{"先看题目问的是原因还是后果。第二句给出能解决前一句问题的办法。", [3]Opening{
			{"原因和解决办法", "One cause of [问题] is [原因]. One way to address it is to [措施].", "One cause of traffic congestion is the lack of reliable buses. One way to address it is to run more frequent services."},
			{"问题和解决办法", "[现象] can lead to [具体后果]. To address this, [谁] could [措施].", "Long commutes can lead to stress. To address this, employers could offer flexible hours."},
			{"把原因和对策连起来", "[问题] is partly due to [原因] and could be reduced by [措施].", "Food waste is partly due to poor planning and could be reduced by making shopping lists."},
		}}
		if o.mentions("what problems", "which problems", "problems does", "problems can", "what are the problems") {
			return set.prefer(1)
		}
		return set
	case Evaluate:
		return Openings{"先说什么发生了变化，再直接判断影响是好是坏。", [3]Opening{
			{"认为是好事", "[变化]. I see this as a positive development because [好处].", "More cities are building cycle lanes. I see this as a positive development because it makes travel safer."},
			{"认为是坏事", "I believe the shift towards [新趋势] is harmful because [原因].", "I believe the shift towards longer working hours is harmful because it leaves little time for rest."},
			{"承认代价，再做判断", "Although [变化] can [不利影响], I consider it a positive development overall.", "Although online shopping can hurt local shops, I consider it a positive development overall."},
		}}
	case TwoPart:
		return o.twoPartIntroduction()
	default:
		return Openings{"找到题目要你回答的核心问题。首句可以直接回答，也可以先说清讨论对象。", [3]Opening{
			{"直接给判断", "In my view, [回答] because [主要理由].", "In my view, children need time for free play because it helps them develop social skills."},
			{"先说争议", "People disagree about [争议点]. I believe [你的判断].", "People disagree about the best age to start school. I believe this depends on the child."},
			{"先说变化", "[现象] has changed the way [人群] [行为].", "Online learning has changed the way adults develop new skills."},
		}}
	}
}

func (o Outline) twoPartIntroduction() Openings {
	set := Openings{"先给每个设问一个简短回答，再把两句接起来。两段正文各展开一问。", [3]Opening{
		{"原因和评价", "[现象] is partly due to [原因]. I see this as a [positive / negative] change because [理由].", "The growth of online learning is partly due to lower costs. I see this as a positive change because more adults can study."},
		{"原因和影响", "One reason for [现象] is [原因]. This can lead to [影响].", "One reason for rising car use is poor public transport. This can lead to heavier traffic."},
		{"先回答一问，再转到另一问", "In my view, [第一问的回答]. As for [第二问的主题], [第二问的回答].", "In my view, homework can help pupils practise new skills. As for its length, ten minutes a day is enough for young children."},
	}}
	switch {
	case o.mentions("outweigh"):
		set.Choices[0] = Opening{"解释动机，再权衡", "[人群] often [做法] to [目的]. I believe the benefits outweigh the drawbacks.", "Cities often cut bus fares to reduce traffic. I believe the benefits outweigh the drawbacks."}
	case o.mentions("positive") && o.mentions("negative"):
		// The first choice already addresses both questions.
	case o.mentions("how can", "how could"):
		set.Choices[0] = Opening{"先说原因，再讲方法", "[现象] is often linked to [原因]. [人群] can [目标] by [做法].", "Interest in family history is often linked to curiosity about the past. People can trace their roots by consulting local records."}
	case o.mentions("value of") && o.mentions("arguments"):
		set.Choices[0] = Opening{"说出两种安排各自的价值", "[方案一] allows [人群] to [好处一], while [方案二] can [好处二].", "Long breaks allow pupils to rest, while shorter breaks can help them remember what they have learnt."}
	case o.mentions("how important"):
		set.Choices[0] = Opening{"先表态，再说明重要性", "I [agree / disagree] that [主张]. I consider [活动] important because [理由].", "I agree that schools spend too much time on tests. I consider play important because it helps children cooperate."}
	case o.mentions("why ", "reasons for", "how has "):
		set = set.prefer(1)
	default:
		set = set.prefer(2)
	}
	return set
}
