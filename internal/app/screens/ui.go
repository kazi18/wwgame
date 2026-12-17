package screens

// S6 静态布局：ui.json 的 8 个区域坐标、排版常量与 mock 假数据（spec 5.2、7.5 S6）。
// 只解析配置，不做规则计算；所有显示文字都来自 lines.json，数值来自 ui.json 的 mock 段。

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"wwgame/internal/render"
)

// Rect 是一个逻辑像素矩形（x, y, w, h）。
type Rect struct{ X, Y, W, H int }

// Region 是 5.2 的一个区域；Label 是调试框上显示的 ASCII 坐标。
type Region struct {
	Name  string
	Rect  Rect
	Label string
}

// Layout 是 app 层解析 ui.json 得到的布局（core 只解析 maxVisitors / effWarn / openSeconds）。
type Layout struct {
	TopBar, Counter, StaffList, TodayList, Dialog, Actions, ResumeCard, Popup Rect
	TV, MenuButton                                                            Rect
	Regions                                                                   []Region

	VisitorDoorX, VisitorCounterX, PortraitW, PortraitH               int
	CustomerPortraitY, OpenPawsY                                      int
	StaffRowH, StaffRowsMax, StaffIcon, MoodBarW, MoodBarH, DrinkCell int
	DialogLines, DialogMaxOptions, DialogMaxChars                     int
	FontPx, LineHeight, DigitW                                        int
	MinHit, HitPad, DrinkCount                                        int
	PopupDim, GrainStrength, VignetteRadius                           float64
	// A258：证件照 = 立绘 dog_<breed> 第 0 帧里的头部裁切 [sx, sy, w, h]（ui.json 的
	// resumePhoto / t0Photo / cardPhoto）；零值表示未配置，绘制时回退占位证件照。
	ResumePhoto, T0Photo, CardPhoto Rect

	// S7：5.7 动画 / 营业播放参数，全部来自 ui.json（A148、A156）。
	Anim        AnimConfig
	PlaySpeeds  []int
	OpenSeconds int
}

// AnimConfig 是 ui.json.anim 的运行时副本；时长单位毫秒。
// S8 新增 GoldMs / CloseMs（A187）。
type AnimConfig struct {
	WalkMs, WalkFrames, TalkFrameMs, TypeCps int
	FloatMs, FloatPx, GoldSteps, GoldMs      int
	PopupMs, PopupSteps                      int
	CloseSteps, CloseMs                      int
	CloseAlpha                               float64
	PerfectMs                                int
}

// Mock 是 S6 写死的假数据；字符串全部在 ParseUI 时格式化一次，Frame 不分配内存。
type Mock struct {
	Texts       map[string]string
	N           map[string]int
	Staff       []MockStaff
	News        []MockNews
	Tells       []MockTell
	LedgerDogs  []MockLedgerDog
	Cards       []MockCard
	Notes       []string
	Chains      []string
	ResumeStars []int
	BreedColors map[string]render.Color
	NPCChar     string
}

type MockStaff struct {
	Breed, Name, Status string
	Mood                int
	Stars               []int
}

type MockNews struct{ Tag, Text string }

type MockTell struct {
	Text string
	Seen bool
}

type MockLedgerDog struct {
	Name    string
	Cups    int
	Revenue int
	Text    string
}

type MockCard struct {
	Name, Breed string
	Intent      int
	KeptDay     int
	IntentText  string
	KeptText    string
}

// Context 是每帧绘制所需的全部只读数据。
type Context struct {
	F           *render.Frame
	Font        *render.Font
	Lines       map[string]string
	Layout      Layout
	Mock        Mock
	View        *View
	Atlas       *render.Atlas   // S8：正式素材（缺条目自动回退占位图）
	Effects     *render.Effects // S8：预计算的噪点 / 暗角掩码
	Grain       bool            // S8：是否叠加质感（静态回归图 / 测试为 false）
	ShowRegions bool
}

