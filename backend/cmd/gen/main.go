// 命令行造库脚本：调豆包批量生成内容，直接写入数据库。
//
// 用法（在 backend/ 目录下）：
//   go run ./cmd/gen -type funny                 # 给内置常见姓生成谐音梗
//   go run ./cmd/gen -type funny -surnames 李,陈  # 指定姓
//   go run ./cmd/gen -type elegant -rounds 3      # 生成优美名（多轮累积）
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"strings"

	"makeaname/ark"
	"makeaname/config"
	"makeaname/model"
	"makeaname/store"

	"github.com/mozillazg/go-pinyin"
)

// 内置常见姓（未覆盖的优先补充；已存在的会自动去重）
var defaultSurnames = []string{
	"魏", "蒋", "田", "丁", "钟", "卢", "汪", "戴", "崔", "任",
	"陆", "姚", "方", "金", "夏", "谭", "韦", "贾", "邹", "熊",
	"孟", "秦", "侯", "雷", "段", "贺", "孔", "文", "龙", "万",
}

// 梗名模式默认姓：这些姓有较多"撞名"游戏角色/历史名人/体育明星
var defaultMemeSurnames = []string{
	"李", "孙", "王", "张", "刘", "曹", "周", "赵", "关", "黄",
	"马", "钟", "胡", "甘", "雷", "姚", "林", "贾", "诸葛", "司马",
}

type genItem struct {
	Name string `json:"name"`
	Gag  string `json:"gag"`
}

func main() {
	typ := flag.String("type", "funny", "生成类型：funny(谐音梗) | elegant(优美名)")
	surnamesArg := flag.String("surnames", "", "逗号分隔的姓；留空用内置常见姓")
	n := flag.Int("n", 12, "每个姓 / 每轮生成数量")
	rounds := flag.Int("rounds", 2, "elegant 模式生成轮数")
	flag.Parse()

	cfg := config.Load()
	if cfg.ArkAPIKey == "" {
		log.Fatal("缺少 ARK_API_KEY，请在 backend/.env 中配置")
	}
	s, err := store.New(cfg.MySQLDSN)
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}
	client := ark.New(cfg.ArkAPIKey, cfg.ArkModel, cfg.ArkBaseURL)

	switch *typ {
	case "funny":
		surnames := defaultSurnames
		if *surnamesArg != "" {
			surnames = splitClean(*surnamesArg)
		}
		genFunny(s, client, surnames, *n)
	case "meme":
		surnames := defaultMemeSurnames
		if *surnamesArg != "" {
			surnames = splitClean(*surnamesArg)
		}
		genMeme(s, client, surnames, *n)
	case "elegant":
		genElegant(s, client, *n, *rounds)
	case "rejudge":
		genRejudge(s, client)
	case "quip":
		genQuip(s, client, *n)
	default:
		log.Fatalf("未知 type: %s", *typ)
	}
}

// genQuip 为还没专属解读的搞怪名批量生成"梗解读"。
func genQuip(s *store.Store, client *ark.Client, batchSize int) {
	if batchSize <= 0 {
		batchSize = 12
	}
	names, err := s.FunnyNamesWithoutQuip(0)
	if err != nil {
		log.Fatalf("查询失败: %v", err)
	}
	if len(names) == 0 {
		log.Println("所有搞怪名都已有专属解读")
		return
	}
	log.Printf("待写专属解读：%d 个", len(names))
	done := 0
	for i := 0; i < len(names); i += batchSize {
		end := i + batchSize
		if end > len(names) {
			end = len(names)
		}
		batch := names[i:end]
		out, err := client.Chat(quipPrompt(batch))
		if err != nil {
			log.Printf("批次失败: %v", err)
			continue
		}
		qmap := map[string]string{}
		for _, q := range parseQuipItems(out) {
			qmap[strings.TrimSpace(q.Name)] = strings.TrimSpace(q.Quip)
		}
		for _, nm := range batch {
			if q, ok := qmap[nm.FullName]; ok && q != "" {
				if s.UpdateFunnyQuip(nm.ID, q) == nil {
					done++
				}
			}
		}
		log.Printf("已处理 %d/%d，累计写入 %d", end, len(names), done)
	}
	log.Printf("=== 专属解读完成：共写入 %d 条 ===", done)
}

type quipItem struct {
	Name string `json:"name"`
	Quip string `json:"quip"`
}

func parseQuipItems(s string) []quipItem {
	var items []quipItem
	if err := json.Unmarshal([]byte(extractJSONArray(s)), &items); err != nil {
		log.Printf("  解析 quip 失败: %.120s", s)
		return nil
	}
	return items
}

