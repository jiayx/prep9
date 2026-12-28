package coach

import (
	"regexp"
	"strings"
)

// These are reusable starts, separate from the lesson for the current
// question. Every example uses invented material, never the learner's essay.
type Opening struct {
	Use     string
	Frame   string
	Example string
}

type Openings struct {
	Tip     string
	Choices [3]Opening
}

// Prefer the closest fit without hiding the other ways to begin.
func (s Openings) prefer(i int) Openings {
	s.Choices[0], s.Choices[i] = s.Choices[i], s.Choices[0]
	return s
}

func (o Outline) Openings(role string, band float64) Openings {
	if o.task == 1 {
		return o.chartOpenings(role)
	}
	return o.essayOpenings(role, Target(band) >= 7)
}

func (o Outline) mentions(words ...string) bool {
	for _, w := range words {
		if strings.Contains(o.question, w) {
			return true
		}
	}
	return false
}

var chartYear = regexp.MustCompile(`\b(?:18|19|20|21)[0-9]{2}\b`)

func (o Outline) datedComparison() bool {
	return len(chartYear.FindAllString(o.question, 2)) == 2 || o.mentions("different years", "over time", "over a period")
}

func (o Outline) plannedMap() bool {
	return o.mentions("proposed", "planned", "plans for", "will ", "future", "next year", "is planned")
}

func (o Outline) pastDates() bool {
	return !o.mentions("now", "today", "present", "since") && o.datedComparison()
}

func (o Outline) alternativeSites() bool {
	return o.mentions("possible sites", "possible locations", "alternative sites")
}

func (o Outline) naturalProcess() bool {
	return o.mentions("life cycle", "lifecycle", "desert", "natural process", "formation of", "is formed", "water cycle")
}

func (o Outline) chartOpenings(role string) Openings {
	switch role {
	case "Introduction":
		return o.chartIntroduction()
	case "Overall":
		return o.overview()
	}
	return o.chartBody(role == "Body 1")
}