type rawUI struct {
	Regions           map[string][]int `json:"regions"`
	TV                []int            `json:"tv"`
	MenuButton        []int            `json:"menuButton"`
	VisitorDoorX      int              `json:"visitorDoorX"`
	VisitorCounter    int              `json:"visitorCounterX"`
	PortraitW         int              `json:"portraitW"`
	PortraitH         int              `json:"portraitH"`
	CustomerPortraitY int              `json:"customerPortraitY"`
	OpenPawsY         int              `json:"openPawsY"`
	StaffRowH         int              `json:"staffRowH"`
	StaffRowsMax      int              `json:"staffRowsMax"`
	StaffIcon         int              `json:"staffIcon"`
	MoodBarW          int              `json:"moodBarW"`
	MoodBarH          int              `json:"moodBarH"`
	DrinkCell         int              `json:"drinkCell"`
	DialogLines       int              `json:"dialogLines"`
	DialogOptions     int              `json:"dialogMaxOptions"`
	DialogChars       int              `json:"dialogMaxChars"`
	FontPx            int              `json:"fontPx"`
	LineHeight        int              `json:"lineHeight"`
	DigitW            int              `json:"digitW"`
	PopupDim          float64          `json:"popupDim"`
	MinHit            int              `json:"minHit"`
	HitPad            int              `json:"hitPad"`
	GrainStrength     float64          `json:"grainStrength"`
	VignetteRadius    float64          `json:"vignetteRadius"`
	ResumePhoto       []int            `json:"resumePhoto"`
	T0Photo           []int            `json:"t0Photo"`
	CardPhoto         []int            `json:"cardPhoto"`
	Anim              rawAnim          `json:"anim"`
	PlaySpeeds        []int            `json:"playSpeeds"`
	OpenSeconds       int              `json:"openSeconds"`
	Mock              rawMock          `json:"mock"`
}

type rawAnim struct {
	WalkMs      int     `json:"walkMs"`
	WalkFrames  int     `json:"walkFrames"`
	TalkFrameMs int     `json:"talkFrameMs"`
	TypeCps     int     `json:"typeCps"`
	FloatMs     int     `json:"floatMs"`
	FloatPx     int     `json:"floatPx"`
	GoldSteps   int     `json:"goldSteps"`
	GoldMs      int     `json:"goldMs"`
	PopupMs     int     `json:"popupMs"`
	PopupSteps  int     `json:"popupSteps"`
	CloseSteps  int     `json:"closeSteps"`
	CloseMs     int     `json:"closeMs"`
	CloseAlpha  float64 `json:"closeAlpha"`
	PerfectMs   int     `json:"perfectMs"`
}

type rawMock struct {
	Week, Weekday, Day, Gold, Seed                 int
	StaffCap, CardCap, StaffCount, CardCount       int
	VisitorIndex, VisitorTotal                     int
	Customers, LostNoSkill, LostBusy               int
	Revenue, Cost, EventGold, Wages, Net           int
	WeekProfit, NewsIssue, PlayPercent, Leaves     int
	ResumeWage, OpenPrice                          int
	SlyRevealed                                    bool
	HeadlineKey, VisitorBreed, VisitorNameKey      string
	VisitorTellKey, ResumeBreedKey, ResumeTraitKey string
	BestDogKey, NPC                                string
	News                                           []rawMockNews
	Staff                                          []rawMockStaff
	LedgerDogs                                     []rawMockLedgerDog
	Notes                                          []string
	ResumeStars                                    []int
	Cards                                          []rawMockCard
	Tells                                          []rawMockTell
	Chains                                         []string
}

type rawMockNews struct {
	Tag string `json:"tag"`
	Key string `json:"key"`
}

type rawMockStaff struct {
	Breed   string `json:"breed"`
	NameKey string `json:"nameKey"`
	Status  string `json:"status"`
	Mood    int    `json:"mood"`
	Stars   []int  `json:"stars"`
}

type rawMockLedgerDog struct {
	NameKey string `json:"nameKey"`
	Cups    int    `json:"cups"`
	Revenue int    `json:"revenue"`
}