func quipPrompt(batch []model.NameFunny) string {
	var sb strings.Builder
	for _, n := range batch {
		sb.WriteString(fmt.Sprintf("- %s（%s）\n", n.FullName, n.Gag))
	}
	return fmt.Sprintf(`你是取名小程序的毒舌解说。下面是一批"孩子的名字"及它的梗/谐音出处。请为【每一个】名字写一句好笑、口语化、带梗的解读，用在结果页"孩子叫XX"的下面。
要求：
1. 每句 15-35 字，紧扣该名字的梗/谐音/出处抖个包袱，可调侃可吹捧。
2. 有网感、接地气，但不低俗、不脏话、不涉政。
3. 直接调侃这个"孩子"，如"恭喜喜提…""这娃天生…""建议从小…"。
名字（含出处）：
%s
只返回 JSON 数组，不要解释、不要代码块标记：[{"name":"韩梦泪","quip":"恭喜喜提王者职业选手，出门自带名刀司命。"}]`, sb.String())
}

// genMeme 生成"撞名梗"名字：豆包生成 → AI 评委复审 → 入库。
func genMeme(s *store.Store, client *ark.Client, surnames []string, n int) {
	totalGen, totalPass, added := 0, 0, 0
	for _, sn := range surnames {
		out, err := client.Chat(memePrompt(sn, n))
		if err != nil {
			log.Printf("姓「%s」生成失败: %v", sn, err)
			continue
		}
		// 基础过滤：必须以该姓开头
		var cands []genItem
		for _, it := range parseItems(out) {
			if name := strings.TrimSpace(it.Name); name != "" && strings.HasPrefix(name, sn) {
				cands = append(cands, genItem{Name: name, Gag: strings.TrimSpace(it.Gag)})
			}
		}
		// AI 评委复审：剔除编造/冷门/冠错姓
		kept := judgeMemeNames(client, sn, cands)
		ins := 0
		for _, it := range kept {
			ok, err := s.AddFunnyName(sn, it.Name, it.Gag)
			if err == nil && ok {
				ins++
			}
		}
		totalGen += len(cands)
		totalPass += len(kept)
		added += ins
		log.Printf("姓「%s」梗名：生成 %d → 评委通过 %d → 入库 %d", sn, len(cands), len(kept), ins)
	}
	log.Printf("=== 梗名完成：生成 %d，评委通过 %d，新增入库 %d ===", totalGen, totalPass, added)
}

// judgeKeep 让豆包当评委复审一批名字，返回"保留名单"(名->出处)。
// 第二个返回值为 false 表示评委调用/解析失败 —— 调用方据此选择不删/不入，保证安全。
func judgeKeep(client *ark.Client, surname string, names []string) (map[string]string, bool) {
	if len(names) == 0 {
		return map[string]string{}, true
	}
	out, err := client.Chat(judgePrompt(surname, names))
	if err != nil {
		return nil, false
	}
	kept := parseItems(out)
	if len(kept) == 0 {
		return nil, false // 解析失败或空 → 视为失败
	}
	m := map[string]string{}
	for _, k := range kept {
		m[strings.TrimSpace(k.Name)] = strings.TrimSpace(k.Gag)
	}
	return m, true
}

// judgeMemeNames 生成阶段复审：只保留通过评委的候选。
func judgeMemeNames(client *ark.Client, surname string, cands []genItem) []genItem {
	if len(cands) == 0 {
		return nil
	}
	names := make([]string, len(cands))
	for i, c := range cands {
		names[i] = c.Name
	}
	keep, ok := judgeKeep(client, surname, names)
	if !ok {
		log.Printf("  姓「%s」评委失败，本批跳过", surname)
		return nil
	}
	var result []genItem
	for _, c := range cands {
		if gag, in := keep[c.Name]; in {
			if gag == "" {
				gag = c.Gag
			}
			result = append(result, genItem{Name: c.Name, Gag: gag})
		}
	}
	return result
}

// genRejudge 复审库里已有的梗名，删掉编造/冠错姓的旧 dud（评委失败则跳过不删）。
func genRejudge(s *store.Store, client *ark.Client) {
	all, err := s.MemeFunnyNames()
	if err != nil {
		log.Fatalf("查询梗名失败: %v", err)
	}
	bySurname := map[string][]string{}
	for _, n := range all {
		bySurname[n.Surname] = append(bySurname[n.Surname], n.FullName)
	}
	totalDel := 0
	for sn, names := range bySurname {
		keep, ok := judgeKeep(client, sn, names)
		if !ok {
			log.Printf("姓「%s」评委失败，跳过（不删）", sn)
			continue
		}
		var toDel []string
		for _, nm := range names {
			if _, in := keep[nm]; !in {
				toDel = append(toDel, nm)
			}
		}
		if len(toDel) == 0 {
			continue
		}
		del, _ := s.DeleteFunnyNames(toDel)
		totalDel += int(del)
		log.Printf("姓「%s」：%d 个 → 保留 %d，删除 %d", sn, len(names), len(names)-int(del), del)
	}
	log.Printf("=== 复审完成：共删除旧 dud %d 个 ===", totalDel)
}

