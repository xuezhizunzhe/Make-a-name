// Package seed 写入种子数据。
// 结构数据（档位/模板/全局参数）首次建库写入；内容数据（题库/名字/谐音/用字）增量补齐。
// 正式内容后续通过离线造库脚本 / DBeaver 持续丰富，不改代码。
package seed

import (
	"makeaname/model"
	"makeaname/store"

	"gorm.io/gorm"
)

// Run 写入/补齐种子数据。
func Run(s *store.Store) error {
	db := s.DB()
	if err := seedStructural(db); err != nil {
		return err
	}
	return ensureContent(db)
}

// seedStructural 档位/解读模板/全局参数：仅首次建库写入。
func seedStructural(db *gorm.DB) error {
	var n int64
	db.Model(&model.Tier{}).Count(&n)
	if n > 0 {
		return nil
	}

	// 阈值为"契合百分比"（0-100，归一化后不受题量影响）
	tiers := []model.Tier{
		{Label: "天作之合·神仙眷侣", Emoji: "💍", MinScore: 75, MaxScore: 9999, JudgeText: "教科书级的般配", ElegantRatio: 90, SsrBonus: 10, SortOrder: 1},
		{Label: "佳偶天成", Emoji: "✨", MinScore: 52, MaxScore: 74, JudgeText: "互补又合拍", ElegantRatio: 70, SsrBonus: 8, SortOrder: 2},
		{Label: "欢喜冤家", Emoji: "😅", MinScore: 30, MaxScore: 51, JudgeText: "天天斗嘴但分不开", ElegantRatio: 35, SsrBonus: 6, SortOrder: 3},
		{Label: "大型车祸现场", Emoji: "🚗", MinScore: -9999, MaxScore: 29, JudgeText: "建议你俩各回各家", ElegantRatio: 10, SsrBonus: 3, SortOrder: 4},
	}
	if err := db.Create(&tiers).Error; err != nil {
		return err
	}
	tBest, tGood, tFun, tCrash := tiers[0].ID, tiers[1].ID, tiers[2].ID, tiers[3].ID

	templates := []model.InterpretTemplate{
		{TierID: tBest, Style: 1, Enabled: true, Template: "你俩皆是温润有诗意的人，灵魂同频。孩子承二位之雅——名「{child_name}」，清如辞赋，温润有节。SSR 级好名，建议直接收藏。"},
		{TierID: tBest, Style: 2, Enabled: true, Template: "你俩契合拉满，奈何孩子随了你们的脑回路——叫「{child_name}」，主打一个快乐第一。"},
		{TierID: tGood, Style: 1, Enabled: true, Template: "你俩互补又合拍，孩子取二人之长，名「{child_name}」，听着就有福气。"},
		{TierID: tGood, Style: 2, Enabled: true, Template: "般配是般配，就是这孩子的名字「{child_name}」有点放飞，随谁呢这是？"},
		{TierID: tFun, Style: 1, Enabled: true, Template: "你俩天天斗嘴但分不开，吵归吵，孩子倒是个乖的——「{child_name}」。"},
		{TierID: tFun, Style: 2, Enabled: true, Template: "欢喜冤家一对，孩子继承了你们的活宝基因，叫「{child_name}」，全家都是快乐源泉。"},
		{TierID: tCrash, Style: 1, Enabled: true, Template: "八字不合归不合，没想到老天赏脸，孩子竟得了个好名「{child_name}」，寒门也出贵子。"},
		{TierID: tCrash, Style: 2, Enabled: true, Template: "{name_a} 和 {name_b}，你俩名字都挺周正，奈何纯纯塑料情。孩子已经看淡了一切——叫「{child_name}」。爱咋咋地。😅"},
	}
	if err := db.Create(&templates).Error; err != nil {
		return err
	}

	configs := []model.SysConfig{
		{K: "fallback_elegant_name", V: "知许", Note: "极端兜底名（无任何可抽时）"},
		{K: "version", V: "seed-v3", Note: "种子数据版本"},
	}
	return db.Create(&configs).Error
}

