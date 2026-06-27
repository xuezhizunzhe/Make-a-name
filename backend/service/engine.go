// Package service 承载核心业务：评分引擎 + 抽名引擎 + 文案渲染。
package service

import (
	"math/rand"
	"strings"

	"makeaname/model"
	"makeaname/store"
)

// Engine 取名盲盒引擎。
type Engine struct {
	s *store.Store
}

// NewEngine 构造引擎。
func NewEngine(s *store.Store) *Engine { return &Engine{s: s} }

// DivineInput 引擎输入。
type DivineInput struct {
	SurnameA     string
	NameA        string
	SurnameB     string
	NameB        string
	OptionIDs    []uint
	ChildSurname string // 可选，空则随机取双方之一
}

// DivineResult 引擎输出。
type DivineResult struct {
	Tier           *model.Tier
	ChildName      string
	Style          int // 1=优美 2=搞怪
	Interpretation string
	MatchScore     int
}

// Divine 执行一次测算：评分 → 定档位 → 决定名字池 → 抽名 → 渲染解读。
func (e *Engine) Divine(in DivineInput) (*DivineResult, error) {
	// 1. 姓名诗意基础分
	chars := splitChars(in.NameA + in.NameB)
	scoreMap, err := e.s.CharScores(chars)
	if err != nil {
		return nil, err
	}
	poeticBase := 0
	for _, c := range chars {
		poeticBase += scoreMap[c]
	}

	// 2. 答题累加
	opts, err := e.s.OptionsByIDs(in.OptionIDs)
	if err != nil {
		return nil, err
	}
	sumMatch, sumPoetic, sumFunny := 0, 0, 0
	qidSet := map[uint]bool{}
	for _, o := range opts {
		sumMatch += o.ScoreMatch
		sumPoetic += o.ScorePoetic
		sumFunny += o.ScoreFunny
		qidSet[o.QuestionID] = true
	}

	// 3. 契合分归一化为百分比（不受题量影响），再落档位
	qids := make([]uint, 0, len(qidSet))
	for id := range qidSet {
		qids = append(qids, id)
	}
	maxByQ, _ := e.s.MaxMatchByQuestion(qids)
	maxMatch := 0
	for _, v := range maxByQ {
		maxMatch += v
	}
	matchPct := 50
	if maxMatch > 0 {
		matchPct = sumMatch * 100 / maxMatch
	}
	tier, err := e.s.TierByScore(matchPct)
	if err != nil {
		return nil, err
	}

	// 4. 决定名字池：档位默认优美比例 + 诗意/搞怪微调（钳制幅度，避免题量放大）
	adj := poeticBase + sumPoetic - sumFunny
	adj = clamp(adj, -25, 25)
	eRatio := clamp(tier.ElegantRatio+adj, 0, 100)
	useElegant := rand.Intn(100) < eRatio
	if !useElegant && rand.Intn(100) < tier.SsrBonus { // 逆袭彩蛋
		useElegant = true
	}
	style := 2
	if useElegant {
		style = 1
	}

	// 5. 孩子的姓
	childSurname := in.ChildSurname
	if childSurname == "" {
		if rand.Intn(2) == 0 {
			childSurname = in.SurnameA
		} else {
			childSurname = in.SurnameB
		}
	}

	// 6. 抽名（带兜底）
	var childName, quip string
	if style == 1 {
		childName = e.pickElegant(childSurname)
	} else {
		childName, quip = e.pickFunny(childSurname)
		if childName == "" { // 该姓无搞怪名 → 兜底优美
			childName = e.pickElegant(childSurname)
			style = 1
		}
	}
	if childName == "" {
		childName = childSurname + "知许" // 极端兜底
		style = 1
	}

	// 7. 解读：搞怪名若有专属梗解读则优先用，否则回退通用模板
	var interpretation string
	if quip != "" {
		interpretation = quip
	} else {
		interpretation = e.renderInterpret(tier.ID, style, childName, in)
	}

	return &DivineResult{
		Tier:           tier,
		ChildName:      childName,
		Style:          style,
		Interpretation: interpretation,
		MatchScore:     matchPct,
	}, nil
}

// pickElegant 从优美名池加权随机抽一个，拼上姓。
func (e *Engine) pickElegant(surname string) string {
	names, err := e.s.ElegantNames(0)
	if err != nil || len(names) == 0 {
		return ""
	}
	total := 0
	for _, n := range names {
		total += weightOf(n.Weight)
	}
	r := rand.Intn(total)
	for _, n := range names {
		r -= weightOf(n.Weight)
		if r < 0 {
			return surname + n.GivenName
		}
	}
	return surname + names[0].GivenName
}

// pickFunny 从某姓的搞怪名库加权随机抽一个，返回(全名, 专属解读)。
func (e *Engine) pickFunny(surname string) (string, string) {
	names, err := e.s.FunnyNames(surname)
	if err != nil || len(names) == 0 {
		return "", ""
	}
	total := 0
	for _, n := range names {
		total += weightOf(n.Weight)
	}
	r := rand.Intn(total)
	for _, n := range names {
		r -= weightOf(n.Weight)
		if r < 0 {
			return n.FullName, n.Quip
		}
	}
	return names[0].FullName, names[0].Quip
}

// renderInterpret 选模板并替换占位符。
func (e *Engine) renderInterpret(tierID uint, style int, childName string, in DivineInput) string {
	tpls, err := e.s.Templates(tierID, style)
	if err != nil || len(tpls) == 0 {
		return ""
	}
	tpl := tpls[rand.Intn(len(tpls))].Template
	return strings.NewReplacer(
		"{child_name}", childName,
		"{name_a}", in.SurnameA+in.NameA,
		"{name_b}", in.SurnameB+in.NameB,
	).Replace(tpl)
}

// ---------- 工具函数 ----------

func splitChars(s string) []string {
	out := make([]string, 0, len(s))
	for _, r := range s {
		out = append(out, string(r))
	}
	return out
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func weightOf(w int) int {
	if w <= 0 {
		return 1
	}
	return w
}