type rawMockCard struct {
	NameKey string `json:"nameKey"`
	Breed   string `json:"breed"`
	Intent  int    `json:"intent"`
	KeptDay int    `json:"keptDay"`
}

type rawMockTell struct {
	Key  string `json:"key"`
	Seen bool   `json:"seen"`
}

var regionOrder = [8]string{
	"topBar", "counter", "staffList", "todayList", "dialog", "actions", "resumeCard", "popup",
}

// ParseUI 解析 ui.json，构造布局与假数据。drinkCount 来自 config/drinks.json，breedColors 由 app 层
// 从 breeds.json 的 color 经 render.ColorByHex 映射得到。
func ParseUI(data []byte, lines map[string]string, breedColors map[string]render.Color, drinkCount int) (Layout, Mock, error) {
	var raw rawUI
	if err := json.Unmarshal(data, &raw); err != nil {
		return Layout{}, Mock{}, err
	}
	l := Layout{
		VisitorDoorX: raw.VisitorDoorX, VisitorCounterX: raw.VisitorCounter,
		PortraitW: raw.PortraitW, PortraitH: raw.PortraitH,
		CustomerPortraitY: raw.CustomerPortraitY, OpenPawsY: raw.OpenPawsY,
		StaffRowH: raw.StaffRowH, StaffRowsMax: raw.StaffRowsMax, StaffIcon: raw.StaffIcon,
		MoodBarW: raw.MoodBarW, MoodBarH: raw.MoodBarH, DrinkCell: raw.DrinkCell,
		DialogLines: raw.DialogLines, DialogMaxOptions: raw.DialogOptions, DialogMaxChars: raw.DialogChars,
		FontPx: raw.FontPx, LineHeight: raw.LineHeight, DigitW: raw.DigitW,
		MinHit: raw.MinHit, HitPad: raw.HitPad, DrinkCount: drinkCount,
		PopupDim: raw.PopupDim, GrainStrength: raw.GrainStrength,
		VignetteRadius: raw.VignetteRadius,
		ResumePhoto:    photoCrop(raw.ResumePhoto),
		T0Photo:        photoCrop(raw.T0Photo),
		CardPhoto:      photoCrop(raw.CardPhoto),
		Anim: AnimConfig{
			WalkMs: raw.Anim.WalkMs, WalkFrames: raw.Anim.WalkFrames,
			TalkFrameMs: raw.Anim.TalkFrameMs, TypeCps: raw.Anim.TypeCps,
			FloatMs: raw.Anim.FloatMs, FloatPx: raw.Anim.FloatPx,
			GoldSteps: raw.Anim.GoldSteps, GoldMs: raw.Anim.GoldMs,
			PopupMs: raw.Anim.PopupMs, PopupSteps: raw.Anim.PopupSteps,
			CloseSteps: raw.Anim.CloseSteps, CloseMs: raw.Anim.CloseMs,
			CloseAlpha: raw.Anim.CloseAlpha, PerfectMs: raw.Anim.PerfectMs,
		},
		PlaySpeeds: raw.PlaySpeeds, OpenSeconds: raw.OpenSeconds,
		TV: rectFrom(raw.TV), MenuButton: rectFrom(raw.MenuButton),
	}
	for i, name := range regionOrder {
		v := raw.Regions[name]
		if len(v) != 4 {
			return Layout{}, Mock{}, errors.New("ui.json: missing region " + name)
		}
		r := Rect{v[0], v[1], v[2], v[3]}
		reg := Region{Name: name, Rect: r, Label: rectLabel(r)}
		l.Regions = append(l.Regions, reg)
		switch i {
		case 0:
			l.TopBar = r
		case 1:
			l.Counter = r
		case 2:
			l.StaffList = r
		case 3:
			l.TodayList = r
		case 4:
			l.Dialog = r
		case 5:
			l.Actions = r
		case 6:
			l.ResumeCard = r
		case 7:
			l.Popup = r
		}
	}
	return l, buildMock(raw, l, lines, breedColors), nil
}

