package core

import (
	"slices"
	"strconv"
)

// 门口的神秘柴犬（spec 3.12、3.8；ASSUMPTIONS A132）。与 core 同包，见 spec 3.12 的 scripted 说明。

// scriptedDoorShiba 是 spec 3.12 规定的 scripted 入口（传入的 s 已是副本）：
// 晨报首次抽中 EVT_DOOR_SHIBA 时，开始连续 doorShibaDays 天的出现。
func scriptedDoorShiba(s GameState, r *Rng, c *Config) GameState {
	if s.Flags[FlagDoorShibaSeen] != 0 || s.Scripted.DoorShibaDay != 0 {
		return s
	}
	s.Scripted.DoorShibaDay = 1
	s.Scripted.DoorShibaStartDay = s.Day
	setFlagValue(&s, FlagDoorShibaSeen, 1)
	return s
}

// doorShibaDaily：第 2..doorShibaDays 天自动上晨报（当天已由 scriptedTrigger 上过一次，不重复）；
// 最后一天生成柜台访客，加入 Queue 后由 scriptedNewsVisitors 取出并排到面试者之后。
func doorShibaDaily(s *GameState, c *Config) {
	start := s.Scripted.DoorShibaStartDay
	if start == 0 {
		return
	}
	day := s.Day - start + 1
	if day <= 1 {
		return
	}
	if day > c.Balance.DoorShibaDays {
		s.Scripted.DoorShibaDay, s.Scripted.DoorShibaStartDay = 0, 0
		return
	}
	appendNews(s, EvtDoorShiba, TagOpportunity, "")
	if day < c.Balance.DoorShibaDays {
		s.Scripted.DoorShibaDay = day
		return
	}
	s.Scripted.DoorShibaDay, s.Scripted.DoorShibaStartDay = 0, 0
	v := scriptedVisitor(s, ChainDoorShiba, SpriteDogPrefix+string(BreedShiba), LineDoorShiba,
		[]string{OptGiveWater, OptNoThanks}, OptNoThanks)
	s.Queue = append(s.Queue, v)
}

// doorShibaAnswer：选"给它一碗水"招到隐藏员工"门神"；默认 / 过期都结束链条。
func doorShibaAnswer(s *GameState, option string, c *Config) {
	s.Scripted.DoorShibaDay, s.Scripted.DoorShibaStartDay = 0, 0
	if option != OptGiveWater {
		return
	}
	s.Tension = ClampStat(s.Tension+c.Balance.TensionOppAccept, c)
	d := doorShibaDog(s, c)
	recruitFromEvent(s, d, c)
	// joinDog 会把忠诚重置为开局值，入职 / 收名片后都要改回忠诚 100。
	if p := findDogPtr(s, d.ID); p != nil {
		p.Loyalty = c.Balance.DoorShibaLoyalty
	}
	if i := findCard(s, d.ID); i >= 0 {
		s.Cards[i].Dog.Loyalty = c.Balance.DoorShibaLoyalty
	}
}

// doorShibaDog：柴犬、劳模、会全部已解锁饮品且星级为 doorShibaStar，名字来自 lines.json。
func doorShibaDog(s *GameState, c *Config) Dog {
	name := c.Lines[LineDoorShibaName]
	if slices.Contains(s.UsedNames, name) {
		for k := c.Balance.NameSuffixStart; ; k++ {
			cand := name + strconv.Itoa(int(k))
			if !slices.Contains(s.UsedNames, cand) {
				name = cand
				break
			}
		}
	}
	s.UsedNames = append(s.UsedNames, name)
	d := Dog{
		ID: s.NextDogID, Name: name, Breed: BreedShiba, Trait: TraitWorkhorse,
		Shown: Shown(TraitWorkhorse), Mood: c.Balance.StartMood,
		Loyalty: c.Balance.DoorShibaLoyalty, Drinks: unlockedDrinks(s, c),
		ComplaintsLog: []int32{}, AttrMods: []Mod{}, SpeedMods: []Mod{},
	}
	s.NextDogID++
	for _, drink := range d.Drinks {
		d.Stars[DrinkIndex(drink)] = clampI32(c.Balance.DoorShibaStar, 1, c.Balance.MaxStar)
	}
	applyStarBonus(&d, c)
	return d
}
