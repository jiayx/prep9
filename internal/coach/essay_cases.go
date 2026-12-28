package coach

import (
	"fmt"
	"strings"
)

// Short anchors only identify a question the learner has installed. All
// readings and possible arguments are teaching examples written for Prep9.
type essayCase struct {
	match, reading string
	first, second  Argument
}

func (c essayCase) matches(question string) bool {
	return strings.Contains(strings.ToLower(strings.Join(strings.Fields(question), " ")), c.match)
}

func (c essayCase) plan() *Reasoning {
	return &Reasoning{c.reading, []Argument{c.first, c.second}}
}

func (o Outline) essayPractice(id string) *Reasoning {
	if c, ok := essays[id]; ok && c.matches(o.question) {
		return c.plan()
	}
	if o.mentions("be allowed to work from home", "allow employees to work from home", "have the option to work from home", "let employees work from home") {
		benefit := forward(timeSaved, "员工在家办公时不用每天往返公司", "他们可以把原本堵在路上的时间用来接孩子", "工作日也能有更多时间陪伴家人")
		cost := backward(teamwork, "新人很少有机会和身边的同事随口交流", "不了解团队分工时，新人可能把同事已经做过的事再做一遍", "如果没有顺畅的沟通安排，居家办公可能拖慢团队进度")
		switch o.Topic {
		case Opinion:
			return &Reasoning{"留意题目问的是允许居家办公，还是要求所有人都在家工作。", []Argument{benefit, cost}}
		case Balance:
			return &Reasoning{"比较居家办公对员工和团队的影响。想想哪些困难可以解决，哪些好处能长期保留。", []Argument{cost, benefit}}
		case ProsCons:
			return &Reasoning{"讨论允许居家办公的利和弊。可以分别考虑员工自己的安排和同事之间的配合。", []Argument{benefit, cost}}
		}
	}
	// With no known topic, ask for evidence rather than assume a particular
	// stance or invent a connection to one of the twelve examples.
	r := &Reasoning{Reading: o.Paragraphs[0].Focus + "。圈出题目中的人群和限定词，检查每段是否回答了对应的问题。"}
	for i, body := range o.Paragraphs[1:3] {
		a := forward(direct, body.Focus, "与原来的情况相比，谁的哪一个行动变了？为什么？", "这个变化怎样支持你对题目的回答？")
		if i == 1 {
			a = backward(direct, "这件事发生需要什么具体条件？", "在这个条件下，谁会怎样做？这能解释你的判断吗？", body.Focus)
		}
		a.open = true
		r.Bodies = append(r.Bodies, a)
	}
	return r
}

// Match before loading another pack. Verify its question again after reading:
// a pack with the same ID may have been edited or replaced.
func (a Argument) CanPractiseWith(id string) bool {
	c, ok := essays[id]
	return ok && (a.matchesExercise(c.first) || a.matchesExercise(c.second))
}

func (a Argument) matchesExercise(other Argument) bool {
	// With no specific theme, transfer the same reasoning direction.
	return other != a && other.Chain == a.Chain && (a.Chain != direct || a.FromResult == other.FromResult)
}

func (a Argument) WithQuestion(id, question string) (Transfer, bool) {
	c, ok := essays[id]
	if !ok || !c.matches(question) {
		return Transfer{}, false
	}
	for i, other := range []Argument{c.first, c.second} {
		if a.matchesExercise(other) {
			book, test, _ := strings.Cut(strings.TrimPrefix(id, "cam"), "-t")
			return Transfer{Source: "Cam " + book + " Test " + test, Question: question, Reading: c.reading, Role: fmt.Sprintf("Body %d", i+1), Argument: other}, true
		}
	}
	return Transfer{}, false
}