// photoCrop 把 ui.json 里的 [sx, sy, w, h] 转成 Rect；长度不是 4 或含非正尺寸时返回零值（= 未配置）。
func photoCrop(v []int) Rect {
	if len(v) != 4 || v[2] <= 0 || v[3] <= 0 || v[0] < 0 || v[1] < 0 {
		return Rect{}
	}
	return Rect{v[0], v[1], v[2], v[3]}
}

func rectFrom(v []int) Rect {
	if len(v) != 4 {
		return Rect{}
	}
	return Rect{v[0], v[1], v[2], v[3]}
}

func rectLabel(r Rect) string {
	return strconv.Itoa(r.X) + "," + strconv.Itoa(r.Y) + "," +
		strconv.Itoa(r.W) + "," + strconv.Itoa(r.H)
}

// Format 替换 lines.json 模板里的 {n} / {w} / {a} 等变量（5.8：数字格式化在 app 层）。
// S7 的 app 层用它填充 Reason.Vars 与动态数值；只在 buildView 时调用，不在 Frame 里。
func Format(tpl string, kv map[string]string) string {
	var b strings.Builder
	for i := 0; i < len(tpl); {
		if tpl[i] == '{' {
			if j := strings.IndexByte(tpl[i:], '}'); j > 0 {
				b.WriteString(kv[tpl[i+1:i+j]])
				i += j + 1
				continue
			}
		}
		b.WriteByte(tpl[i])
		i++
	}
	return b.String()
}

