package app

// v2.8：涨薪方案弹窗与违约金悬停提示的 ViewModel 辅助。

import (
	"wwgame/internal/app/screens"
	"wwgame/internal/core"
	"wwgame/internal/render"
)

func penaltyAmount(f *flowState, dogID uint32) float64 {
	for _, p := range f.derived.PoachPenalty {
		if p.DogID == dogID {
			return p.Amount
		}
	}
	return 0
}

func buildRaisePopup(f *flowState, p *screens.Popup, b *viewBuilder, l screens.Layout,
	add func(string, render.Color, int), kv func(string, map[string]string) string) {
	p.Title = f.line("ui.raise.title")
	for i := range f.game.Visitors {
		v := &f.game.Visitors[i]
		if v.ID != f.raiseVisitorID {
			continue
		}
		if d := f.dogByID(v.DogID); d != nil {
			add(kv("ui.raise.current", map[string]string{"n": money(d.ContractWage)}), render.Cream, 1)
			add(kv("ui.raise.expected", map[string]string{
				"n": money(findDerived(f, v.DogID).ExpectedWage),
			}), render.Gray, 1)
		}
		break
	}
	add(f.line("ui.raise.hint"), render.Gray, 1)
	rects := screens.RaiseOptionRects(l)
	opts := st.cfg.Balance.RaisePercentOptions
	for i := 0; i < len(opts) && i < len(rects); i++ {
		key := num(int(opts[i]))
		label := kv("ui.raise.option", map[string]string{
			"p": key, "l": num(int(st.cfg.Balance.RaiseLoyaltyByPercent[key])),
		})
		b.hit("raise.opt:"+key, label, rects[i],
			core.Action{Type: core.ActRaiseChoice, VisitorID: f.raiseVisitorID, RaisePercent: opts[i]})
	}
	popupButtons(f, b, l, [][2]string{
		{"raise.refuse", "ui.raise.refuse"},
		{"popup.back", "ui.popup.back"},
	}, []core.Action{
		{Type: core.ActAnswer, VisitorID: f.raiseVisitorID, Option: core.OptRaiseRefuse}, {},
	})
}