var essays = map[string]essayCase{
	"cam11-t1": {"railways rather than roads", "比较两种公共投资。要说明铁路为什么比修路更值得，或哪些地方例外。",
		forward(pollution, "有直达列车的通勤者可以少开车", "如果足够多的人改乘火车，沿线道路的尾气排放会减少", "居民接触交通污染的机会降低，这是优先投资铁路的一个理由"),
		backward(timeSaved, "个别偏远村庄离车站很远", "修好连接村庄的公路可以让送货车少绕路", "对这些地方来说，改善公路可能更能缩短运输时间")},
	"cam11-t2": {"waste from homes", "问的是法律有多必要。既要考虑强制措施，也要检验有没有别的办法。",
		forward(direct, "如果混投垃圾会被拒收，家庭就得重新分类", "为了避免重复处理，居民可能会在丢弃时就分好类", "在规则清楚且能执行的地方，立法有助于提高回收率"),
		backward(timeSaved, "社区把回收桶设在住户每天经过的出口", "住户不再需要专门跑一趟回收站", "即便没有处罚，更便利的服务也可能提高回收率")},
	"cam11-t3": {"reason for learning a foreign language", "留意 only。先解释旅行和工作的实际需要，再找一个不出国也成立的理由。",
		backward(timeSaved, "旅客能直接用当地语言问路", "他们不必反复查词或请人翻译", "外语能帮旅行者更快解决出行问题"),
		forward(perspective, "在本地学习外语也会接触不同的礼貌习惯", "学习者开始理解同一句话在不同文化中可能有不同含义", "他们在本地与外语使用者相处时也能减少误解")},
	"cam11-t4": {"economic progress", "双方分歧在于经济是否应该排第一。别只列经济发展和其他进步的好处。",
		forward(output, "企业引进合适的设备并培训员工", "员工在相同工时内生产更多产品，销量增长也能带来更多税收", "经济增长能为公共服务提供资金，这是政府优先发展经济的一个理由"),
		backward(community, "公共设施让不同居民都觉得自己是社区的一员", "他们更愿意一起维护公共空间，协商使用规则", "这种社会凝聚力也值得政府重视，收入增长本身无法保证它")},

	"cam12-t1": {"as much information as possible", "讨论哪些知识可以公开、哪些需要保留。记得说明你划分界限的依据。",
		forward(creativity, "研究团队公开了测试方法", "其他领域的研究者可以把它和自己的工具结合", "共享信息可能带来原团队没想到的用途"),
		backward(direct, "一家公司花了多年研发新工艺", "如果对手可以立即免费复制，公司可能收不回投入", "商业研究的部分细节有理由暂时保密")},
	"cam12-t2": {"large number of young adults", "比较年轻成年人占比高的利弊，说明在什么条件下哪方面影响更大。",
		forward(direct, "许多年轻人在同一时期进入就业市场", "如果新岗位增长较慢，求职者就得争夺有限的职位", "部分年轻人可能长期找不到合适的工作"),
		backward(output, "年轻劳动者有机会接受职业训练并进入合适的岗位", "熟练工人能让已有设备运转得更充分", "如果岗位充足，长期增加的产出可能超过短期就业压力")},
	"cam12-t3": {"very fast trains", "比较新建城际快线与改善已有公交。注意受益人群和出行频率。",
		forward(timeSaved, "高速列车能减少两个城市之间的旅行时间", "一些乘客可以当天往返，不用提前一晚出发", "经常跨城工作的人能从新线路中节省很多时间"),
		backward(pollution, "现有公交线路增加班次后，通勤者更容易赶上车", "部分人可能放弃单独开车，市中心的尾气随之减少", "改善现有公交也可能让大量居民受益于更清洁的空气")},
	"cam12-t4": {"choices on everyday matters", "区分日常小事和直接影响孩子的决定。两种看法的范围不完全相同。",
		forward(perspective, "如果每次家庭活动都只按孩子的偏好安排", "孩子很少需要考虑其他家人为什么有不同的需要", "他们可能较难养成换位思考的习惯"),
		backward(choice, "孩子可以参与决定自己参加哪种课外活动", "父母愿意听取意见，让孩子觉得自己的需要受到重视", "孩子更愿意和家人一起承担决定带来的责任")},

	"cam13-t1": {"serious social problems", "题目同时问社交和办事上的困难，还要回应这些困难有多严重。",
		forward(friendship, "新居民听不懂邻居聊天时的玩笑", "他们担心回应不当，可能逐渐不再加入谈话", "缺少持续交往会让他们很难融入社区"),
		backward(timeSaved, "租客看不懂租约里的关键条款", "他们得先找到翻译，再和房东确认细节", "语言障碍可能使日常事务耗时更长，甚至耽误签约")},
	"cam13-t2": {"too many choices", "选择多和选择过多有区别。判断什么时候额外的选项反而造成负担。",
		forward(timeSaved, "消费者面对许多差别很小的套餐", "他们需要花时间逐项核对价格和限制", "多出来的选择可能让日常决策变慢"),
		backward(choice, "不同作息的学生可以自己选择上课时间", "他们觉得自己的实际困难得到了学校的考虑", "在需求差异明显时，更多选项反而能鼓励参与")},
	"cam13-t3": {"history is one of", "讨论历史和科技课程在今天各有什么价值，给出比较它们的标准。",
		forward(history, "学生调查家乡早年的生活和工作方式", "他们能看出当地过去的行业怎样影响今天的街区", "学习历史可以加深学生对家乡的归属感"),
		backward(creativity, "学生在科技课上同时接触编程和物理", "他们能把传感器知识用到自己编写的程序中", "科技课程有助于学生想出解决现实问题的新方法")},
	"cam13-t4": {"advances made in agriculture", "解释为什么产量提高后仍有人挨饿，再让对策针对同一个原因。",
		forward(direct, "有些地区能生产更多粮食，偏远村庄却缺少运输条件", "收获的食物没有及时送到缺粮地区", "产量提高也未必让每个家庭都能获得食物"),
		backward(timeSaved, "政府修好产区和偏远村庄之间的道路", "运粮车可以少绕路，减少运输途中变质的损失", "更多食物能及时送到原本缺粮的地方")},

	"cam14-t1": {"accept a bad situation", "对比接受困境和主动改变。说明哪些限制会影响你的选择。",
		forward(direct, "收入有限的人暂时留在不满意的岗位上", "稳定的工资让他们能继续支付必要开支", "短期接受现状有助于避免更大的财务压力"),
		backward(direct, "在职者利用空闲时间学习新技能", "他们能够申请原先不够资格的职位", "主动改变可能让他们长期摆脱不合适的工作")},
	"cam14-t2": {"loss of particular species", "讨论物种消失和另一项环境问题，用影响范围或可逆性比较轻重。",
		forward(direct, "某地为作物授粉的昆虫大幅减少", "依赖这些昆虫的植物更难繁殖", "一个物种的消失可能波及整个生态系统"),
		backward(pollution, "城市中许多车辆燃烧汽油或柴油", "排放物会积聚在车流密集的街道，居民每天都会接触", "空气污染对众多居民的健康影响也是一项迫切问题")},
	"cam14-t3": {"music is a good way", "要同时想到年龄和文化差异。解释音乐如何让人真正产生交流。",
		forward(perspective, "不同文化背景的人在排练时对节奏有不同理解", "他们要听取彼此的解释，协商怎样配合演奏", "共同演奏可以减少文化差异带来的误解"),
		backward(tradition, "老人教孩子唱当地流传的歌谣", "解释歌词时，两代人能一起了解节庆习俗的由来", "这种共同的文化体验让不同年龄的人更亲近")},
	"cam14-t4": {"choose to be self-employed", "第一问解释为什么选择自雇，第二问只分析自雇的不足。",
		forward(direct, "需要照顾家人的人很难接受固定班次", "自己接单能让他们把工作安排在家人不需要照料的时段", "掌握工作时间是一些人选择自雇的原因"),
		backward(teamwork, "独自经营的人手边没有可以随时分工的同事", "他们既要服务客户，又得自己处理账单和售后", "少了团队配合，他们能用来完成收费工作的时间可能减少")},

	"cam15-t1": {"owning a home", "先解释为什么有人看重买房，再评价这个观念。记得和租房作比较。",
		forward(community, "自住房让一些家庭可以长期留在同一街区", "他们愿意投入时间认识邻居，参与共同事务", "这种稳定的社区联系能解释为什么他们重视房屋所有权"),
		backward(direct, "一些人认为无论收入多少都应尽早买房", "为凑首付和还贷，他们可能用尽应急储蓄", "把买房视为必需品可能让部分家庭承担过大的风险")},
	"cam15-t2": {"printed newspapers or books", "留意 nobody 和免费阅读的前提。能上网阅读，是否就意味着没人再买纸质书报？",
		forward(timeSaved, "有网络的读者可以直接打开新闻页面", "他们不用去报刊亭，也不必等待报纸送到", "方便的在线阅读可能减少购买纸质报纸的需求"),
		backward(direct, "有些读者喜欢在纸页上做批注并长期保存", "即使可以免费在线阅读，纸质书仍然有独特用途", "这类读者可能继续购书，因此很难说所有人都会放弃纸质书")},
	"cam15-t3": {"advertising is extremely successful", "分别解释广告如何促成购买，以及重复出现为何可能让人忽略它。",
		forward(direct, "广告展示新工具如何解决常见的家务问题", "原本不了解产品的人看到用途后可能愿意试用", "具体的使用场景能把注意力转化成购买需求"),
		backward(direct, "同一条广告在许多视频前反复播放", "观众一认出开头就会跳过或移开视线", "广告频繁出现反而可能让观众忽略产品信息")},
	"cam15-t4": {"achieve anything", "讨论的是告诉孩子努力就能做到任何事的利弊，尤其留意 anything。",
		forward(direct, "孩子相信继续练习能改善表现", "遇到一道难题时，他们可能愿意再试几种方法", "这种鼓励有助于孩子养成坚持的习惯"),
		backward(direct, "有些机会还取决于家庭资源和名额", "如果孩子只相信努力决定一切，就可能把落选完全归咎于自己", "过于绝对的鼓励可能损害孩子的信心")},

	"cam16-t1": {"history of the house", "分别回答人们为什么好奇，以及怎样查证。对象是自己住的房子或建筑。",
		forward(history, "居民发现自己的住宅以前有别的用途", "他们想知道以前的住户如何使用同一处空间", "希望把自己的生活和当地过去联系起来，能解释这种好奇心"),
		backward(direct, "居民可以查阅不同年代的建筑图纸和登记记录", "对照地址、日期和布局就能发现房屋何时改建", "这些证据可以帮助他们还原住宅的用途变化")},
	"cam16-t2": {"their products are new", "解释为什么广告强调新意，再评价这种营销做法。不要只评价新产品。",
		forward(direct, "同一类商品的基本功能越来越相似", "商家突出一项新功能，能让已有同类商品的人考虑换新", "吸引老顾客再次购买是商家强调新意的一个动机"),
		backward(direct, "广告把很小的外观变化也当成升级理由", "消费者可能提早丢弃仍能正常使用的产品", "一味强调新意可能造成不必要的浪费")},
	"cam16-t3": {"sugary products", "把重点放在涨价能否减少糖的摄入，说明购买者如何应对价格变化。",
		forward(direct, "如果含糖饮料涨价而无糖选择较便宜", "预算有限的顾客可能改买无糖饮料", "在有替代品时，价格调整有可能帮助人们减少糖的摄入"),
		backward(direct, "如果替代饮料同样昂贵或难以买到", "习惯购买含糖饮料的人可能在其他开支上节省", "仅靠涨价未必能改变他们的糖摄入量")},
	"cam16-t4": {"driverless", "比较全面无人驾驶带来的好处和代价。别把自动驾驶等同于电动车。",
		forward(direct, "货运公司不再需要随车司机", "部分职业司机在转岗之前可能失去主要收入来源", "大规模转变会带来需要权衡的就业成本"),
		backward(timeSaved, "乘客不再需要自己操控车辆", "如果可以安全阅读，他们能在车上处理部分日常事务", "路程虽然没有变短，通勤者下班后可支配的时间却可能增加")},

	"cam17-t1": {"professional lives", "职业和个人生活都要考虑。比较风险可能带来的收益与损失。",
		forward(direct, "把大部分积蓄投入一项不确定的计划", "一旦计划失败，家庭可能无力支付紧急开支", "缺乏保障时，冒险可能造成很难弥补的损失"),
		backward(creativity, "接受一个不熟悉的工作项目需要学习其他领域的技能", "员工能把新方法和原来的专业经验结合起来", "在损失可控时，尝试新工作可能培养长远的创新能力")},
	"cam17-t2": {"every day on their smartphones", "先解释儿童每天使用手机很久的原因，再评价长时间使用产生的影响。",
		forward(direct, "短视频应用会自动播放下一条内容", "孩子不必主动选择就能继续观看，很少停下来决定是否结束", "缺少自然停顿可能让他们花在手机上的时间越来越长"),
		backward(friendship, "孩子把许多课余时间花在独自刷手机上", "面对面倾听朋友、回应彼此困难的机会减少", "如果其他交往也很少，长时间使用手机可能妨碍建立友谊")},
	"cam17-t3": {"where they did their training", "比较要求专业人士留在培训国工作和允许自由流动，别漏掉培训地点。",
		forward(direct, "政府投入公共资金培训医生", "如果医生毕业后在培训国工作，本地医院就能用上这些人才", "当地居民能从公共投入中受益，这是支持留在培训国工作的一个理由"),
		backward(choice, "专业人士可以按家庭需要选择工作地点", "这种自主权让他们觉得个人需要得到了尊重", "自愿选择的岗位可能让他们更愿意长期投入")},
	"cam17-t4": {"alternative medicines", "关键是用其他疗法取代常规就诊。要说明这种替代会改变什么。",
		forward(timeSaved, "部分替代疗法可以在家尝试", "使用者免去了预约和往返诊所的时间", "便利性可能是这种选择对忙碌人群的吸引力"),
		backward(direct, "有些人完全用自行尝试的办法取代就诊", "持续的不适可能因此没有及时得到专业评估", "若耽误了必要的诊断，风险可能比节省的时间更重要")},

	"cam18-t1": {"aim of science", "题眼是 most important。比较改善生活和探索未知在科学中的地位。",
		forward(timeSaved, "科学研究可以催生更快的水质检测方法", "工作人员能更早发现问题并通知居民", "这种直接改善日常生活的作用让民生目标值得优先考虑"),
		backward(creativity, "一些基础研究起初没有明确的生活用途", "其他领域的研究者日后可能把这些发现与新工具结合", "给探索留出空间也可能带来意想不到的长期价值")},
	"cam18-t2": {"in addition to their main subjects", "对比跨学科学习和集中精力取得专业资格。解释时间该怎么分配。",
		forward(creativity, "学建筑的学生同时接触心理学", "他们可以把对空间感受的理解用到建筑设计中", "跨学科学习能帮助他们想出更适合使用者的新方案"),
		backward(direct, "某些专业资格要求学生熟练掌握一系列操作", "把有限的课余时间用来反复练习可以减少操作失误", "对有严格考核的学生来说，集中精力学习本专业可能更合适")},
	"cam18-t3": {"rural people are moving", "既要看到进城的人，也要考虑留在农村的人。最后明确总体评价。",
		forward(demand, "人口流入城市带来更多日常服务需求", "如果本地商家扩大营业，就需要增加人手", "部分新居民因此能在城市找到工作"),
		backward(community, "年轻家庭不断搬走后，村里常住人口减少", "原本一起维护公共设施的邻居越来越少", "农村居民之间长期形成的互助关系可能因此减弱")},
	"cam18-t4": {"an ageing population", "权衡老龄化对政府的压力和对社会的好处，说明谁受到什么影响。",
		forward(direct, "需要长期照护的老年居民增多", "政府可能要增加护理人员培训和社区服务的预算", "短期内其他公共服务的可用资金可能受到挤压"),
		backward(output, "愿意参与指导的退休技工可以传授排查故障的经验", "年轻工人解决同一问题需要的时间缩短", "经验传承能提高生产效率，部分抵消人口老龄化的经济压力")},

	"cam19-t1": {"competition at work", "讨论竞争和合作，别忘了题目还提到学校和日常生活。给出你的判断。",
		forward(output, "同年级的学生可以比一比谁在限定时间内正确完成更多题", "为了提高成绩，他们会尝试更高效的解题方法", "适度竞争能鼓励学生在同样的时间里完成更多学习任务"),
		backward(teamwork, "同事把完成订单看成团队共同的责任", "他们会主动分享进度，避免重复处理同一笔业务", "合作可以减少返工，降低公司的运营成本")},
	"cam19-t2": {"working week should be shorter", "讨论缩短工作周和延长周末。不要默认每个行业都能在更少的时间里完成同样多的工作。",
		forward(teamwork, "同事为缩短工作周一起商量交接安排", "共同负责进度让他们更愿意共用资料，减少重复核对", "在能协调分工的团队里，缩短工作周未必会增加成本"),
		backward(output, "一些柜台的开放时间必须覆盖整个工作日", "如果每小时服务的人数不变，减少工时就需要额外人手", "没有效率提升时，延长周末可能使服务量下降或成本上升")},
	"cam19-t3": {"save money for their future", "讨论储蓄对每个人的重要性，尤其要解释年轻人的情况。",
		forward(direct, "任何年龄的人都可能遇到突然中断收入的情况", "平时每月存下一小笔钱就能逐渐积累应急资金", "收入中断时，他们不必完全依赖借款来支付日常开支"),
		backward(direct, "年轻人将来可能希望换工作或参加培训", "有一定储蓄就能支付学习期间的生活费用", "提前储蓄可以让他们更有条件选择长期适合自己的职业")},
	"cam19-t4": {"a supermarket and buy food", "讨论超市销售世界各地食品的影响。比较本地购买者、生产者或环境受到的影响。",
		forward(demand, "超市开始向国外生产者订购当地难以种植的食品", "若订单稳定，出口地的农场可能扩大种植并增加人手", "国际销售可能给当地家庭带来新的收入"),
		backward(pollution, "部分易腐食品需要空运和长途冷藏运输", "如果相比本地供应消耗更多燃料，沿途的废气排放可能增加", "运输方式会影响进口食品给当地空气和居民健康带来的代价")},

	"cam20-t1": {"water supply", "区分人人有权使用清洁水和所有家庭都应免费用水。需要解释两者之间的联系。",
		forward(direct, "低收入家庭不用再支付基本用水费用", "即使收入暂时中断，他们也不必削减饮水和清洁用水", "免费提供基本用水有助于保障每个人的用水权利"),
		backward(direct, "如果所有用水量都免收费，家庭多用水也不用多付钱", "部分人会失去及时修理漏水设备的经济动力", "保障基本需求未必需要取消超额用水的收费")},
	"cam20-t2": {"summer holidays", "一问长暑假的价值，二问支持短暑假的理由。两问都要回到中小学生。",
		forward(tradition, "较长的假期让孩子有机会在家乡住上一段时间", "他们可以跟长辈一起筹备节庆，了解当地习俗的意义", "持续的参与能让孩子对自己的文化产生更强的认同"),
		backward(timeSaved, "假期缩短后，学生离开课堂的时间更短", "如果遗忘的内容减少，老师就能少花时间复习旧知识", "新学期能更早开始新内容，这是支持短假期的一个理由")},
	"cam20-t3": {"times they fly", "权衡少坐飞机带来的环境收益和个人、企业的代价。要考虑人们改用什么方式出行。",
		backward(demand, "部分地区依赖坐飞机到访的游客", "如果游客减少，旅馆和餐厅的订单可能不足以维持原有岗位", "当地企业收入和个人就业都可能受到影响"),
		forward(pollution, "当足够多的短途乘客改乘低排放列车，航空公司可能减少航班", "飞机起降次数减少后，机场周边的燃油废气也会减少", "如果游客仍能乘火车到访，空气质量改善的长期收益就可能大于当地商家的损失")},
	"cam20-t4": {"global fashion trends", "先解释国际潮流怎样影响穿着，再评价这种影响。注意区分传播原因和后果。",
		forward(direct, "不同国家的消费者在网上看到同一批服装款式", "购买需求增加后，更多本地零售商开始销售这些款式", "更容易买到相同的衣服，使全球潮流进一步影响日常穿着"),
		backward(tradition, "如果流行款式逐渐取代当地传统服饰", "年轻人可能少了在节庆中了解服饰图案和习俗的机会", "他们与本地服饰文化的联系可能因此减弱")},

	"cam21-t1": {"tall apartment blocks", "判断高层住宅是否是大城市提供足够住房的最佳办法。要用同一标准比较其他办法。",
		forward(direct, "高层住宅让许多家庭共用同一块建设用地", "在土地紧张的市区，同一地块可以容纳更多住户", "当地价很高时，向上建可能比继续建设低层住宅更能增加供应"),
		backward(timeSaved, "一些城区有结构合适、长期空置的办公楼", "若改造可行，就能省去拆除和重建主体结构的时间", "在住房急缺的地方，改造空楼可能比新建高楼更快提供住所")},
	"cam21-t2": {"theatres and cinemas", "比较线上娱乐与实体场馆。除了方便程度，还要回应场馆的经济和文化作用。",
		forward(timeSaved, "观众在家就可以点播想看的电影", "他们不必赶往影院或等到指定场次", "在线娱乐对时间有限的人很有吸引力"),
		backward(tradition, "本地剧院售票上演传统戏剧", "观众在现场接触地方习俗，门票收入也让剧团能继续演出", "实体场馆可以同时支持当地就业和文化传承")},
	"cam21-t3": {"work placement", "权衡所有本科课程都加入留学或实习经历的利弊。要考虑不同专业和学生的条件。",
		forward(direct, "有些学生需要依靠本地兼职支付生活费", "异地实习或出国学习可能让他们暂停兼职，还要另付住宿费", "统一要求可能给经济条件有限的学生带来额外负担"),
		backward(perspective, "学生在海外课堂或实习团队中遇到不同的沟通习惯", "为了共同完成任务，他们需要了解对方的处境，调整表达方式", "这种经历能帮助他们学会与不同背景的人合作")},
	"cam21-t4": {"formal learning", "分别判断小学是否过于重视正规教学，以及课堂游戏有多重要。游戏和学习可以同时发生。",
		forward(direct, "如果低年级的一节课大多用来抄写规则", "学生就很少有机会自己尝试和解释这些规则", "当练习挤掉了理解过程时，可以说学校过于强调了正规教学"),
		backward(creativity, "在搭桥游戏里，学生既要用到测量，也要尝试不同的形状", "他们可以结合两方面的知识，测试哪种桥面能承受更多重量", "课堂游戏可以让孩子练习用新方法解决问题")},
}
