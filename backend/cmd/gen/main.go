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
	default:
		log.Fatalf("未知 type: %s", *typ)
	}
}

// genMeme 生成"撞名梗"名字（游戏角色/历史名人/体育明星等），不走拼音闸门，需人工把关。
func genMeme(s *store.Store, client *ark.Client, surnames []string, n int) {
	total, added := 0, 0
	for _, sn := range surnames {
		out, err := client.Chat(memePrompt(sn, n))
		if err != nil {
			log.Printf("姓「%s」生成失败: %v", sn, err)
			continue
		}
		items := parseItems(out)
		ins := 0
		for _, it := range items {
			name := strings.TrimSpace(it.Name)
			if name == "" || !strings.HasPrefix(name, sn) {
				continue
			}
			ok, err := s.AddFunnyName(sn, name, strings.TrimSpace(it.Gag))
			if err != nil || !ok {
				continue
			}
			ins++
		}
		total += len(items)
		added += ins
		log.Printf("姓「%s」梗名：生成 %d，新增入库 %d", sn, len(items), ins)
	}
	log.Printf("=== 梗名完成：共生成 %d，新增入库 %d（建议人工抽查）===", total, added)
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

func memePrompt(surname string, n int) string {
	return fmt.Sprintf(`你是网络文化达人。请为姓「%s」想出【最多】%d 个"撞名梗"名字——孩子姓「%s」，名字恰好撞上大家熟悉的人物/角色，让人会心一笑"哈哈孩子叫这个"。
来源可以是：游戏角色（原神/英雄联盟/王者荣耀）、历史或三国名人、影视角色、体育明星、经典网络梗。
要求：
1. 名字必须以「%s」开头，整体是大家【耳熟能详】的人物/角色/梗。
2. 优先用【经久不衰】的经典（如李白、孙悟空、钟离、姚明），少用可能很快过气的当下热梗。
3. 干净，不低俗、不恶意影射或抹黑真人。
4. 想不出贴切的就少给几个，宁缺毋滥。
5. 每个配一句说明它出自哪（如"王者荣耀英雄""原神角色""三国名将""NBA球星"）。
只返回 JSON 数组，不要解释、不要代码块标记，格式严格如下：
[{"name":"李白","gag":"王者荣耀英雄 / 唐代诗人"}]`, surname, n, surname, surname)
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