func (o Outline) chartIntroduction() Openings {
	switch o.Topic {
	case Line:
		set := Openings{"先写指标和时间范围。描述的是变化本身，具体升降留到概述。", [3]Opening{
			{"一项指标随时间变化", "The line graph shows how [指标] changed between [起始年份] and [结束年份].", "The line graph shows how bus use changed between 2010 and 2020."},
			{"比较几条线", "The line graph compares [指标] across [组别] from [起始年份] to [结束年份].", "The line graph compares bus use across three cities from 2010 to 2020."},
			{"有实际数据和预测", "The graph shows past and projected changes in [指标] over [时间段].", "The graph shows past and projected changes in bus use over a 40-year period."},
		}}
		if o.mentions("project", "forecast", "predict", "estimates for") {
			return set.prefer(2)
		}
		if o.mentions("the charts", "two graphs", "two line") {
			return pairedCharts()
		}
		if !o.datedComparison() && chartYear.MatchString(o.question) {
			set.Choices[0] = Opening{"同一年内的变化", "The line graph shows [指标] for [对象] during [年份].", "The line graph shows monthly price changes for three fuels during 2020."}
		} else if o.mentions("sectors", "countries", "cities", "groups", "regions") {
			return set.prefer(1)
		}
		return set
	case Bar:
		set := Openings{"先找柱子代表的对象，再看纵轴是数量、比例还是金额。", [3]Opening{
			{"比较几组数据", "The bar chart compares [指标] across [组别] in [年份].", "The bar chart compares average rents across five cities in 2020."},
			{"比较人群比例", "The chart shows what percentage of [人群] [做了什么] in [年份].", "The chart shows what percentage of workers cycled to work in 2020."},
			{"比较不同年份", "The bar chart shows how [指标] changed from [起点] to [终点].", "The bar chart shows how average rents changed from 2000 to 2020."},
		}}
		if o.mentions("percentage", "proportion", "per cent") {
			return set.prefer(1)
		}
		if o.datedComparison() {
			return set.prefer(2)
		}
		return set
	case Pie:
		set := Openings{"先弄清百分比占的是什么。单张图用 shows，多张图用 show。", [3]Opening{
			{"一张图看构成", "The pie chart shows how [整体] is divided among [类别].", "The pie chart shows how a school’s budget is divided among five departments."},
			{"同一指标比较不同地区", "The pie charts compare the shares of [整体] used for [不同用途] in [地区].", "The pie charts compare the shares of energy used for different purposes in three towns."},
			{"比较两个年份", "The charts show the breakdown of [整体] by [分类方式] in [年份一] and [年份二].", "The charts show the breakdown of household spending by category in 2010 and 2020."},
		}}
		if o.mentions("regions", "countries", "areas of the world") {
			return set.prefer(1)
		}
		if o.datedComparison() {
			return set.prefer(2)
		}
		if o.mentions("charts") {
			set.Choices[0] = Opening{"多张图看构成", "The charts compare how [整体] is divided among [类别].", "The charts compare how time is divided among different activities."}
		}
		return set
	case Table:
		set := Openings{"把表头连成一句话。先写统计什么，再补对象、时间或地点。", [3]Opening{
			{"横向比较", "The table compares [指标] in [不同对象或地区].", "The table compares average class sizes in four countries."},
			{"统计数量", "The table shows how many [对象] [动作] in [时间或地点].", "The table shows how many students joined each course in 2020."},
			{"多张表分工", "The first table shows [整体指标], while the other tables give details of [细分指标].", "The first table shows total enrolment, while the other tables give details of each course."},
		}}
		if o.mentions("other tables", "third tables", "first table") {
			return set.prefer(2)
		}
		if o.mentions("how many", "number of") {
			return set.prefer(1)
		}
		return set
	case Mixed:
		if o.mentions("table") && o.mentions("the charts show", "pie charts") {
			set := pairedCharts()
			set.Choices[0] = Opening{"表格和多张图", "The table shows [指标一], while the charts compare [指标二].", "The table shows total enrolment, while the charts compare the subjects chosen by students."}
			return set
		}
		if o.mentions("charts below", "three charts") {
			return pairedCharts().prefer(1)
		}
		return pairedCharts()
	case Map:
		set := Openings{"说清同一地点在什么时候、或在哪两种方案下进行比较。", [3]Opening{
			{"比较过去和现在", "The maps show how [地点] has changed since [过去的时间].", "The maps show how a village has changed since 1990."},
			{"介绍未来规划", "The plans compare the current layout of [地点] with the proposed layout.", "The plans compare the current layout of a station with the proposed layout."},
			{"两个过去的时间点", "The maps show [地点] as it was in [年份一] and [年份二].", "The maps show a town centre as it was in 1990 and 2010."},
		}}
		if o.plannedMap() {
			return set.prefer(1)
		}
		if o.alternativeSites() {
			set.Choices[0] = Opening{"对比选址", "The map shows two possible sites for [设施] in [地点].", "The map shows two possible sites for a new school in a town."}
		} else if o.mentions("before", "ago") {
			set.Choices[0] = Opening{"改造前后", "The plans show [地点] before and after [改造].", "The plans show a sports hall before and after its renovation."}
		} else if o.pastDates() {
			return set.prefer(2)
		}
		return set
	case Process:
		set := Openings{"先交代整张图在讲什么。加工过程看原料和产物，自然过程看发生了什么。", [3]Opening{
			{"制造产品", "The diagram shows how [成品] is made from [原料].", "The diagram shows how paper is made from wood."},
			{"分阶段处理", "The diagram illustrates the stages involved in [名词或动名词短语].", "The diagram illustrates the stages involved in recycling glass."},
			{"自然过程", "The diagram shows how [自然现象或事物] forms.", "The diagram shows how a waterfall forms."},
		}}
		switch {
		case o.mentions("life cycle", "lifecycle"):
			set.Choices[0] = Opening{"生命周期", "The diagram illustrates the life cycle of [生物].", "The diagram illustrates the life cycle of a butterfly."}
		case o.mentions("desert", "natural process", "formation of", "is formed", "water cycle"):
			return set.prefer(2)
		case o.mentions("recycl", "reus", "treat", "processed"):
			return set.prefer(1)
		case o.mentions("used to produce", "used to generate", "geothermal"):
			set.Choices[0] = Opening{"资源利用", "The diagram shows how [资源] is used to produce [产品].", "The diagram shows how solar energy is used to produce electricity."}
		case o.mentions("station", "machine", "how it works", "electricity"):
			set.Choices[0] = Opening{"装置原理", "The diagram explains how [设备] works.", "The diagram explains how a wind turbine works."}
		}
		return set
	default:
		return Openings{"用图表作主语，接上统计的内容。题目没给的时间和地点可以省略。", [3]Opening{
			{"介绍主题", "The [图表] gives information about [主题] in [范围].", "The chart gives information about travel habits in a small town."},
			{"比较对象", "The [图表] compares [指标] across [组别].", "The chart compares weekly spending across three age groups."},
			{"描述时间变化", "The [图表] shows how [指标] changed over [时间段].", "The graph shows how rail travel changed over ten years."},
		}}
	}
}

func pairedCharts() Openings {
	return Openings{"先说每张图统计什么。单位不同也可以并列介绍，别直接比较数值。", [3]Opening{
		{"两张图各说一件事", "The [图一] shows [指标一], while the [图二] shows [指标二].", "The chart shows total sales, while the table shows sales by region."},
		{"两三张图主题相同", "The charts give information about [共同主题], including [方面一] and [方面二].", "The charts give information about rail travel, including passenger numbers and ticket prices."},
		{"分成两句介绍", "The first [图表] compares [对象]. The second gives details of [指标].", "The first chart compares three travel routes. The second gives details of journey times."},
	}}
}
