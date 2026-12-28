package coach

func (o Outline) overview() Openings {
	switch o.Topic {
	case Map:
		set := Openings{"从整张图看用途或布局最大的变化。具体方位留给正文。", [3]Opening{
			{"已经发生的变化", "Overall, [地点] has become [整体特点].", "Overall, the village has become more residential."},
			{"规划中的变化", "Overall, the proposed changes will make [地点] [新特点].", "Overall, the proposed changes will make the centre more accessible to pedestrians."},
			{"比较新旧布局", "The most noticeable change was the addition of [新增设施].", "The most noticeable change was the addition of a public garden."},
		}}
		if o.plannedMap() {
			return set.prefer(1)
		}
		if o.alternativeSites() {
			set.Choices[0] = Opening{"两种选址", "Overall, one site is [位置一], while the other is [位置二].", "Overall, one site is in the town centre, while the other is on the outskirts."}
		} else if o.pastDates() {
			return set.prefer(2)
		}
		return set
	case Process:
		set := Openings{"线性流程交代起点和终点。循环图说明哪一步回到开头。", [3]Opening{
			{"从起点到终点", "Overall, the process begins with [起点] and ends with [终点].", "Overall, the process begins with the collection of waste paper and ends with the production of new sheets."},
			{"分成几个阶段", "Overall, there are [数量] main stages, from [最初阶段] to [最后阶段].", "Overall, there are three main stages, from sorting the glass to making new bottles."},
			{"循环过程", "Overall, the cycle repeats when [重新开始的条件].", "Overall, the cycle repeats when adult butterflies lay eggs."},
		}}
		if o.mentions("life cycle", "lifecycle", "water cycle", "cyclical", "biofuel called ethanol") {
			return set.prefer(2)
		}
		return set
	case Pie:
		return Openings{"先说谁占比最大，再看各图是否都这样。不到一半时别写 a majority。", [3]Opening{
			{"主要构成", "Overall, [类别] accounted for the largest share of [整体].", "Overall, rent accounted for the largest share of household spending."},
			{"各组情况不同", "Overall, [甲类] was the largest category in [甲组], while [乙类] led in [乙组].", "Overall, food was the largest category in rural areas, while housing led in cities."},
			{"比较两个时期", "The most noticeable change was a rise in the share of [类别].", "The most noticeable change was a rise in the share of spending on transport."},
		}}
	case Mixed:
		return Openings{"每张图先找一个值得概括的特点。两项指标关系不明确时可以分两句写。", [3]Opening{
			{"各图一个发现", "Overall, [第一张图的主要特点]. [另一张图的主要特点].", "Overall, bus use rose. Students made up the largest group of passengers."},
			{"共同方向", "Overall, both [指标一] and [指标二] increased over [时期].", "Overall, both passenger numbers and ticket revenue increased over the decade."},
			{"方向不同", "Overall, [指标一] rose, whereas [指标二] fell.", "Overall, ticket sales rose, whereas the average fare fell."},
		}}
	}
	set := Openings{"先概括最突出的差别或趋势。起止值和具体年份可以留给正文。", [3]Opening{
		{"比较高低", "Overall, [对象一] had the highest [指标], while [对象二] had the lowest.", "Overall, the north had the highest rents, while the south had the lowest."},
		{"比较走势", "Overall, [指标一] rose, while [指标二] fell.", "Overall, rail travel rose, while car use fell."},
		{"共同趋势和例外", "Overall, [指标] increased in all [组别] except [例外].", "Overall, sales increased in all regions except the south."},
	}}
	if o.Topic == Line || o.datedComparison() {
		set = set.prefer(1)
		set.Choices[1] = Opening{"同向变化", "Overall, [两项指标] both rose, but [变化更大的指标] grew faster.", "Overall, bus and rail use both rose, but rail use grew faster."}
		set.Tip = "同向时比幅度，反向时比方向。描述预测时可以用 is expected to。"
	}
	return set
}