func judgePrompt(surname string, names []string) string {
	return fmt.Sprintf(`你是极其严格的名人/角色核查员。下面是一批"姓%s的撞名梗"候选名字。请逐个核查，【只保留】同时满足以下两条的：
1. 对应一个【真实存在且广为人知】的人物/角色/经典梗（游戏角色、历史或三国名人、影视角色、知名运动员、经典网络梗）。
2. 该人物/角色的姓氏【确实就是「%s」】。例如"王姚明"必须剔除——姚明姓姚不姓王。
凡是编造的、冷门到大众不认识的、把别人硬冠上"%s"姓的，一律剔除。宁严勿松，没把握就删。
候选名单：%s
只返回保留下来的，JSON 数组，每个带简短出处：[{"name":"李白","gag":"王者荣耀英雄/唐代诗人"}]，不要任何多余文字。`,
		surname, surname, surname, strings.Join(names, "、"))
}

func genFunny(s *store.Store, client *ark.Client, surnames []string, n int) {
	total, added, filtered := 0, 0, 0
	for _, sn := range surnames {
		out, err := client.Chat(funnyPrompt(sn, n))
		if err != nil {
			log.Printf("姓「%s」生成失败: %v", sn, err)
			continue
		}
		items := parseItems(out)
		ins, skip := 0, 0
		for _, it := range items {
			name := strings.TrimSpace(it.Name)
			gag := strings.TrimSpace(it.Gag)
			if name == "" || !strings.HasPrefix(name, sn) {
				continue
			}
			// 质量闸门：姓与谐音原词首字读音必须接近，否则拒收
			if !homophoneClose(sn, gag) {
				skip++
				continue
			}
			ok, err := s.AddFunnyName(sn, name, gag)
			if err != nil {
				log.Printf("  写库失败 %s: %v", name, err)
				continue
			}
			if ok {
				ins++
			}
		}
		total += len(items)
		added += ins
		filtered += skip
		log.Printf("姓「%s」：生成 %d，自动拒收 %d（谐音不贴），新增入库 %d", sn, len(items), skip, ins)
	}
	log.Printf("=== 谐音梗完成：共生成 %d，自动拒收 %d，新增入库 %d ===", total, filtered, added)
}

// homophoneClose 判断是否构成谐音替换：姓与谐音原词首字「同音」但「不同字」。
// 同字（如 万→万）说明只是真实词语、并非谐音梗，拒收。
func homophoneClose(surname, gag string) bool {
	sr := []rune(surname)
	gr := []rune(gag)
	if len(sr) == 0 || len(gr) == 0 {
		return false
	}
	if sr[0] == gr[0] {
		return false // 同字 → 不是谐音
	}
	a := toneless(sr[0])
	b := toneless(gr[0])
	return a != "" && a == b
}

func toneless(r rune) string {
	args := pinyin.NewArgs() // 默认不带声调
	ps := pinyin.Pinyin(string(r), args)
	if len(ps) > 0 && len(ps[0]) > 0 {
		return ps[0][0]
	}
	return ""
}

func genElegant(s *store.Store, client *ark.Client, n, rounds int) {
	total, added := 0, 0
	for r := 1; r <= rounds; r++ {
		out, err := client.Chat(elegantPrompt(n))
		if err != nil {
			log.Printf("第 %d 轮生成失败: %v", r, err)
			continue
		}
		items := parseItems(out)
		ins := 0
		for _, it := range items {
			name := strings.TrimSpace(it.Name)
			rs := []rune(name)
			if len(rs) < 1 || len(rs) > 2 {
				continue // 名 1-2 字
			}
			ok, err := s.AddElegantName(name, strings.TrimSpace(it.Gag))
			if err != nil {
				continue
			}
			if ok {
				ins++
			}
		}
		total += len(items)
		added += ins
		log.Printf("第 %d 轮优美名：生成 %d，新增入库 %d", r, len(items), ins)
	}
	log.Printf("=== 优美名完成：共生成 %d，新增入库 %d ===", total, added)
}

// ---------- Prompt（核心：约束时效与尺度）----------

