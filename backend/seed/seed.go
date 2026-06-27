// Package seed 写入种子数据。
// 结构数据（档位/题库/模板）首次建库时写入；内容数据（名字/谐音/用字）增量补齐。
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

// seedStructural 档位/解读模板/题库/全局参数：仅首次建库写入。
func seedStructural(db *gorm.DB) error {
	var n int64
	db.Model(&model.Tier{}).Count(&n)
	if n > 0 {
		return nil
	}

	tiers := []model.Tier{
		{Label: "天作之合·神仙眷侣", Emoji: "💍", MinScore: 50, MaxScore: 9999, JudgeText: "教科书级的般配", ElegantRatio: 90, SsrBonus: 10, SortOrder: 1},
		{Label: "佳偶天成", Emoji: "✨", MinScore: 35, MaxScore: 49, JudgeText: "互补又合拍", ElegantRatio: 70, SsrBonus: 8, SortOrder: 2},
		{Label: "欢喜冤家", Emoji: "😅", MinScore: 18, MaxScore: 34, JudgeText: "天天斗嘴但分不开", ElegantRatio: 35, SsrBonus: 6, SortOrder: 3},
		{Label: "大型车祸现场", Emoji: "🚗", MinScore: -9999, MaxScore: 17, JudgeText: "建议你俩各回各家", ElegantRatio: 10, SsrBonus: 3, SortOrder: 4},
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

	questions := []model.Question{
		{Category: 2, Content: "第一次对 TA 动心，是因为？", IsBasic: true, SortOrder: 1, Enabled: true, Options: []model.QuestionOption{
			{Content: "谈吐气质，越聊越投缘", ScoreMatch: 15, ScorePoetic: 10, Enabled: true},
			{Content: "颜值，纯纯外貌协会", ScoreMatch: 8, Enabled: true},
			{Content: "TA 当时正在干一件特别离谱的事", ScoreMatch: 5, ScoreFunny: 10, Enabled: true},
			{Content: "不知道，反正莫名其妙就上头了", ScoreMatch: 10, ScoreFunny: 5, Enabled: true},
		}},
		{Category: 1, Content: "给孩子取名你最看重？", IsBasic: true, SortOrder: 2, Enabled: true, Options: []model.QuestionOption{
			{Content: "有文化有出处，最好能写进诗里", ScorePoetic: 15, Enabled: true},
			{Content: "好听顺口就行", ScorePoetic: 8, Enabled: true},
			{Content: "独一无二，绝不撞名", ScorePoetic: 3, ScoreFunny: 5, Enabled: true},
			{Content: "能当梗、好玩最重要", ScoreFunny: 15, Enabled: true},
		}},
		{Category: 3, Content: "你俩相处更像？", IsBasic: true, SortOrder: 3, Enabled: true, Options: []model.QuestionOption{
			{Content: "灵魂伴侣，一个眼神就懂", ScoreMatch: 20, Enabled: true},
			{Content: "互补搭子，你弱我强、我弱你强", ScoreMatch: 12, ScorePoetic: 5, Enabled: true},
			{Content: "欢喜冤家，一天不斗嘴浑身难受", ScoreMatch: 8, ScoreFunny: 8, Enabled: true},
			{Content: "塑料情/纯整活，认真你就输了", ScoreMatch: 2, ScoreFunny: 15, Enabled: true},
		}},
		{Category: 2, Content: "用一种食物形容 TA？", IsBasic: false, SortOrder: 4, Enabled: true, Options: []model.QuestionOption{
			{Content: "一杯温茶，回甘绵长", ScoreMatch: 5, ScorePoetic: 12, Enabled: true},
			{Content: "一块巧克力，甜到上头", ScoreMatch: 8, Enabled: true},
			{Content: "一颗跳跳糖，啪啪炸嘴", ScoreFunny: 8, Enabled: true},
			{Content: "老干妈拌饭，离了不行又说不上哪好", ScoreMatch: 10, ScoreFunny: 10, Enabled: true},
		}},
		{Category: 3, Content: "吵架后谁先低头？", IsBasic: false, SortOrder: 5, Enabled: true, Options: []model.QuestionOption{
			{Content: "不存在吵架，我俩从不红脸", ScoreMatch: 15, Enabled: true},
			{Content: "永远是更爱的那个先服软", ScoreMatch: 10, ScorePoetic: 5, Enabled: true},
			{Content: "看心情，反正最后都能和好", ScoreMatch: 8, Enabled: true},
			{Content: "谁先饿谁先低头", ScoreMatch: 5, ScoreFunny: 10, Enabled: true},
		}},
	}
	if err := db.Create(&questions).Error; err != nil {
		return err
	}

	configs := []model.SysConfig{
		{K: "fallback_elegant_name", V: "知许", Note: "极端兜底名（无任何可抽时）"},
		{K: "version", V: "seed-v2", Note: "种子数据版本"},
	}
	return db.Create(&configs).Error
}

// ensureContent 增量补齐内容池：已存在的跳过、缺失的插入（按自然键判重）。
func ensureContent(db *gorm.DB) error {
	// 用字诗意度（按 ch 判重，缺失才插入）
	for _, c := range charScores() {
		var existing model.CharScore
		if err := db.Where(model.CharScore{Ch: c.Ch}).Attrs(model.CharScore{Score: c.Score}).
			FirstOrCreate(&existing).Error; err != nil {
			return err
		}
	}
	// 优美名（按给名判重）
	for _, n := range elegantNames() {
		var existing model.NameElegant
		if err := db.Where(model.NameElegant{GivenName: n.GivenName}).Attrs(n).
			FirstOrCreate(&existing).Error; err != nil {
			return err
		}
	}
	// 谐音梗（按全名判重）
	for _, n := range funnyNames() {
		var existing model.NameFunny
		if err := db.Where(model.NameFunny{FullName: n.FullName}).Attrs(n).
			FirstOrCreate(&existing).Error; err != nil {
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
	// surname → 谐音全名列表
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