// ensureContent 增量补齐内容池：已存在的跳过、缺失的插入。
func ensureContent(db *gorm.DB) error {
	for _, c := range charScores() {
		var existing model.CharScore
		if err := db.Where(model.CharScore{Ch: c.Ch}).Attrs(model.CharScore{Score: c.Score}).
			FirstOrCreate(&existing).Error; err != nil {
			return err
		}
	}
	for _, n := range elegantNames() {
		var existing model.NameElegant
		if err := db.Where(model.NameElegant{GivenName: n.GivenName}).Attrs(n).
			FirstOrCreate(&existing).Error; err != nil {
			return err
		}
	}
	for _, n := range funnyNames() {
		var existing model.NameFunny
		if err := db.Where(model.NameFunny{FullName: n.FullName}).Attrs(n).
			FirstOrCreate(&existing).Error; err != nil {
			return err
		}
	}
	// 题库（按题干判重，缺失才连同选项一起插入）
	for _, q := range questionBank() {
		var existing model.Question
		err := db.Where("content = ?", q.Content).First(&existing).Error
		if err == gorm.ErrRecordNotFound {
			if err := db.Create(&q).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
	}
	return nil
}

func charScores() []model.CharScore {
	pos := []string{"清", "辞", "知", "温", "言", "念", "慈", "亦", "菲", "珩", "星", "和", "煦", "昭", "晏", "序", "晚", "栖", "宴", "恪", "南", "屿", "舟", "衿", "渠", "卿", "乔", "初", "宁", "禾", "宛"}
	neg := []string{"铁", "柱", "妞", "二", "狗", "蛋", "招", "娣", "栓", "翠", "毛", "丫", "富", "贵", "胖", "壮", "傻"}
	var out []model.CharScore
	seen := map[string]bool{}
	for _, c := range pos {
		if len([]rune(c)) != 1 || seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, model.CharScore{Ch: c, Score: 2})
	}
	for _, c := range neg {
		if seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, model.CharScore{Ch: c, Score: -3})
	}
	return out
}

func elegantNames() []model.NameElegant {
	ssr := []string{"清辞", "亦珩", "栖迟", "宴辞", "知遇", "南乔"}
	normal := []string{
		"知许", "温言", "念慈", "序白", "星阑", "和煦", "亭月", "昭明", "清晏", "向晚",
		"宴礼", "温恪", "知南", "辞舟", "衿言", "问渠", "慎之", "长卿", "初屿", "宁川",
		"禾宁", "宛清", "南絮", "屿安", "言之",
	}
	var out []model.NameElegant
	for _, g := range ssr {
		if len([]rune(g)) < 2 {
			continue
		}
		out = append(out, model.NameElegant{GivenName: g, Rarity: 2, Weight: 4, Enabled: true})
	}
	for _, g := range normal {
		if len([]rune(g)) < 2 {
			continue
		}
		out = append(out, model.NameElegant{GivenName: g, Rarity: 1, Weight: 10, Enabled: true})
	}
	return out
}

