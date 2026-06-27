// Package store 负责所有数据库读写（MySQL / GORM）。
package store

import (
	"math/rand"

	"makeaname/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// Store 数据库读写层。
type Store struct {
	db *gorm.DB
}

// New 连接 MySQL 并自动建表。
func New(dsn string) (*Store, error) {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return NewWithDB(db)
}

// NewWithDB 用已有连接构造 Store 并建表（供测试用内存库注入）。
func NewWithDB(db *gorm.DB) (*Store, error) {
	if err := db.AutoMigrate(
		&model.Question{}, &model.QuestionOption{},
		&model.NameElegant{}, &model.NameFunny{}, &model.CharScore{},
		&model.Tier{}, &model.InterpretTemplate{}, &model.SysConfig{},
		&model.User{}, &model.ResultRecord{}, &model.NameHot{},
	); err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

// DB 暴露底层连接（供 seed 使用）。
func (s *Store) DB() *gorm.DB { return s.db }

// GetOrCreateUser 按 openid 取或建用户。
func (s *Store) GetOrCreateUser(openID string) (*model.User, error) {
	var u model.User
	err := s.db.Where("open_id = ?", openID).First(&u).Error
	if err == gorm.ErrRecordNotFound {
		u = model.User{OpenID: openID}
		if err := s.db.Create(&u).Error; err != nil {
			return nil, err
		}
		return &u, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// ListQuestions 拉题库（含启用的选项）。onlyBasic=true 仅返回基础题。
func (s *Store) ListQuestions(onlyBasic bool) ([]model.Question, error) {
	q := s.db.Where("enabled = ?", true)
	if onlyBasic {
		q = q.Where("is_basic = ?", true)
	}
	var qs []model.Question
	err := q.Order("sort_order asc").
		Preload("Options", "enabled = ?", true).
		Find(&qs).Error
	return qs, err
}

// RandomQuestions 从题库随机抽 n 道（含启用的选项），Go 内打乱、与数据库无关。
func (s *Store) RandomQuestions(n int) ([]model.Question, error) {
	qs, err := s.ListQuestions(false)
	if err != nil {
		return nil, err
	}
	rand.Shuffle(len(qs), func(i, j int) { qs[i], qs[j] = qs[j], qs[i] })
	if n > 0 && len(qs) > n {
		qs = qs[:n]
	}
	return qs, nil
}

// OptionsByIDs 按 id 批量取选项（用于评分）。
func (s *Store) OptionsByIDs(ids []uint) ([]model.QuestionOption, error) {
	var opts []model.QuestionOption
	if len(ids) == 0 {
		return opts, nil
	}
	err := s.db.Where("id IN ?", ids).Find(&opts).Error
	return opts, err
}

// CharScores 批量取用字诗意分。
func (s *Store) CharScores(chars []string) (map[string]int, error) {
	m := map[string]int{}
	if len(chars) == 0 {
		return m, nil
	}
	var cs []model.CharScore
	if err := s.db.Where("ch IN ?", chars).Find(&cs).Error; err != nil {
		return nil, err
	}
	for _, c := range cs {
		m[c.Ch] = c.Score
	}
	return m, nil
}

// MaxMatchByQuestion 返回各题的最高契合分（用于把契合分归一化为百分比，不受题量影响）。
func (s *Store) MaxMatchByQuestion(questionIDs []uint) (map[uint]int, error) {
	m := map[uint]int{}
	if len(questionIDs) == 0 {
		return m, nil
	}
	type row struct {
		QuestionID uint
		MaxM       int
	}
	var rows []row
	err := s.db.Model(&model.QuestionOption{}).
		Select("question_id, MAX(score_match) as max_m").
		Where("question_id IN ?", questionIDs).
		Group("question_id").Scan(&rows).Error
	for _, r := range rows {
		m[r.QuestionID] = r.MaxM
	}
	return m, err
}

// TierByScore 按契合分落档位。
func (s *Store) TierByScore(score int) (*model.Tier, error) {
	var t model.Tier
	err := s.db.Where("min_score <= ? AND max_score >= ?", score, score).
		Order("sort_order asc").First(&t).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// ElegantNames 取优美名池（rarity=0 表示全部）。
func (s *Store) ElegantNames(rarity int) ([]model.NameElegant, error) {
	q := s.db.Where("enabled = ?", true)
	if rarity > 0 {
		q = q.Where("rarity = ?", rarity)
	}
	var ns []model.NameElegant
	err := q.Find(&ns).Error
	return ns, err
}

// FunnyNames 取某个姓的谐音梗名。
func (s *Store) FunnyNames(surname string) ([]model.NameFunny, error) {
	var ns []model.NameFunny
	err := s.db.Where("enabled = ? AND surname = ?", true, surname).Find(&ns).Error
	return ns, err
}

// Templates 取某档位某风格的解读模板。
func (s *Store) Templates(tierID uint, style int) ([]model.InterpretTemplate, error) {
	var ts []model.InterpretTemplate
	err := s.db.Where("enabled = ? AND tier_id = ? AND style = ?", true, tierID, style).Find(&ts).Error
	return ts, err
}

// SaveRecord 保存一次测算记录。
func (s *Store) SaveRecord(r *model.ResultRecord) error {
	return s.db.Create(r).Error
}

// IncrDraw 抽中计数 +1（热门统计）。
func (s *Store) IncrDraw(childName string) {
	s.db.Exec(`INSERT INTO name_hots (child_name, draw_count, share_count) VALUES (?, 1, 0)
		ON DUPLICATE KEY UPDATE draw_count = draw_count + 1`, childName)
}

// AddFunnyName 插入一个谐音梗名（按全名去重），返回是否新插入。
func (s *Store) AddFunnyName(surname, fullName, gag string) (bool, error) {
	var existing model.NameFunny
	res := s.db.Where(model.NameFunny{FullName: fullName}).
		Attrs(model.NameFunny{Surname: surname, FullName: fullName, Gag: gag, SafetyLevel: 1, Weight: 10, Enabled: true}).
		FirstOrCreate(&existing)
	return res.RowsAffected > 0, res.Error
}

// AddElegantName 插入一个优美名（按给名去重），返回是否新插入。
func (s *Store) AddElegantName(givenName, gag string) (bool, error) {
	var existing model.NameElegant
	res := s.db.Where(model.NameElegant{GivenName: givenName}).
		Attrs(model.NameElegant{GivenName: givenName, Rarity: 1, GenderTag: 0, Weight: 10, Enabled: true}).
		FirstOrCreate(&existing)
	return res.RowsAffected > 0, res.Error
}

// MemeFunnyNames 取所有"梗名"（gag 像出处说明，区别于谐音梗），用于评委复审。
func (s *Store) MemeFunnyNames() ([]model.NameFunny, error) {
	var ns []model.NameFunny
	err := s.db.Where("gag REGEXP ?",
		"英雄|角色|名将|三国|原神|球星|演义|动漫|电视剧|球员|歌手|历史人物|小说|游戏|影视|NBA|足球|篮球|武将|诗人|医药|药王|将领|皇帝|公主|歌手|主角").
		Find(&ns).Error
	return ns, err
}

// FunnyNamesWithoutQuip 取还没写专属解读的搞怪名（用于批量生成 quip）。
func (s *Store) FunnyNamesWithoutQuip(limit int) ([]model.NameFunny, error) {
	var ns []model.NameFunny
	q := s.db.Where("enabled = ? AND (quip IS NULL OR quip = '')", true)
	if limit > 0 {
		q = q.Limit(limit)
	}
	err := q.Find(&ns).Error
	return ns, err
}

// UpdateFunnyQuip 写入某条搞怪名的专属解读。
func (s *Store) UpdateFunnyQuip(id uint, quip string) error {
	return s.db.Model(&model.NameFunny{}).Where("id = ?", id).Update("quip", quip).Error
}

// DeleteFunnyNames 按全名批量删除谐音/梗名，返回删除条数。
func (s *Store) DeleteFunnyNames(names []string) (int64, error) {
	if len(names) == 0 {
		return 0, nil
	}
	res := s.db.Where("full_name IN ?", names).Delete(&model.NameFunny{})
	return res.RowsAffected, res.Error
}

// History 用户历史测算记录。
func (s *Store) History(userID uint, limit int) ([]model.ResultRecord, error) {
	var rs []model.ResultRecord
	err := s.db.Where("user_id = ?", userID).
		Order("id desc").Limit(limit).Find(&rs).Error
	return rs, err
}
