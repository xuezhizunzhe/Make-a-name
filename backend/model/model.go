// Package model 定义所有数据表结构（GORM）。
//
// 设计原则「内容即数据」：题库、名字、谐音梗、判词、概率参数全部存表，
// 引擎只读取它们，丰富内容只需改数据、不改代码。
package model

import "time"

// ===================== 内容表（可随时增删改）=====================

// Question 题库。
type Question struct {
	ID        uint             `gorm:"primaryKey" json:"id"`
	Category  int              `gorm:"index" json:"category"` // 1=关于自己 2=关于对方 3=关于关系
	Content   string           `gorm:"size:200" json:"content"`
	IsBasic   bool             `json:"is_basic"` // true=基础题(默认出) false=深度题(加答解锁)
	SortOrder int              `json:"sort_order"`
	Enabled   bool             `gorm:"index" json:"-"`
	Options   []QuestionOption `gorm:"foreignKey:QuestionID" json:"options,omitempty"`
}

// QuestionOption 题目选项，赋分是评分引擎的输入。
// 注意：赋分字段 json:"-"，绝不下发前端，防止逆推刷优美名。
type QuestionOption struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	QuestionID  uint   `gorm:"index" json:"question_id"`
	Content     string `gorm:"size:200" json:"content"`
	ScoreMatch  int    `json:"-"` // 契合分
	ScorePoetic int    `json:"-"` // 诗意分
	ScoreFunny  int    `json:"-"` // 搞怪分
	Enabled     bool   `json:"-"`
}

// NameElegant 优美名池（给名，可配任意姓）。
type NameElegant struct {
	ID        uint   `gorm:"primaryKey"`
	GivenName string `gorm:"size:16;index"`
	Rarity    int    // 1=普通 2=SSR
	GenderTag int    // 0=通用 1=偏男 2=偏女
	Weight    int    // 抽取权重
	Enabled   bool   `gorm:"index"`
}

// NameFunny 搞怪名库（谐音梗 + 梗名，按姓索引）。
type NameFunny struct {
	ID          uint   `gorm:"primaryKey"`
	Surname     string `gorm:"size:8;index"`
	FullName    string `gorm:"size:16"`
	Gag         string `gorm:"size:200"` // 谐音原词 / 出处
	Quip        string `gorm:"size:300"` // 专属梗解读（结果页展示，比通用模板更贴名字）
	SafetyLevel int    // 1=安全 2=需内容审核
	Weight      int
	Enabled     bool `gorm:"index"`
}

// CharScore 用字诗意度，给"输入的姓名"打分。
type CharScore struct {
	Ch    string `gorm:"size:4;primaryKey"`
	Score int    // 诗意字为正、土味字为负
}

// Tier 档位配置（档位 + 概率全在这，调曲线只改本表）。
type Tier struct {
	ID           uint   `gorm:"primaryKey"`
	Label        string `gorm:"size:32"`
	Emoji        string `gorm:"size:8"`
	MinScore     int
	MaxScore     int
	JudgeText    string `gorm:"size:500"`
	ElegantRatio int    // 优美池占比 0-100
	SsrBonus     int    // SSR/逆袭彩蛋额外概率
	SortOrder    int
}

// InterpretTemplate 解读文案模板（结果页的"灵魂文案"）。
type InterpretTemplate struct {
	ID       uint   `gorm:"primaryKey"`
	TierID   uint   `gorm:"index"`
	Style    int    // 1=优美 2=搞怪
	Template string `gorm:"size:500"` // 含占位符 {child_name}{name_a}{name_b}
	Enabled  bool   `gorm:"index"`
}

// SysConfig 全局参数（兜底概率、彩蛋阈值等）。
type SysConfig struct {
	K    string `gorm:"size:64;primaryKey"`
	V    string `gorm:"size:500"`
	Note string `gorm:"size:200"`
}

// ===================== 业务表 =====================

// User 用户。
type User struct {
	ID        uint      `gorm:"primaryKey"`
	OpenID    string    `gorm:"size:64;uniqueIndex"`
	CreatedAt time.Time
}

// ResultRecord 测算记录，用于历史、分享统计、内容优化分析。
type ResultRecord struct {
	ID              uint   `gorm:"primaryKey"`
	UserID          uint   `gorm:"index"`
	SurnameA        string `gorm:"size:8"`
	NameA           string `gorm:"size:16"`
	SurnameB        string `gorm:"size:8"`
	NameB           string `gorm:"size:16"`
	AnswerOptionIDs string `gorm:"size:200"`
	MatchScore      int
	TierID          uint
	ChildName       string `gorm:"size:16"`
	ResultStyle     int
	CreatedAt       time.Time
}

// NameHot 热门名字统计（运营优化用）。
type NameHot struct {
	ChildName  string `gorm:"size:16;primaryKey"`
	DrawCount  int
	ShareCount int
}