func funnyNames() []model.NameFunny {
	groups := map[string][]string{
		"吴": {"吴所谓", "吴语伦比", "吴中生有", "吴恶不作", "吴理取闹"},
		"王": {"王者归来", "王老吉", "王富贵", "王喜蛋"},
		"李": {"李想", "李所当然", "李直气壮"},
		"张": {"张灯结彩", "张果老"},
		"刘": {"刘连忘返", "刘芳百世", "刘光溢彩"},
		"陈": {"陈鱼落雁", "陈默", "陈思"},
		"杨": {"杨光", "杨帆"},
		"赵": {"赵财进宝", "赵日天"},
		"黄": {"黄金万两", "黄药师"},
		"周": {"周到", "周末愉快"},
		"徐": {"徐徐图之", "徐风"},
		"孙": {"孙悟空", "孙红雷"},
		"胡": {"胡说八道", "胡思乱想", "胡图图"},
		"朱": {"朱古力", "朱穆朗玛", "朱一旦"},
		"高": {"高富帅", "高光时刻"},
		"林": {"林深见鹿", "林夕"},
		"何": {"何弃疗", "何方神圣"},
		"郭": {"郭嘉栋梁", "郭德纲"},
		"罗": {"罗盘", "罗织成网"},
		"梁": {"梁山伯", "梁上君子"},
		"宋": {"宋江", "宋词"},
		"郑": {"郑经", "郑能量", "郑大光明"},
		"韩": {"韩信", "韩梅梅"},
		"唐": {"唐僧", "唐伯虎"},
		"冯": {"冯巩", "冯凶化吉"},
		"于": {"于是乎", "鱼跃龙门"},
		"董": {"董事长", "董永"},
		"程": {"程序锦绣", "程功"},
		"曹": {"曹操"},
		"邓": {"邓紫棋"},
		"许": {"许仙", "许愿成真"},
		"彭": {"彭于晏", "彭湃"},
		"吕": {"吕布"},
		"范": {"范统", "范二"},
		"马": {"马到成功", "马里奥"},
		"白": {"白富美", "白给"},
		"钱": {"钱多多", "钱途无量"},
		"江": {"江山如画"},
		"史": {"史诗"},
		"沈": {"沈默", "沈鱼落雁"},
		"苏": {"苏轼", "苏醒"},
	}
	var out []model.NameFunny
	for surname, names := range groups {
		for _, full := range names {
			out = append(out, model.NameFunny{
				Surname: surname, FullName: full, SafetyLevel: 1, Weight: 10, Enabled: true,
			})
		}
	}
	return out
}

