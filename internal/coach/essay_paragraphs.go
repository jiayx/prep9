package coach

func (o Outline) essayBody(first bool) Openings {
	switch o.Topic {
	case Discuss:
		if first {
			return Openings{"先说明是谁的观点，再解释这群人为什么这么想。", [3]Opening{
				{"从第一方的理由开始", "Those who support [方案一] argue that [理由].", "Those who support longer school days argue that pupils need more time to practise."},
				{"从具体好处开始", "One argument in favour of [方案一] is that [好处].", "One argument in favour of online classes is that students can study at their own pace."},
				{"从某类人出发", "For [人群], [方案一] can [好处].", "For working parents, a longer school day can make childcare easier to arrange."},
			}}
		}
		return Openings{"把话题转到另一方，说明它的理由。想表达自己的偏好时，再补上判断。", [3]Opening{
			{"转到另一方", "Others, however, believe that [观点二] because [理由].", "Others, however, believe that school days should be shorter because children need time to rest."},
			{"对照上一方的关注点", "By contrast, supporters of [方案二] place more emphasis on [关注点].", "By contrast, supporters of shorter school days place more emphasis on family time."},
			{"说明自己更支持哪方", "I find the case for [方案二] more convincing because [理由].", "I find the case for shorter lessons more convincing because young children need regular breaks."},
		}}
	case Balance:
		if first {
			return Openings{"先写你认为分量较小的一面。这样下一段就能解释为什么另一面更重要。", [3]Opening{
				{"准备论证利大于弊", "One drawback of [做法] is that [不利影响].", "One drawback of remote work is that new staff may feel isolated."},
				{"准备论证弊大于利", "One clear benefit of [做法] is that [好处].", "One clear benefit of driving to work is that it saves time."},
				{"先承认一个局限", "It is true that [做法] can [实际影响].", "It is true that free bus services can be expensive to run."},
			}}
		}
		return Openings{"接着比较两边的影响。可以比较影响的人数、持续的时间或解决问题的难度。", [3]Opening{
			{"解释为什么好处更大", "However, I believe [好处] matters more because [比较依据].", "However, I believe the time saved matters more because it benefits employees every day."},
			{"解释为什么代价更大", "Despite this benefit, [代价] is a more serious concern because [理由].", "Despite this benefit, air pollution is a more serious concern because it affects everyone in the city."},
			{"用具体标准权衡", "In the long term, [长期好处] outweighs [短期代价].", "In the long term, the reduction in traffic outweighs the initial cost of new bus lanes."},
		}}
	case ProsCons:
		if first {
			return Openings{"先写一个好处，让读者知道谁能受益。", [3]Opening{
				{"直接点明好处", "One advantage of [做法] is that [好处].", "One advantage of studying abroad is that students use another language every day."},
				{"突出受益的人", "[做法] allows [人群] to [能做的事].", "Working from home allows parents to spend more time with their children."},
				{"解释如何受益", "By [做法], [人群] can [结果].", "By sharing a flat, students can reduce their living costs."},
			}}
		}
		return Openings{"上段讲了好处，这段转向具体代价。", [3]Opening{
			{"转到弊端", "However, one drawback of [做法] is that [弊端].", "However, one drawback of studying abroad is that students may feel lonely."},
			{"说明好处背后的代价", "This [好处] can come at a cost. [具体代价].", "This flexibility can come at a cost. Employees may find it harder to switch off after work."},
			{"从另一群体看问题", "For [另一群体], however, [做法] can [造成的问题].", "For neighbours, however, late opening hours can cause noise problems."},
		}}
	case Solution:
		if first {
			set := Openings{"先分清题目问的是为什么发生，还是会造成什么后果。", [3]Opening{
				{"解释成因", "One reason for [现象] is that [原因].", "One reason for heavy traffic is that many commuters have no reliable alternative to driving."},
				{"说明造成的问题", "One problem caused by [现象] is [后果].", "One problem caused by heavy traffic is poor air quality."},
				{"说明谁受到了影响", "[现象] makes it difficult for [人群] to [做某事].", "High rents make it difficult for young adults to live independently."},
			}}
			if o.mentions("what problems", "which problems", "problems does", "problems can", "what are the problems") {
				return set.prefer(1)
			}
			return set
		}
		return Openings{"直接回应前文指出的问题，说清谁能采取什么措施。", [3]Opening{
			{"提出具体措施", "To address this problem, [谁] could [措施].", "To address this problem, local councils could run more buses during rush hour."},
			{"说出具体方法", "One way to reduce [问题] is to [做法].", "One way to reduce food waste is to sell smaller portions."},
			{"从执行者入手", "[谁] could help by [动名词短语].", "Employers could help by allowing staff to start work at different times."},
		}}
	case TwoPart:
		i := 2
		if first {
			i = 1
		}
		p := o.Paragraphs[i]
		set := Openings{"用本段对应的问题起笔，直接回答，再补理由或例子。", [3]Opening{
			{"给出回答和理由", "[直接回答]. This is because [理由].", "Children need time to play. This is because play helps them develop social skills."},
			{"点出正在讨论的对象", "When it comes to [话题], [具体看法].", "When it comes to school holidays, parents often need reliable childcare."},
			{"从具体对象切入", "For [人群], [话题] can [结果].", "For older residents, free buses can make regular visits to family easier."},
		}}
		if !first {
			set.Choices[1] = Opening{"转到第二问", "As for [第二问的主题], [直接回答].", "As for the cost, local councils could cover it through parking fees."}
		}
		if p.Frame != "" {
			set.Tip = p.Task
			set.Choices[0] = Opening{p.Focus, p.Frame, p.Example}
		}
		return set
	case Evaluate:
		if first {
			return Openings{"把好或坏落实到一个实际影响上，交代对谁有影响。", [3]Opening{
				{"积极影响", "One positive effect of [变化] is that [好处].", "One positive effect of cheaper internet access is that more people can study online."},
				{"消极影响", "A major concern is that [不利后果].", "A major concern is that young children spend less time playing outdoors."},
				{"从受影响的人说起", "For [人群], this change means [具体变化].", "For working parents, this change means less time on the road."},
			}}
		}
	}
	if first {
		return Openings{"把第一个理由直接写出来。下一句可以解释这个理由怎样影响一个具体的人。", [3]Opening{
			{"直接给出理由", "One reason is that [理由]. This means that [结果].", "One reason is that flexible hours reduce commuting time. This means that parents have more time at home."},
			{"从一个群体入手", "For [人群], [做法] can [具体影响].", "For young children, free play can improve social skills."},
			{"先写主要顾虑", "My main concern is that [担心的问题].", "My main concern is that students may struggle to stay focused at home."},
		}}
	}
	return Openings{"先想好这一段是补充、转折还是换角度，再决定怎么起笔。", [3]Opening{
		{"补充另一个理由", "Another reason is that [不同的理由].", "Another reason is that working at home can help some employees concentrate."},
		{"承认另一面，再回到立场", "Although [另一方有道理的地方], [你的判断].", "Although working alone can be difficult, regular meetings can help employees stay in touch."},
		{"换一个角度", "[做法] can also affect [另一群体] by [具体方式].", "Remote work can also affect employers by reducing the need for office space."},
	}}
}