func funnyPrompt(surname string, n int) string {
	return fmt.Sprintf(`你是中文谐音梗起名大师。请为姓「%s」生成【最多】%d 个搞笑的谐音梗名字。
硬性要求：
1. 【谐音读音必须和姓「%s」真正接近】，整个名字读起来要自然像一个常见词/成语。读音不贴切的，【宁可不写】。
2. 宁缺毋滥：只输出你有把握"既好笑又谐音贴切"的；数量不够 %d 个完全没关系，【绝不硬凑烂谐音】。
3. 只用经典耐用的谐音来源（成语、俗语、四字词、通用说法）。严禁当下短命的网络流行语和烂梗。
4. 必须干净：不低俗、不脏话、不涉及色情/暴力/恐怖/歧视/政治。
5. 名字 2 到 4 个字，必须以「%s」开头，并配上谐音对应的原词。
只返回 JSON 数组，不要任何解释、不要代码块标记，格式严格如下：
[{"name":"%s所谓","gag":"无所谓"}]`, surname, n, surname, n, surname, surname)
}

// referenceMaterial 当下热门素材（联网检索 + 经典），注入 prompt 弥补模型知识盲区。
const referenceMaterial = `【可参考的热门素材】
- 王者荣耀英雄：李白、韩信、孙悟空、孙尚香、张飞、刘备、貂蝉、妲己、后羿、鲁班七号、诸葛亮、司马懿、蔡文姬、上官婉儿、公孙离、百里守约、百里玄策、杨玉环、杨戬、钟无艳、东皇太一、花木兰、关羽、黄忠、马超、赵云、周瑜、大乔、小乔、李元芳、沈梦溪、米莱狄、裴擒虎。
- 原神角色：钟离、胡桃、雷电将军、甘雨、魈、凝光、行秋、香菱、神里绫华、八重神子、申鹤、云堇、白术、夜兰、迪卢克。
- 经典梗/影视：王司徒（"我从未见过有如此厚颜无耻之人"）、刘华强（征服）、赵四（乡村爱情）、刘姥姥（红楼梦）、孙悟饭（龙珠）。
- 体育：姚明、孙杨、刘翔、李娜、林丹。`

func memePrompt(surname string, n int) string {
	return fmt.Sprintf(`你是网络文化达人。请为姓「%s」想出【最多】%d 个"撞名梗"名字——孩子姓「%s」，名字恰好撞上大家熟悉的人物/角色，让人会心一笑"哈哈孩子叫这个"。
来源可以是：游戏角色（原神/英雄联盟/王者荣耀）、历史或三国名人、影视角色、体育明星、经典网络梗。
%s
要求：
1. 名字必须以「%s」开头，整体是大家【耳熟能详】的人物/角色/梗。
2. 优先用【经久不衰】的经典（如李白、孙悟空、钟离、姚明），少用可能很快过气的当下热梗。
3. 干净，不低俗、不恶意影射或抹黑真人。
4. 想不出贴切的就少给几个，宁缺毋滥。
5. 每个配一句说明它出自哪（如"王者荣耀英雄""原神角色""三国名将""NBA球星"）。
只返回 JSON 数组，不要解释、不要代码块标记，格式严格如下：
[{"name":"李白","gag":"王者荣耀英雄 / 唐代诗人"}]`, surname, n, surname, referenceMaterial, surname)
}

func elegantPrompt(n int) string {
	return fmt.Sprintf(`你是中文起名大师。请生成 %d 个好听、适合当"名"（不含姓）的名字，风格【一半古典诗意、一半现代流行好听】。
要求：
1. 每个 1 到 2 个汉字；
2. 古典款有出处/诗意（如清辞、知许、霁月）；现代款是当下流行又不土的好名（如沐宸、一诺、芮、屿）；
3. 都要干净大气、不烂俗、不撞大众烂名；
4. 男女通用优先。
每个配一句简短寓意。只返回 JSON 数组，不要解释、不要代码块标记，格式严格如下：
[{"name":"清辞","gag":"清如辞赋，温润有节"}]`, n)
}

// ---------- 工具 ----------

func parseItems(s string) []genItem {
	js := extractJSONArray(s)
	var items []genItem
	if err := json.Unmarshal([]byte(js), &items); err != nil {
		log.Printf("  解析 JSON 失败，原始返回片段: %.120s", s)
		return nil
	}
	return items
}

// extractJSONArray 从可能带代码块标记的文本里抠出 JSON 数组。
func extractJSONArray(s string) string {
	i := strings.Index(s, "[")
	j := strings.LastIndex(s, "]")
	if i >= 0 && j > i {
		return s[i : j+1]
	}
	return s
}

func splitClean(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
