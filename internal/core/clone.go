package core

import (
	"maps"
	"slices"
)

// Clone 深拷贝 GameState（spec 2.5）：所有切片、map 都复制，不与原状态共享底层存储。
// nil 保持 nil、空切片保持空切片，保证 ToJSON 结果与原状态相同。
func (s *GameState) Clone() GameState {
	out := *s
	out.Dogs = cloneEach(s.Dogs, cloneDog)
	out.Cards = cloneEach(s.Cards, func(c Card) Card { c.Dog = cloneDog(c.Dog); return c })
	out.Applicants = cloneEach(s.Applicants, func(a Applicant) Applicant { a.Dog = cloneDog(a.Dog); return a })
	out.Visitors = cloneEach(s.Visitors, cloneVisitor)
	out.BreedM = maps.Clone(s.BreedM)
	out.Effects = slices.Clone(s.Effects)
	out.Cooldowns = maps.Clone(s.Cooldowns)
	out.Today = cloneDayReport(s.Today)
	out.Yesterday = cloneDayReport(s.Yesterday)
	out.Newspaper = cloneEach(s.Newspaper, func(n NewsItem) NewsItem { n.Vars = maps.Clone(n.Vars); return n })
	out.Menu = slices.Clone(s.Menu)
	out.TVNews = cloneEach(s.TVNews, func(n NewsItem) NewsItem { n.Vars = maps.Clone(n.Vars); return n })
	out.History = cloneEach(s.History, func(w WeekReport) WeekReport { w.PerDog = slices.Clone(w.PerDog); return w })
	out.Flags = maps.Clone(s.Flags)
	out.SeenTells = slices.Clone(s.SeenTells)
	out.UsedNames = slices.Clone(s.UsedNames)
	out.Queue = cloneEach(s.Queue, cloneVisitor)
	out.ShiftLog = cloneEach(s.ShiftLog, slices.Clone[[]uint32])
	out.MoodLog = slices.Clone(s.MoodLog)
	out.WeekAcc.PerDog = slices.Clone(s.WeekAcc.PerDog)
	out.Pending = slices.Clone(s.Pending)
	out.Scripted = s.Scripted
	out.Scripted.JailbreakReturn = cloneDog(s.Scripted.JailbreakReturn)
	out.T0Candidates = cloneEach(s.T0Candidates, cloneDog) // v2.4 / S8-b
	return out
}

func cloneVisitor(v Visitor) Visitor {
	v.Vars = maps.Clone(v.Vars)
	v.Options = slices.Clone(v.Options)
	return v
}

// cloneEach 复制切片并对每个元素做深拷贝；nil 保持 nil。
func cloneEach[T any](src []T, f func(T) T) []T {
	if src == nil {
		return nil
	}
	out := make([]T, len(src))
	for i := range src {
		out[i] = f(src[i])
	}
	return out
}

func cloneDog(d Dog) Dog {
	d.Drinks = slices.Clone(d.Drinks)
	d.ComplaintsLog = slices.Clone(d.ComplaintsLog)
	d.AttrMods = slices.Clone(d.AttrMods)
	d.SpeedMods = slices.Clone(d.SpeedMods)
	d.CoffeeSkills = slices.Clone(d.CoffeeSkills)
	d.Career = slices.Clone(d.Career)
	return d
}

func cloneDayReport(r DayReport) DayReport {
	r.PerDog = slices.Clone(r.PerDog)
	r.Leaves = slices.Clone(r.Leaves)
	r.Notes = slices.Clone(r.Notes)
	r.Timeline = slices.Clone(r.Timeline)
	return r
}
