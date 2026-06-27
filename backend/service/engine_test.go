package service

import (
	"strings"
	"testing"

	"makeaname/model"
	"makeaname/seed"
	"makeaname/store"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// 用内存库 + 种子数据，跑通三组 demo 场景，验证档位与名字符合预期。
func setupEngine(t *testing.T) (*Engine, *store.Store) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	s, err := store.NewWithDB(db)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	if err := seed.Run(s); err != nil {
		t.Fatalf("seed: %v", err)
	}
	return NewEngine(s), s
}

// optID 按选项文案取其 id（避免依赖自增顺序）。
func optID(t *testing.T, s *store.Store, content string) uint {
	t.Helper()
	var o model.QuestionOption
	if err := s.DB().Where("content = ?", content).First(&o).Error; err != nil {
		t.Fatalf("找不到选项 %q: %v", content, err)
	}
	return o.ID
}

func TestDivine_天作之合(t *testing.T) {
	e, s := setupEngine(t)
	ids := []uint{
		optID(t, s, "谈吐气质，越聊越投缘"),       // Q1 契合15 诗意10
		optID(t, s, "有文化有出处，最好能写进诗里"), // Q2 诗意15
		optID(t, s, "灵魂伴侣，一个眼神就懂"),       // Q3 契合20
		optID(t, s, "一杯温茶，回甘绵长"),           // Q4 契合5 诗意12
		optID(t, s, "永远是更爱的那个先服软"),       // Q5 契合10 诗意5
	}
	res, err := e.Divine(DivineInput{
		SurnameA: "王", NameA: "小明", SurnameB: "刘", NameB: "亦菲",
		OptionIDs: ids, ChildSurname: "王",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.MatchScore != 83 { // 50/60 → 83%
		t.Errorf("契合百分比应为 83，实际 %d", res.MatchScore)
	}
	if res.Tier.Label != "天作之合·神仙眷侣" {
		t.Errorf("档位应为天作之合，实际 %q", res.Tier.Label)
	}
	if !strings.HasPrefix(res.ChildName, "王") {
		t.Errorf("孩子应随姓王，实际 %q", res.ChildName)
	}
	if res.Interpretation == "" {
		t.Error("解读文案不应为空")
	}
	t.Logf("结果：%s %s → %s ｜ %s", res.Tier.Emoji, res.Tier.Label, res.ChildName, res.Interpretation)
}

func TestDivine_大型车祸(t *testing.T) {
	e, s := setupEngine(t)
	ids := []uint{
		optID(t, s, "不知道，反正莫名其妙就上头了"),     // Q1 契合10 搞怪5
		optID(t, s, "能当梗、好玩最重要"),               // Q2 搞怪15
		optID(t, s, "塑料情/纯整活，认真你就输了"),       // Q3 契合2 搞怪15
		optID(t, s, "一颗跳跳糖，啪啪炸嘴"),             // Q4 搞怪8
		optID(t, s, "谁先饿谁先低头"),                   // Q5 契合5 搞怪10
	}
	res, err := e.Divine(DivineInput{
		SurnameA: "吴", NameA: "彦祖", SurnameB: "林", NameB: "志玲",
		OptionIDs: ids, ChildSurname: "吴",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.MatchScore != 28 { // 17/60 → 28%
		t.Errorf("契合百分比应为 28，实际 %d", res.MatchScore)
	}
	if res.Tier.Label != "大型车祸现场" {
		t.Errorf("档位应为大型车祸现场，实际 %q", res.Tier.Label)
	}
	if !strings.HasPrefix(res.ChildName, "吴") {
		t.Errorf("孩子应随姓吴，实际 %q", res.ChildName)
	}
	t.Logf("结果：%s %s → %s ｜ %s", res.Tier.Emoji, res.Tier.Label, res.ChildName, res.Interpretation)
}

// 仅填姓名、不答题：应落到车祸档（契合分 0），且能正常出名字。
func TestDivine_仅姓名(t *testing.T) {
	e, _ := setupEngine(t)
	res, err := e.Divine(DivineInput{
		SurnameA: "张", NameA: "三", SurnameB: "李", NameB: "四", ChildSurname: "张",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.ChildName == "" {
		t.Error("名字不应为空")
	}
	if res.Tier == nil {
		t.Fatal("档位不应为空")
	}
	t.Logf("结果：%s %s → %s", res.Tier.Emoji, res.Tier.Label, res.ChildName)
}