func (o Outline) essayConclusion() Openings {
	set := Openings{"把前面讲过的理由收回到题目的问题上。结尾不引入新观点或例子。", [3]Opening{
		{"重申立场", "In conclusion, I believe [立场] because [概括理由].", "In conclusion, I believe flexible working hours are beneficial because they give families more time together."},
		{"用理由引出建议", "For these reasons, I believe [谁] should [主张].", "For these reasons, I believe schools should give children more time to play."},
		{"保留条件", "In short, [做法] is beneficial as long as [条件].", "In short, working from home is beneficial as long as employees receive enough support."},
	}}
	switch o.Topic {
	case Discuss:
		set.Choices[0] = Opening{"回应双方，再给判断", "In conclusion, while [第一方的理由], I believe [自己的判断].", "In conclusion, while longer lessons allow more practice, I believe shorter ones help pupils concentrate."}
	case Balance:
		set.Choices[0] = Opening{"重申权衡结果", "On balance, I believe [更重要的一面] outweighs [另一面].", "On balance, I believe the time saved outweighs the loss of daily contact with colleagues."}
		set.Choices[1] = Opening{"总结具体比较", "In conclusion, [一方的影响] is more significant than [另一方的影响].", "In conclusion, the cost to public health is more significant than the convenience of driving."}
	case ProsCons:
		set.Choices[0] = Opening{"概括两面", "In conclusion, [做法] can [好处], but it can also [弊端].", "In conclusion, studying abroad can improve language skills, but it can also be costly."}
		set.Choices[1] = Opening{"好处与代价", "In short, [好处] comes at the cost of [代价].", "In short, greater flexibility comes at the cost of less contact with colleagues."}
		set.Choices[2] = Opening{"概括两种影响", "To sum up, [做法] offers [优势] while creating [困难].", "To sum up, remote work offers convenience while creating challenges for teamwork."}
	case Solution:
		set.Choices[0] = Opening{"对照问题和措施", "In conclusion, [问题] can be reduced by [措施].", "In conclusion, traffic congestion can be reduced by improving bus services."}
		set.Choices[2] = Opening{"点明成因和对策", "In short, [原因] contributes to [问题], and [措施] could help.", "In short, poor planning contributes to food waste, and smaller portions could help."}
	case Evaluate:
		set.Choices[0] = Opening{"回到好坏判断", "For these reasons, I see [变化] as a [positive / negative] development.", "For these reasons, I see the growth of public transport as a positive development."}
	case TwoPart:
		set.Choices[0] = Opening{"概括两问的答案", "In conclusion, [第一问的结论], and [第二问的结论].", "In conclusion, high rents explain the move to smaller homes, and this trend can make family life more difficult."}
		set.Choices[1] = Opening{"把原因和影响分开说", "To sum up, [现象] is largely due to [原因]. Its main effect is [影响].", "To sum up, the rise in cycling is largely due to safer roads. Its main effect is less congestion."}
		set.Choices[2] = Opening{"简短回应两个方面", "In short, [第一个回答]. As for [第二个话题], [第二个回答].", "In short, buses are popular because they are affordable. As for safety, better lighting would help."}
	}
	return set
}