// questionBank 题库总池（15 题，运行时随机抽 5）。Category：1=自己 2=对方 3=关系。
func questionBank() []model.Question {
	opt := func(c string, m, p, f int) model.QuestionOption {
		return model.QuestionOption{Content: c, ScoreMatch: m, ScorePoetic: p, ScoreFunny: f, Enabled: true}
	}
	return []model.Question{
		{Category: 2, Content: "第一次对 TA 动心，是因为？", IsBasic: true, SortOrder: 1, Enabled: true, Options: []model.QuestionOption{
			opt("谈吐气质，越聊越投缘", 15, 10, 0), opt("颜值，纯纯外貌协会", 8, 0, 0),
			opt("TA 当时正在干一件特别离谱的事", 5, 0, 10), opt("不知道，反正莫名其妙就上头了", 10, 0, 5),
		}},
		{Category: 1, Content: "给孩子取名你最看重？", IsBasic: true, SortOrder: 2, Enabled: true, Options: []model.QuestionOption{
			opt("有文化有出处，最好能写进诗里", 0, 15, 0), opt("好听顺口就行", 0, 8, 0),
			opt("独一无二，绝不撞名", 0, 3, 5), opt("能当梗、好玩最重要", 0, 0, 15),
		}},
		{Category: 3, Content: "你俩相处更像？", IsBasic: true, SortOrder: 3, Enabled: true, Options: []model.QuestionOption{
			opt("灵魂伴侣，一个眼神就懂", 20, 0, 0), opt("互补搭子，你弱我强、我弱你强", 12, 5, 0),
			opt("欢喜冤家，一天不斗嘴浑身难受", 8, 0, 8), opt("塑料情/纯整活，认真你就输了", 2, 0, 15),
		}},
		{Category: 2, Content: "用一种食物形容 TA？", IsBasic: false, SortOrder: 4, Enabled: true, Options: []model.QuestionOption{
			opt("一杯温茶，回甘绵长", 5, 12, 0), opt("一块巧克力，甜到上头", 8, 0, 0),
			opt("一颗跳跳糖，啪啪炸嘴", 0, 0, 8), opt("老干妈拌饭，离了不行又说不上哪好", 10, 0, 10),
		}},
		{Category: 3, Content: "吵架后谁先低头？", IsBasic: false, SortOrder: 5, Enabled: true, Options: []model.QuestionOption{
			opt("不存在吵架，我俩从不红脸", 15, 0, 0), opt("永远是更爱的那个先服软", 10, 5, 0),
			opt("看心情，反正最后都能和好", 8, 0, 0), opt("谁先饿谁先低头", 5, 0, 10),
		}},
		{Category: 3, Content: "周末你俩更可能在干嘛？", IsBasic: false, SortOrder: 6, Enabled: true, Options: []model.QuestionOption{
			opt("一起窝着看一部老电影", 15, 8, 0), opt("各玩各的手机但黏在一起", 10, 0, 0),
			opt("出门探店、到处暴走", 8, 3, 0), opt("大概率在为去哪吃而吵架", 3, 0, 12),
		}},
		{Category: 2, Content: "TA 最让你心动的瞬间？", IsBasic: false, SortOrder: 7, Enabled: true, Options: []model.QuestionOption{
			opt("认真做事时的侧脸", 12, 10, 0), opt("笑起来的样子", 10, 5, 0),
			opt("偷吃被抓包还嘴硬", 6, 0, 10), opt("忘了，反正看哪都顺眼", 12, 0, 4),
		}},
		{Category: 1, Content: "你是个怎样的恋人？", IsBasic: false, SortOrder: 8, Enabled: true, Options: []model.QuestionOption{
			opt("细水长流型，稳", 12, 8, 0), opt("热烈直球型，爱就大声说", 10, 0, 0),
			opt("嘴硬心软型，傲娇", 6, 0, 8), opt("抽象型，全靠对方接梗", 3, 0, 14),
		}},
		{Category: 3, Content: "你俩的爱情更像哪种剧？", IsBasic: false, SortOrder: 9, Enabled: true, Options: []model.QuestionOption{
			opt("细腻文艺片", 6, 14, 0), opt("甜宠偶像剧", 10, 0, 0),
			opt("沙雕喜剧", 8, 0, 12), opt("悬疑剧，下一秒不知道咋样", 3, 0, 12),
		}},
		{Category: 2, Content: "如果 TA 是种动物？", IsBasic: false, SortOrder: 10, Enabled: true, Options: []model.QuestionOption{
			opt("一只优雅的猫", 5, 12, 0), opt("一条黏人的狗狗", 12, 0, 0),
			opt("一只闹腾的猴", 0, 0, 10), opt("一头倔驴", 5, 0, 10),
		}},
		{Category: 1, Content: "你理想中孩子的样子？", IsBasic: false, SortOrder: 11, Enabled: true, Options: []model.QuestionOption{
			opt("知书达理，腹有诗书", 0, 15, 0), opt("健康快乐就好", 10, 5, 0),
			opt("机灵古怪，鬼点子多", 0, 0, 10), opt("长得像我，性格随 TA 最好", 8, 0, 6),
		}},
		{Category: 3, Content: "你俩谁管钱？", IsBasic: false, SortOrder: 12, Enabled: true, Options: []model.QuestionOption{
			opt("一起管，公开透明", 14, 0, 0), opt("谁会管谁管，互相信任", 12, 0, 0),
			opt("我管，TA 乱花", 6, 0, 6), opt("谁有钱谁请客，潇洒", 5, 0, 10),
		}},
		{Category: 2, Content: "TA 的口头禅最可能是？", IsBasic: false, SortOrder: 13, Enabled: true, Options: []model.QuestionOption{
			opt("「都听你的」", 14, 0, 0), opt("「宝宝～」", 10, 0, 0),
			opt("「随便、无所谓」", 5, 0, 8), opt("「你是不是傻」", 4, 0, 12),
		}},
		{Category: 3, Content: "异地一周，你俩会？", IsBasic: false, SortOrder: 14, Enabled: true, Options: []model.QuestionOption{
			opt("每天视频道晚安", 15, 6, 0), opt("想起来才聊两句", 6, 0, 0),
			opt("比赛谁先憋不住找对方", 8, 0, 8), opt("各自快乐，回来再说", 4, 0, 10),
		}},
		{Category: 1, Content: "选个词形容你的爱？", IsBasic: false, SortOrder: 15, Enabled: true, Options: []model.QuestionOption{
			opt("细水长流", 8, 14, 0), opt("轰轰烈烈", 10, 4, 0),
			opt("相爱相杀", 6, 0, 10), opt("这都能算爱？", 2, 0, 14),
		}},
		{Category: 1, Content: "你信奉的恋爱观？", IsBasic: false, SortOrder: 16, Enabled: true, Options: []model.QuestionOption{
			opt("细水长流，陪伴最长情", 14, 10, 0), opt("宁缺毋滥，只等对的人", 10, 6, 0),
			opt("及时行乐，开心就好", 6, 0, 6), opt("谈恋爱不如搞钱/搞抽象", 2, 0, 14),
		}},
		{Category: 3, Content: "约会买单你俩怎么处理？", IsBasic: false, SortOrder: 17, Enabled: true, Options: []model.QuestionOption{
			opt("抢着付，互相宠", 14, 0, 0), opt("AA 清爽，谁都不亏", 10, 0, 0),
			opt("谁提议谁请", 8, 0, 4), opt("用券薅羊毛，省钱才是真爱", 6, 0, 10),
		}},
		{Category: 2, Content: "TA 睡着的样子？", IsBasic: false, SortOrder: 18, Enabled: true, Options: []model.QuestionOption{
			opt("安安静静像个天使", 10, 10, 0), opt("雷打不动睡得香", 10, 0, 0),
			opt("打呼磨牙抢被子三件套", 6, 0, 12), opt("横七竖八占满整张床", 5, 0, 10),
		}},
		{Category: 3, Content: "关于未来，你俩聊到哪了？", IsBasic: false, SortOrder: 19, Enabled: true, Options: []model.QuestionOption{
			opt("已经在认真一起规划了", 16, 6, 0), opt("偶尔聊聊，顺其自然", 10, 0, 0),
			opt("走一步看一步", 6, 0, 0), opt("未来？先把今天的饭点了", 4, 0, 12),
		}},
		{Category: 1, Content: "你的朋友圈画风？", IsBasic: false, SortOrder: 20, Enabled: true, Options: []model.QuestionOption{
			opt("文艺细腻，偶尔写两句诗", 0, 15, 0), opt("记录生活，岁月静好", 8, 6, 0),
			opt("三天可见，神秘", 5, 0, 6), opt("全是抽象梗和表情包", 0, 0, 14),
		}},
		{Category: 2, Content: "TA 穿越回古代会是？", IsBasic: false, SortOrder: 21, Enabled: true, Options: []model.QuestionOption{
			opt("温文尔雅的书生/才女", 8, 14, 0), opt("仗剑走天涯的侠客", 8, 4, 0),
			opt("街头说书的活宝", 4, 0, 12), opt("混吃等死的纨绔", 3, 0, 12),
		}},
		{Category: 3, Content: "突然停电，你俩第一反应？", IsBasic: false, SortOrder: 22, Enabled: true, Options: []model.QuestionOption{
			opt("点上蜡烛聊聊天，挺浪漫", 14, 8, 0), opt("默契地都去找充电宝", 12, 0, 0),
			opt("一个找蜡烛、一个在喊「鬼啊」", 6, 0, 10), opt("各刷各手机直到没电", 4, 0, 8),
		}},
		{Category: 1, Content: "你最大的恋爱缺点？", IsBasic: false, SortOrder: 23, Enabled: true, Options: []model.QuestionOption{
			opt("太黏人，有点缺安全感", 8, 4, 0), opt("嘴硬，不会服软", 6, 0, 6),
			opt("懒，纪念日全靠对方记", 5, 0, 8), opt("没缺点，缺点是太完美", 4, 0, 14),
		}},
		{Category: 2, Content: "TA 记得你的重要日子吗？", IsBasic: false, SortOrder: 24, Enabled: true, Options: []model.QuestionOption{
			opt("全都记得，仪式感拉满", 16, 5, 0), opt("大节日记得，小的会忘", 10, 0, 0),
			opt("得靠我疯狂暗示", 6, 0, 6), opt("记得住才怪，但人是真好", 6, 0, 10),
		}},
		{Category: 3, Content: "一起旅行，你俩是？", IsBasic: false, SortOrder: 25, Enabled: true, Options: []model.QuestionOption{
			opt("攻略做满，配合默契", 14, 4, 0), opt("我规划 TA 跟，分工明确", 12, 0, 0),
			opt("走到哪算哪，随性", 8, 0, 4), opt("大概率在景点门口吵起来", 4, 0, 12),
		}},
		{Category: 2, Content: "你给 TA 起的外号会是？", IsBasic: false, SortOrder: 26, Enabled: true, Options: []model.QuestionOption{
			opt("带「宝/亲爱的」的甜称呼", 12, 0, 0), opt("一个只有你俩懂的怪外号", 10, 0, 6),
			opt("TA 名字的谐音梗", 8, 0, 8), opt("猪猪/笨蛋/二货之类", 6, 0, 10),
		}},
		{Category: 3, Content: "如果你俩组队打游戏？", IsBasic: false, SortOrder: 27, Enabled: true, Options: []model.QuestionOption{
			opt("配合无间，双排上分", 14, 0, 0), opt("一个带一个，互相罩着", 12, 0, 0),
			opt("边打边吵但还挺香", 8, 0, 8), opt("互坑互骂，友尽现场", 3, 0, 14),
		}},
		{Category: 1, Content: "你表达爱的方式？", IsBasic: false, SortOrder: 28, Enabled: true, Options: []model.QuestionOption{
			opt("写下来，情书/小作文", 8, 14, 0), opt("直接说出口，大方", 12, 0, 0),
			opt("行动派，默默做事", 12, 4, 0), opt("发疯文学/夺命连环 call", 6, 0, 12),
		}},
		{Category: 3, Content: "TA 吃醋时会？", IsBasic: false, SortOrder: 29, Enabled: true, Options: []model.QuestionOption{
			opt("直接说，沟通到位", 14, 0, 0), opt("假装没事但脸上写满了", 10, 0, 6),
			opt("阴阳怪气一整天", 5, 0, 10), opt("吃醋？TA 巴不得我多社交", 6, 0, 6),
		}},
		// —— 无厘头题（随机抽到时调节奏，制造惊喜）——
		{Category: 3, Content: "突然问一句：你玩原神吗？", IsBasic: false, SortOrder: 30, Enabled: true, Options: []model.QuestionOption{
			opt("玩！原神启动！", 8, 0, 10), opt("早卸载了，浪费青春", 6, 0, 8),
			opt("不玩原神，我俩玩别的（暧昧）", 12, 0, 6), opt("这跟取名有啥关系？？", 6, 0, 12),
		}},
		{Category: 1, Content: "如果你俩有个出场 BGM，会是？", IsBasic: false, SortOrder: 31, Enabled: true, Options: []model.QuestionOption{
			opt("舒缓的钢琴曲，岁月静好", 10, 12, 0), opt("甜甜的偶像剧 OST", 10, 0, 0),
			opt("最炫民族风 / 社会摇", 5, 0, 12), opt("葬礼进行曲（懂的都懂）", 3, 0, 12),
		}},
		{Category: 2, Content: "深夜两点，TA 突然发消息最可能是？", IsBasic: false, SortOrder: 32, Enabled: true, Options: []model.QuestionOption{
			opt("睡不着，想你了", 14, 6, 0), opt("分享一个无聊到爆的梗", 8, 0, 8),
			opt("「在吗」然后就没了", 6, 0, 8), opt("队友呢？上号！", 4, 0, 12),
		}},
		{Category: 3, Content: "送命题：你俩谁的颜值更能打？", IsBasic: false, SortOrder: 33, Enabled: true, Options: []model.QuestionOption{
			opt("半斤八两，般配", 12, 0, 0), opt("当然是我（自信）", 6, 0, 8),
			opt("必须是 TA，我高攀了", 10, 0, 6), opt("我俩主打一个内在美", 6, 0, 12),
		}},
	}
}