func buildMock(raw rawUI, l Layout, lines map[string]string, colors map[string]render.Color) Mock {
	m := raw.Mock
	texts := map[string]string{}
	put := func(key string, kv map[string]string) { texts[key] = Format(lines[key], kv) }
	n := map[string]int{
		"week": m.Week, "day": m.Day, "gold": m.Gold, "staff": m.StaffCount,
		"cards": m.CardCount, "customers": m.Customers, "revenue": m.Revenue,
		"cost": m.Cost, "eventGold": m.EventGold, "wages": m.Wages, "net": m.Net,
		"weekProfit": m.WeekProfit, "newsIssue": m.NewsIssue, "resumeWage": m.ResumeWage,
		"openPrice": m.OpenPrice, "leaves": m.Leaves, "seed": m.Seed,
	}
	i := func(v int) string { return strconv.Itoa(v) }
	put("ui.top.week", map[string]string{"w": i(m.Week), "d": i(m.Weekday), "n": i(m.Day)})
	put("ui.top.gold", map[string]string{"n": i(m.Gold)})
	put("ui.staff.title", map[string]string{"n": i(m.StaffCount), "m": i(m.StaffCap)})
	put("ui.today.visitors", map[string]string{"n": i(m.VisitorIndex), "m": i(m.VisitorTotal)})
	put("ui.action.cards", map[string]string{"n": i(m.CardCount), "m": i(m.CardCap)})
	put("ui.action.playing", map[string]string{"n": i(m.PlayPercent)})
	put("ui.dialog.name", map[string]string{"n": lines[m.VisitorNameKey]})
	put("ui.dialog.tell", map[string]string{"n": lines[m.VisitorTellKey]})
	put("ui.dialog.reason", map[string]string{"n": lines["ui.mock.reason"]})
	put("ui.resume.wage", map[string]string{"n": i(m.ResumeWage)})
	put("ui.ledger.customers", map[string]string{"n": i(m.Customers)})
	put("ui.ledger.lost", map[string]string{"a": i(m.LostNoSkill), "b": i(m.LostBusy)})
	put("ui.ledger.revenue", map[string]string{"n": i(m.Revenue)})
	put("ui.ledger.cost", map[string]string{"n": i(m.Cost)})
	put("ui.ledger.event", map[string]string{"n": i(m.EventGold)})
	put("ui.ledger.wages", map[string]string{"n": i(m.Wages)})
	put("ui.ledger.net", map[string]string{"n": i(m.Net)})
	put("ui.ledger.gold", map[string]string{"n": i(m.Gold)})
	put("ui.ledger.leaves", map[string]string{"n": i(m.Leaves)})
	put("ui.news.masthead", map[string]string{"n": i(m.NewsIssue)})
	put("ui.news.item", map[string]string{"n": lines[m.HeadlineKey]})
	put("ui.cards.title", map[string]string{"n": i(m.CardCount), "m": i(m.CardCap)})
	if len(m.Cards) > 0 {
		put("ui.cards.confirm", map[string]string{"n": lines[m.Cards[0].NameKey]})
	}
	put("ui.popup.page", map[string]string{"n": "1", "m": "2"})
	put("ui.title.seed", map[string]string{"n": i(m.Seed)})
	put("ui.ending.profit", map[string]string{"n": i(m.WeekProfit)})
	put("ui.ending.best", map[string]string{"n": lines[m.BestDogKey]})
	put("ui.open.float", map[string]string{"n": i(m.OpenPrice)})
	texts["mock.visitorBreed"] = m.VisitorBreed
	texts["mock.visitorSprite"] = "dog_" + m.VisitorBreed
	texts["mock.resumeBreed"] = lines[m.ResumeBreedKey]
	texts["mock.resumeTrait"] = lines[m.ResumeTraitKey]
	texts["mock.dialogLine"] = Format(lines["visit.applicant"], map[string]string{"n": lines[m.VisitorNameKey]})
	// S7b 静态营业回归图用的逐单订单卡假数据（v2.3、3.6.1）
	put("ui.order.title", map[string]string{"n": "1", "m": "3"})
	texts["mock.orderGuest"] = Format(lines["ui.order.guest"], map[string]string{"n": lines["guest.picky"]})
	texts["mock.orderDrink"] = Format(lines["ui.order.drink"], map[string]string{"n": lines["drink.latte"]})
	for d := 0; d <= 9; d++ {
		texts["mock.digit"+i(d)] = i(d)
	}
	yes := lines["ui.ending.no"]
	if m.SlyRevealed {
		yes = lines["ui.ending.yes"]
	}
	put("ui.ending.sly", map[string]string{"n": yes})

	mock := Mock{
		Texts: texts, N: n, BreedColors: colors,
		ResumeStars: m.ResumeStars, NPCChar: lines["ui.npc."+m.NPC],
		Notes: []string{}, Chains: []string{},
	}
	for _, k := range m.Notes {
		mock.Notes = append(mock.Notes, lines[k])
	}
	for _, k := range m.Chains {
		mock.Chains = append(mock.Chains, lines[k])
	}
	for _, s := range m.Staff {
		status := lines["ui.staff."+s.Status]
		mock.Staff = append(mock.Staff, MockStaff{
			Breed: s.Breed, Name: lines[s.NameKey], Status: status, Mood: s.Mood, Stars: s.Stars,
		})
	}
	for _, x := range m.News {
		mock.News = append(mock.News, MockNews{Tag: x.Tag, Text: lines[x.Key]})
	}
	for _, t := range m.Tells {
		text := lines["ui.handbook.hidden"]
		if t.Seen {
			text = lines[t.Key]
		}
		mock.Tells = append(mock.Tells, MockTell{Text: text, Seen: t.Seen})
	}
	for _, d := range m.LedgerDogs {
		name := lines[d.NameKey]
		mock.LedgerDogs = append(mock.LedgerDogs, MockLedgerDog{
			Name: name, Cups: d.Cups, Revenue: d.Revenue,
			Text: Format(lines["ui.ledger.perDog"], map[string]string{
				"name": name, "a": i(d.Cups), "b": i(d.Revenue),
			}),
		})
	}
	for _, c := range m.Cards {
		mock.Cards = append(mock.Cards, MockCard{
			Name: lines[c.NameKey], Breed: c.Breed, Intent: c.Intent, KeptDay: c.KeptDay,
			IntentText: Format(lines["ui.cards.intent"], map[string]string{"n": i(c.Intent)}),
			KeptText:   Format(lines["ui.cards.kept"], map[string]string{"n": i(c.KeptDay)}),
		})
	}
	return mock
}
