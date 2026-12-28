package coach

// Only examples with a separate overview and two detail paragraphs are
// included. These are our summaries. They stay outside model requests.
type ExamplePlan struct {
	Source string
	URL    string
	Focus  [4]string
}

func exampleFor(topic Topic, library bool) *ExamplePlan {
	const idp = "https://ielts.idp.com/vietnam/about/news-and-articles/article-ielts-writing-task-1-"
	switch {
	case library:
		return &ExamplePlan{
			Source: "剑桥 18 · Test 3 · 第 132 页 · 图书馆平面图",
			Focus:  [4]string{"说明两幅平面图比较的是同一座图书馆", "概括活动空间的变化和中央区域的腾空", "从入口向内，对照前部房间和中央区域", "走到后部，按相同位置比较房间用途"},
		}
	case topic == Table:
		return &ExamplePlan{
			Source: "IDP IELTS · 澳大利亚车辆登记",
			URL:    idp + "table/en-gb",
			Focus:  [4]string{"交代地点、车辆登记数和三个年份", "各类车辆都增加，摩托车增幅最大", "对比数量较多的乘用车和商用车", "再比较摩托车和两类卡车的增幅"},
		}
	case topic == Mixed:
		return &ExamplePlan{
			Source: "IDP IELTS · 澳大利亚人口与居住地区",
			URL:    idp + "mixed-charts/en-gb",
			Focus:  [4]string{"分别介绍饼图的国籍构成和表格的居住地区", "概括占比最大的群体和共同的城乡分布特点", "用饼图比较各国籍群体占全国人口的比例", "用表格比较各群体内部住在城市的比例"},
		}
	}
	return nil
}