func (o Outline) chartBody(first bool) Openings {
	switch o.Topic {
	case Map:
		if first {
			return Openings{"先选一个参照物，再交代它附近的设施。按入口、道路或地标开始都可以。", [3]Opening{
				{"从入口开始", "At the entrance to [地点], there is [设施].", "At the entrance to the park, there is a small café."},
				{"按方位定位", "To the [方向] of [地标] is [设施].", "To the east of the bridge is a car park."},
				{"从原有布局开始", "In [年份], [设施] was located [位置].", "In 2005, the ticket office was located beside the main gate."},
			}}
		}
		set := Openings{"先让读者知道你转到了哪个区域，再写那里发生了什么。", [3]Opening{
			{"换到另一区域", "In the [方位] part of [地点], [原设施] was replaced by [新设施].", "In the northern part of the park, a playground was replaced by a pond."},
			{"转到规划中的设施", "Elsewhere, [原设施] will be converted into [新用途].", "Elsewhere, the warehouse will be converted into a sports hall."},
			{"转到未变之处", "By contrast, [设施] remained in the same place.", "By contrast, the main gate remained in the same place."},
		}}
		if o.plannedMap() {
			return set.prefer(1)
		}
		return set
	case Process:
		if first {
			set := Openings{"先找箭头起点。材料被加工时用被动，描述自然变化时常用主动。", [3]Opening{
				{"材料被处理", "First, [原料] is [过去分词].", "First, the clay is collected."},
				{"从一个动作开始", "The first stage involves [动名词短语].", "The first stage involves sorting the bottles by colour."},
				{"自然发生的动作", "The process begins when [主语和动作].", "The process begins when warm air rises over the hills."},
			}}
			if o.naturalProcess() {
				return set.prefer(2)
			}
			return set
		}
		set := Openings{"接住上一段最后的产物或状态，再写下一个动作。", [3]Opening{
			{"前一步已经完成", "Once [上一步完成], [对象] is [下一步处理].", "Once the paper has dried, it is cut into sheets."},
			{"用产物承接", "The [上一步的产物] is then [动作].", "The filtered water is then stored in a tank."},
			{"自然过程继续", "As [上一阶段的变化], [新的变化].", "As the air descends, it becomes warmer and drier."},
		}}
		if o.naturalProcess() {
			return set.prefer(2)
		}
		return set
	case Pie:
		if first {
			return Openings{"先用数字支持概述。说清楚百分比占什么，再做比较。", [3]Opening{
				{"先写占比", "[类别] accounted for [比例] of [整体].", "Rent accounted for 35% of household spending."},
				{"先写最大项", "The largest share of [整体] went to [类别], at [比例].", "The largest share of the budget went to salaries, at 45%."},
				{"并列两项", "Together, [甲] and [乙] made up [比例] of [整体].", "Together, food and rent made up 60% of total spending."},
			}}
		}
		return Openings{"转到其余类别或另一张饼图。35% 和 20% 相差 15 个百分点。", [3]Opening{
			{"转到另一类", "Turning to [类别], its share was [比例] in [组别].", "Turning to transport, its share was 15% in the second year."},
			{"比较比例差", "The share of [甲] was [差值] percentage points higher than that of [乙].", "The share of rent was 15 percentage points higher than that of food."},
			{"转到另一组", "In [另一组], by contrast, [类别] accounted for [比例] of [整体].", "In rural areas, by contrast, food accounted for 40% of spending."},
		}}
	case Mixed:
		if first {
			return Openings{"先说在看哪张图，用一个关键数字支持概述。", [3]Opening{
				{"先写第一张图", "Looking first at [指标], [具体发现].", "Looking first at ticket sales, the total rose to two million."},
				{"先写表格", "The table shows that [具体比较].", "The table shows that sales in May were twice those in April."},
				{"先写构成", "[类别] made up [比例] of [整体].", "Students made up 40% of all passengers."},
			}}
		}
		return Openings{"换图时说出新指标和单位。两张图没有明确因果关系时，不用 therefore。", [3]Opening{
			{"转换指标", "Turning to [另一指标], [具体数据].", "Turning to ticket prices, the average fare was £2."},
			{"引入表格", "According to the table, [比较或变化].", "According to the table, weekend fares were lower than weekday fares."},
			{"明确是哪张图", "The [另一张图] shows that [主要细节].", "The bar chart shows that most passengers travelled in the morning."},
		}}
	}
	if first {
		if o.Topic == Line || o.datedComparison() {
			return Openings{"从起点或第一组走势写起。to 后面接终值，by 后面接变化量。", [3]Opening{
				{"起点和终点", "[指标] rose from [起点] to [终点].", "The number of passengers rose from 200 to 350."},
				{"先交代起点", "In [年份], the figure for [对象] stood at [数值].", "In 2010, the figure for bus travel stood at 30%."},
				{"先写变化幅度", "Between [年份一] and [年份二], [指标] fell by [变化量].", "Between 2010 and 2020, the number of journeys fell by 500."},
			}}
		}
		return Openings{"从第一组可直接比较的数字写起，记得带上单位。", [3]Opening{
			{"直接比较", "The figure for [甲] was [数值], compared with [数值] for [乙].", "The figure for London was 50%, compared with 35% for York."},
			{"先写某一组", "Among [人群], [指标] stood at [数值].", "Among teenagers, the employment rate stood at 20%."},
			{"先写排名", "[甲] had the highest [指标], at [数值].", "The north had the highest weekly rent, at £150."},
		}}
	}
	set := Openings{"先判断新的一组与上一组是什么关系。换对象、讲相似和讲反差各有不同的开头。", [3]Opening{
		{"换一组数据", "Turning to [新对象], the figure was [数值].", "Turning to rail travel, the figure was 45%."},
		{"与上段相似", "A similar pattern can be seen in [另一组].", "A similar pattern can be seen in the younger age group."},
		{"与上段相反", "By contrast, [另一组的不同表现].", "By contrast, only 12% of older residents travelled by bus."},
	}}
	if o.Topic == Line || o.datedComparison() {
		set.Choices[0] = Opening{"换一条线或一组数据", "The figure for [另一组] [变化] over the same period.", "The figure for bus travel fell over the same period."}
		set.Choices[1] = Opening{"沿时间继续", "Over the next [时长], [指标] [变化].", "Over the next five years, rail use rose to 60%."}
		set.Tip = "按时间分段就接着写下一阶段。按对象分段就交代另一组的走势。"
	}
	return set
}
