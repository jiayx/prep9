package coach

// A pattern is a question to explore, not evidence that the effect occurs.
// The second topic is an original exercise for libraries with no matching pack.
func forward(c Chain, start, bridge, result string) Argument {
	return Argument{Chain: c, Start: start, Bridge: bridge, Result: result}
}

func backward(c Chain, start, bridge, result string) Argument {
	return Argument{Chain: c, FromResult: true, Start: start, Bridge: bridge, Result: result}
}

var patterns = map[Chain]Pattern{
	perspective: {
		"接触不同做法 → 理解对方的处境 → 更会与人相处",
		"举一个具体分歧。了解对方的情况以后，你会怎样改变自己的做法？",
		[2]string{"see an issue from another perspective · 换个角度看问题", "avoid misunderstandings · 减少误解"},
		"[谁] who understands why [对方的难处] can [调整做法].",
		"A nurse who understands why a patient is anxious can explain the procedure more gently.",
		"Should students of different ages work on school projects together? Give your view.",
		backward(perspective, "同组的低年级学生还不会用某些工具", "年长的学生得先听懂困难，再调整讲解方式", "和不同年龄的同学合作能锻炼沟通能力"),
	},
	friendship: {
		"感到被理解 → 愿意继续来往 → 找到归属感",
		"对方为什么愿意再来一次？说清楚从一次接触到持续交往的过程。",
		[2]string{"listen to someone’s concerns · 听取顾虑", "feel part of a group · 融入集体"},
		"When [谁] listens to [对方的顾虑], [对方] may feel more comfortable [做什么].",
		"When a teammate listens to a new player's concerns, the player may feel more comfortable coming back.",
		"Should universities pair new students with a more experienced student? Explain your view.",
		forward(friendship, "高年级同学也经历过初入大学时的迷茫", "新生发现有人理解自己的困难，更愿意经常一起吃饭和聊天", "持续的交往能让新生更快融入校园"),
	},
	community: {
		"把自己当成其中一员 → 愿意共同出力 → 社区联系更紧密",
		"除了感到亲切，居民还会一起做哪件具体的事？",
		[2]string{"take part in local projects · 参加社区活动", "build trust among neighbours · 增进邻里信任"},
		"[哪些人] who feel responsible for [共同事务] may [行动] together.",
		"Residents who feel responsible for a shared courtyard may organise repairs together.",
		"Should towns set aside land for community gardens? Explain one possible social effect.",
		forward(community, "居民在公共菜园里都有自己照看的地块", "为了让园子保持整洁，邻居们会一起安排浇水和清扫", "日常合作能让原本陌生的邻居更信任彼此"),
	},
	choice: {
		"有选择权 → 感到被重视 → 更愿意融入集体",
		"谁能决定什么？举一件选择会改变参与意愿的事。",
		[2]string{"have a say in · 参与决定", "feel valued · 感到被重视"},
		"[哪些人] who help choose [具体事项] may feel [谁] takes their needs seriously.",
		"Players who help choose training times may feel the club takes their needs seriously.",
		"Should local residents help decide how a public park is used? Give your view.",
		backward(choice, "居民有权选择在公园增加哪些设施", "建议被采纳让他们觉得自己的需要受到重视", "他们可能更愿意把公园当成自己的社区空间来维护"),
	},
	history: {
		"了解过去的生活 → 找到与今天的联系 → 对当地更有归属感",
		"想想过去和今天有哪些相同之处。它为什么会让人觉得自己属于这里？",
		[2]string{"trace the history of · 追溯历史", "feel connected to · 感到与……有联系"},
		"[了解过去的方式] can help [谁] see how much they have in common with [哪一代人].",
		"Reading old diaries can help pupils see how much they have in common with earlier generations.",
		"Should public libraries record the stories of older residents? Explain one benefit.",
		forward(history, "居民可以听到前几代人怎样使用同一条街道的故事", "他们在老故事里认出了自己每天经过的地方", "这段共同的记忆能加深居民对当地的归属感"),
	},
	teamwork: {
		"认同团队 → 主动配合、减少返工 → 降低成本",
		"同事之间会多做哪一步配合？这能省下哪些重复劳动？",
		[2]string{"share information with colleagues · 和同事分享信息", "cut operating costs · 降低运营成本"},
		"[哪些人] who share [信息] can prevent [谁] from [重复劳动].",
		"Technicians who share repair notes can prevent colleagues from repeating the same checks.",
		"Some employers give bonuses to whole teams instead of individuals. What is one advantage?",
		backward(teamwork, "团队奖金使同事更容易把彼此的工作看成共同任务", "他们更愿意及早分享进度，避免两个人处理同一笔订单", "减少重复工作可以降低公司的成本"),
	},
	tradition: {
		"参与传统活动 → 对群体有归属感 → 加深文化认同",
		"参加者实际做了什么？他们由此理解了哪种本地特色？",
		[2]string{"pass on a custom · 传承习俗", "strengthen cultural identity · 增强文化认同"},
		"[亲身参与的活动] can help [谁] understand why [习俗] matters to [群体].",
		"Making a traditional dish with relatives can help children understand why a festival matters to their family.",
		"Should schools teach local crafts alongside modern design? Give your view.",
		forward(tradition, "学生跟本地手艺人学编织", "亲手制作时，他们能了解图案和当地生活的关系", "他们可能更认同自己的文化，也更愿意传承手艺"),
	},
	creativity: {
		"接触不同领域 → 把两种做法结合起来 → 想出新办法",
		"哪两个领域的做法可以结合？举一个具体的例子。",
		[2]string{"draw on ideas from · 借鉴……的想法", "develop a new approach · 想出新办法"},
		"[谁] can draw on [其他领域] to [具体创新].",
		"An architect can draw on biology to design a building that stays cool without air conditioning.",
		"Should engineering students take an art course? Explain how it could affect their work.",
		backward(creativity, "工程学生在艺术课上接触到折纸方法", "他们可以把折叠的原理用到结构设计中", "跨学科学习可能帮助他们设计出更方便携带的设备"),
	},
	timeSaved: {
		"少做一步或做得更快 → 节省时间 → 做更多事",
		"和原来的做法比，具体省掉了哪一步？谁能用这段时间做什么？",
		[2]string{"cut down on travel time · 缩短出行时间", "leave more time for · 留出更多时间做……"},
		"[新做法] saves [谁] [省去的事] and leaves more time for [用途].",
		"Booking a place online saves visitors a trip to the ticket office and leaves more time for the exhibition.",
		"Should libraries let readers renew books online? Explain one benefit to readers.",
		forward(timeSaved, "读者可以在网上续借图书", "他们不必特意去图书馆排队", "忙碌的读者可以把省下来的时间用来阅读"),
	},
	demand: {
		"需求上升 → 商家扩大供应 → 增加就业和收入",
		"多了哪些顾客？商家为什么有必要再招人或增加产量？",
		[2]string{"meet growing demand · 满足增长的需求", "create local jobs · 在当地创造就业机会"},
		"If more people [购买行为], [商家] may need extra staff for [具体工作].",
		"If more people order fresh bread, a bakery may need extra staff for the morning shift.",
		"Some towns hold a weekly night market. How might this benefit the local economy?",
		forward(demand, "夜市吸引更多游客在当地吃晚饭", "摊主为了应付晚间增加的订单可能需要人手", "附近居民因此能获得新的兼职收入"),
	},
	output: {
		"提高效率 → 同样的投入能生产更多 → 增加经济产出",
		"先固定人数或工时。为什么同样的投入能多完成一些工作？",
		[2]string{"raise productivity · 提高生产率", "increase output · 增加产出"},
		"With [改进措施], [谁] can [完成更多工作] in a single shift.",
		"With clearer labels, warehouse workers can pack more orders in a single shift.",
		"Should governments help small factories train staff to use new tools? Explain one economic benefit.",
		backward(output, "工人学会正确调试新设备", "机器停工的时间减少，同一班工人能加工更多零件", "许多工厂都这样改进时，整个行业的产出就可能增加"),
	},
	pollution: {
		"化石燃料用量改变 → 空气质量变化 → 影响居民健康",
		"具体是哪种排放？附近的人接触到它的机会怎样变化？",
		[2]string{"reduce exhaust emissions · 减少尾气排放", "be exposed to air pollution · 接触空气污染物"},
		"With fewer [排放源] near [地点], [谁] may breathe in less [污染物].",
		"With fewer diesel vans near the school, children may breathe in less exhaust on their way to class.",
		"Should towns replace diesel buses with electric ones? Explain one effect on nearby residents.",
		forward(pollution, "电动公交车在行驶时不排放柴油尾气", "经常在站台候车的人吸入的尾气可能减少", "这有助于降低交通污染给当地居民带来的健康风险"),
	},
	direct: {
		"题目的具体条件 → 人的行为怎样变化 → 回答本题",
		"如果拿掉题目中的条件，结果还会一样吗？把差异讲出来。",
		[2]string{"make it easier to · 让……更容易", "reduce the risk of · 降低……的风险"},
		"[条件] make it easier for [谁] to [具体行动].",
		"Clear instructions make it easier for new volunteers to sort donations correctly.",
		"Should schools allow pupils to borrow musical instruments? Give your view.",
		backward(direct, "学校允许学生把乐器借回家", "买不起乐器的学生也可以在放学后练习", "更多孩子有机会坚持学习音乐"),
	},
}
