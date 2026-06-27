// Package seed 首次启动时把「内容验证 demo」的种子数据写入数据库（幂等）。
// 正式内容后续通过离线造库脚本 / DBeaver 持续丰富，不改代码。
package seed

import (
	"makeaname/model"
	"makeaname/store"
)

// Run 幂等写入种子数据：已有档位则跳过。
func Run(s *store.Store) error {
	db := s.DB()

	var n int64
	db.Model(&model.Tier{}).Count(&n)
	if n > 0 {
		return nil // 已初始化
	}

	// ---------- 档位（先建，后面模板要引用其 ID）----------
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

	// ---------- 解读模板（占位符 {child_name}{name_a}{name_b}）----------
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

	// ---------- 题库 + 选项（赋分）----------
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

	// ---------- 优美名池 ----------
	elegant := []model.NameElegant{
		{GivenName: "清辞", Rarity: 2, Weight: 4, Enabled: true},
		{GivenName: "知许", Rarity: 1, Weight: 10, Enabled: true},
		{GivenName: "温言", Rarity: 1, Weight: 10, Enabled: true},
		{GivenName: "念慈", Rarity: 1, Weight: 10, Enabled: true},
		{GivenName: "序白", Rarity: 1, Weight: 10, Enabled: true},
		{GivenName: "亦珩", Rarity: 2, Weight: 4, Enabled: true},
		{GivenName: "星阑", Rarity: 1, Weight: 10, Enabled: true},
		{GivenName: "和煦", Rarity: 1, Weight: 10, Enabled: true},
		{GivenName: "亭月", Rarity: 1, Weight: 10, Enabled: true},
		{GivenName: "昭明", Rarity: 1, Weight: 10, Enabled: true},
		{GivenName: "清晏", Rarity: 1, Weight: 10, Enabled: true},
		{GivenName: "向晚", Rarity: 1, Weight: 10, Enabled: true},
		{GivenName: "栖迟", Rarity: 2, Weight: 4, Enabled: true},
		{GivenName: "宴礼", Rarity: 1, Weight: 10, Enabled: true},
		{GivenName: "温恪", Rarity: 1, Weight: 10, Enabled: true},
		{GivenName: "知南", Rarity: 1, Weight: 10, Enabled: true},
	}
	if err := db.Create(&elegant).Error; err != nil {
		return err
	}

	// ---------- 用字诗意度（诗意字正分、土味字负分）----------
	chars := []model.CharScore{
		{Ch: "清", Score: 3}, {Ch: "辞", Score: 3}, {Ch: "知", Score: 2}, {Ch: "温", Score: 2},
		{Ch: "言", Score: 2}, {Ch: "念", Score: 2}, {Ch: "慈", Score: 2}, {Ch: "亦", Score: 3},
		{Ch: "菲", Score: 3}, {Ch: "珩", Score: 2}, {Ch: "星", Score: 2}, {Ch: "和", Score: 2},
		{Ch: "煦", Score: 2}, {Ch: "昭", Score: 2}, {Ch: "晏", Score: 2}, {Ch: "序", Score: 2},
		{Ch: "晚", Score: 1}, {Ch: "栖", Score: 2}, {Ch: "宴", Score: 1}, {Ch: "恪", Score: 2},
		{Ch: "铁", Score: -4}, {Ch: "柱", Score: -4}, {Ch: "妞", Score: -4}, {Ch: "二", Score: -3},
		{Ch: "狗", Score: -4}, {Ch: "蛋", Score: -3}, {Ch: "招", Score: -3}, {Ch: "娣", Score: -3},
		{Ch: "栓", Score: -4}, {Ch: "翠", Score: -3}, {Ch: "毛", Score: -3}, {Ch: "丫", Score: -3},
	}
	if err := db.Create(&chars).Error; err != nil {
		return err
	}

	// ---------- 姓氏谐音梗库 ----------
	funny := []model.NameFunny{
		{Surname: "吴", FullName: "吴所谓", Gag: "无所谓", SafetyLevel: 1, Weight: 12, Enabled: true},
		{Surname: "吴", FullName: "吴语伦比", Gag: "无与伦比", SafetyLevel: 1, Weight: 8, Enabled: true},
		{Surname: "吴", FullName: "吴中生有", Gag: "无中生有", SafetyLevel: 1, Weight: 6, Enabled: true},
		{Surname: "吴", FullName: "吴恶不作", Gag: "无恶不作", SafetyLevel: 1, Weight: 5, Enabled: true},
		{Surname: "吴", FullName: "吴理取闹", Gag: "无理取闹", SafetyLevel: 1, Weight: 5, Enabled: true},
		{Surname: "王", FullName: "王者", Gag: "王者", SafetyLevel: 1, Weight: 10, Enabled: true},
		{Surname: "王", FullName: "王老吉", Gag: "凉茶", SafetyLevel: 1, Weight: 8, Enabled: true},
		{Surname: "王", FullName: "王喜蛋", Gag: "喜蛋", SafetyLevel: 1, Weight: 8, Enabled: true},
		{Surname: "王", FullName: "王富贵", Gag: "富贵", SafetyLevel: 1, Weight: 8, Enabled: true},
		{Surname: "刘", FullName: "刘连忘返", Gag: "流连忘返", SafetyLevel: 1, Weight: 10, Enabled: true},
		{Surname: "刘", FullName: "刘芳百世", Gag: "流芳百世", SafetyLevel: 1, Weight: 8, Enabled: true},
		{Surname: "刘", FullName: "刘光溢彩", Gag: "流光溢彩", SafetyLevel: 1, Weight: 8, Enabled: true},
		{Surname: "杜", FullName: "杜子腾", Gag: "肚子疼", SafetyLevel: 1, Weight: 10, Enabled: true},
		{Surname: "范", FullName: "范统", Gag: "饭桶", SafetyLevel: 1, Weight: 10, Enabled: true},
		{Surname: "朱", FullName: "朱古力", Gag: "巧克力", SafetyLevel: 1, Weight: 10, Enabled: true},
		{Surname: "高", FullName: "高富帅", Gag: "高富帅", SafetyLevel: 1, Weight: 10, Enabled: true},
		{Surname: "马", FullName: "马到成功", Gag: "马到成功", SafetyLevel: 1, Weight: 10, Enabled: true},
		{Surname: "白", FullName: "白富美", Gag: "白富美", SafetyLevel: 1, Weight: 10, Enabled: true},
		{Surname: "钱", FullName: "钱多多", Gag: "钱多多", SafetyLevel: 1, Weight: 10, Enabled: true},
		{Surname: "江", FullName: "江山如画", Gag: "江山如画", SafetyLevel: 1, Weight: 10, Enabled: true},
		{Surname: "史", FullName: "史诗", Gag: "史诗", SafetyLevel: 1, Weight: 10, Enabled: true},
	}
	if err := db.Create(&funny).Error; err != nil {
		return err
	}

	// ---------- 全局参数 ----------
	configs := []model.SysConfig{
		{K: "fallback_elegant_name", V: "知许", Note: "极端兜底名（无任何可抽时）"},
		{K: "version", V: "seed-v1", Note: "种子数据版本"},
	}
	if err := db.Create(&configs).Error; err != nil {
		return err
	}

	return nil
}
