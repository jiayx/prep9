package coach

import "strings"

// These are reading prompts and possible groupings, never sample answers.
// Many packs say only "chart" or "diagram". Check a distinctive piece of
// the visible question as well as the ID before suggesting specific groups.
type chartPlan struct {
	topic                         Topic
	match, overall, first, second string
}

func chartFor(id, question string) (chartPlan, bool) {
	chart, ok := charts[id]
	if !ok || !strings.Contains(strings.Join(strings.Fields(strings.ToLower(question)), " "), chart.match) {
		return chartPlan{}, false
	}
	return chart, true
}

var charts = map[string]chartPlan{
	"cam11-t1": {Pie, "percentage of water used",
		"概括各地区用水最多的用途有何不同",
		"农业用水占比最高的地区", "其余地区的工业和生活用水"},
	"cam11-t2": {Pie, "proportions of british students",
		"找出占比最高的语言和最明显的变化",
		"说西班牙语和只说英语的学生比例", "其他语言的比例如何变化"},
	"cam11-t3": {Line, "carbon dioxide",
		"哪几个国家总体上升，哪几个总体下降？",
		"意大利和葡萄牙的上升幅度", "英国和瑞典的变化，注意瑞典的转折"},
	"cam11-t4": {Mixed, "ashdown museum",
		"翻新后，参观人数和满意度各有何变化？",
		"翻新前后的参观人数", "满意和不满意的游客占比"},

	"cam12-t1": {Bar, "australian men and women",
		"多数年龄组中谁更常运动？哪一组例外？",
		"先比年轻组，留意男女排序", "再比年长组，留意差距是否缩小"},
	"cam12-t2": {Map, "islip",
		"概括道路布局和镇中心用途将怎样变化",
		"主路和交通设施的规划", "商店、住房和公共设施的位置变化"},
	"cam12-t3": {Bar, "fast food restaurants",
		"哪两种就餐频率最常见？排序有变化吗？",
		"每周一次与每月一两次的比例", "就餐更频繁和更少的几组"},
	"cam12-t4": {Process, "geothermal energy",
		"从冷水到发电，中间经历了哪些主要阶段？",
		"水如何进入地下并被加热", "蒸汽如何带动设备发电"},

	"cam13-t1": {Map, "road access to a city hospital",
		"概括去医院的交通和停车安排有何变化",
		"医院附近的道路和公交设施", "员工和公众停车地点的变化"},
	"cam13-t2": {Bar, "owned and rented accommodation",
		"概括两种住房方式的占比如何反转",
		"从起点写到两类住户占比相同的年份", "比较此后的差距，留意最后一年的变化"},
	"cam13-t3": {Bar, "production and consumption of electricity",
		"哪些国家占据前两位？发电和用电通常谁高？",
		"发电量和用电量最大的两个国家", "其余国家的差距及次序相反的国家"},
	"cam13-t4": {Map, "sports centre",
		"概括体育中心的规模和设施将怎样变化",
		"以泳池为参照，对照原有设施的位置", "两侧计划扩建的区域和新用途"},

	"cam14-t1": {Pie, "three types of nutrients",
		"不同营养成分主要来自哪一餐？",
		"午餐和晚餐的钠与饱和脂肪占比", "添加糖的分布和早餐的特点"},
	"cam14-t2": {Mixed, "exports in various categories",
		"总额最高和增幅最大的是同一种产品吗？",
		"出口额最高的两类产品", "其余产品的出口额和增减幅度"},
	"cam14-t3": {Process, "hydroelectric power station",
		"概括白天发电和夜间抽水的关系",
		"白天的水流方向和发电过程", "夜间的水流方向和设备作用"},
	"cam14-t4": {Map, "public park",
		"概括公园布局和主要功能的变化",
		"从入口走到中央，对比中央区域的用途", "沿四周看保留、移动和新增的设施"},

	"cam15-t1": {Bar, "coffee and tea",
		"哪种消费习惯最普遍？哪座城市例外？",
		"去咖啡馆的比例和排序不同的城市", "购买速溶和新鲜咖啡的比例"},
	"cam15-t2": {Line, "caribbean island",
		"概括游客总数的走势和两类游客的变化",
		"游客总数的走势和停滞期", "住在岛上和住在游轮上的游客人数"},
	"cam15-t3": {Process, "instant noodles",
		"从面粉到成品，整个过程能分成哪几步？",
		"从面粉的储存写到面条成形", "按顺序写烹制、干燥和包装"},
	"cam15-t4": {Mixed, "anthropology graduates",
		"概括最常见的去向和高薪群体的分布",
		"按占比对照毕业去向", "比较工作五年后各部门的收入分布"},

	"cam16-t1": {Line, "ownership of electrical appliances",
		"电器普及率和每周家务时长的变化方向相同吗？",
		"三种电器在家庭中的普及程度", "每周家务时长的变化，注意单位"},
	"cam16-t2": {Process, "sugar cane",
		"从种植到制成糖，概括几个主要阶段",
		"从种植、收割写到压榨出汁", "从净化蔗汁写到得到成品糖"},
	"cam16-t3": {Map, "site of an airport",
		"概括改建后机场的规模和通行方式",
		"值机、安检和到达区域的变化", "登机口数量和前往登机口的方式"},
	"cam16-t4": {Process, "recycling plastic bottles",
		"概括废瓶如何经过处理变成新产品",
		"从回收和分拣写到清洗碎片", "如何制成原料和新产品"},

	"cam17-t1": {Map, "norbiton",
		"概括工业区未来的用途和交通变化",
		"从环岛出发，说明道路和过河路线", "按区域介绍住房和配套设施"},
	"cam17-t2": {Mixed, "police budget",
		"预算主要来自哪里？哪类开支占比最大？",
		"资金来源与预算总额的变化", "各类支出的占比"},
	"cam17-t3": {Bar, "spent their weekly income",
		"概括家庭开支重心如何变化",
		"占比下降的支出", "占比上升的支出和变化较小的项目"},
	"cam17-t4": {Line, "new shops",
		"比较开店和关店的总体走势及最明显的低谷",
		"两条线的起点和早期波动", "从明显低谷写到期末，比较恢复情况"},

	"cam18-t1": {Line, "four asian countries",
		"四国城市人口占比有什么共同趋势？预测有何差异？",
		"马来西亚和印度尼西亚的走势及预测", "菲律宾和泰国的转折和预测"},
	"cam18-t2": {Bar, "annual income",
		"哪些收入组的家庭数变动最大，哪些较稳定？",
		"两个较低收入组的家庭数", "其余收入组，留意最高收入组"},
	"cam18-t3": {Map, "floor plan of a public library",
		"概括图书馆的空间用途和自助服务有何变化",
		"从入口开始，对照前部设施和中央空间", "对照后部房间的位置和用途"},
	"cam18-t4": {Line, "three metals",
		"看价格变化率，哪几个月有共同的转折？",
		"上半年变化率的起点与低谷", "下半年的平稳阶段和年末表现"},

	"cam19-t1": {Line, "social centre in melbourne",
		"哪项活动始终最热门？哪些活动变化最大？",
		"参加人数相对稳定的活动", "增长和减少最明显的活动"},
	"cam19-t2": {Map, "a harbour",
		"概括港口的船运和休闲设施有何变化",
		"码头、船只停靠区和渡轮设施", "岸上的道路、停车和休闲设施"},
	"cam19-t3": {Process, "biofuel called ethanol",
		"概括从植物到燃料的过程，以及如何形成循环",
		"从植物生长写到提取并加工纤维素", "从制成燃料写到碳如何回到循环中"},
	"cam19-t4": {Mixed, "dance classes",
		"最常见的上课地点和两个年龄组偏爱的舞种是什么？",
		"按占比比较上课地点", "分舞种比较两个年龄组的人数"},

	"cam20-t1": {Table, "population of new york city",
		"纽约市人口和曼哈顿所占比例的变化方向相同吗？",
		"先写纽约市总人口，再看曼哈顿人口数", "比较曼哈顿与其他四区所占的比例"},
	"cam20-t2": {Map, "site of a farm",
		"农场保留了什么用途，又增加了哪些新功能？",
		"保留或调整的农业用地", "新增的游客设施和通行路线"},
	"cam20-t3": {Mixed, "little chalfont",
		"概括会员构成、借阅类别和借阅量走势的主要特点",
		"对照会员年龄分布和借阅类别", "描述历年借阅总量的变化"},
	"cam20-t4": {Process, "fabric is manufactured from bamboo",
		"从竹子到布料，提取纤维前后有哪些主要阶段？",
		"从采收竹子写到提取和处理纤维", "从纺线写到织布和成衣"},

	"cam21-t1": {Line, "jobs in four sectors",
		"比较四个行业的总体走势，留意中途的高点",
		"比较起点和终点，挑出总体上升的行业", "比较其余行业，补充中途的转折"},
	"cam21-t2": {Map, "college café",
		"概括咖啡馆的空间布局发生了什么变化",
		"出入口、柜台和服务设施", "座位的位置和空间利用"},
	"cam21-t3": {Process, "rain-shadow desert",
		"气流经过山峰前后，降水情况有何不同？",
		"沿迎风坡写空气上升和降水", "沿背风坡写空气下沉和干燥过程"},
	"cam21-t4": {Mixed, "survey of library users",
		"哪类读者最多？各组满意度有什么共同点或差异？",
		"各类用户在总人数中的占比", "用表格对照各组的满意度"},
}
