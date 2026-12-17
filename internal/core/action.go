package core

// 玩家操作（spec 4.2）。

type ActionType string

const (
	ActAnswer          ActionType = "answer"
	ActHire            ActionType = "hire"
	ActKeepCard        ActionType = "keepCard"
	ActRejectApplicant ActionType = "rejectApplicant"
	ActSetShift        ActionType = "setShift"
	ActInvestigate     ActionType = "investigate"
	ActFire            ActionType = "fire"
	ActInviteCard      ActionType = "inviteCard"
	ActDiscardCard     ActionType = "discardCard"
	ActOpenShop        ActionType = "openShop"
	ActFinishDay       ActionType = "finishDay"
	ActNextDay         ActionType = "nextDay"
	ActServe           ActionType = "serve"    // v2.3：open 阶段逐单指派（3.6.1）
	ActT0Start         ActionType = "t0Start"  // v2.4 / S8-b：生成开局招聘候选
	ActT0Hire          ActionType = "t0Hire"   // v2.4 / S8-b：选聘 1 只候选
	ActT0Skip          ActionType = "t0Skip"   // v2.4 / S8-b：不选
	ActShopBuy         ActionType = "shopBuy"  // v2.5 / S10-B：老王特殊商店购买
	ActMenuInit        ActionType = "menuInit" // v2.7：读档 / 新局初始化默认菜单
	ActToggleMenu      ActionType = "toggleMenu"
	ActOfferWage       ActionType = "offerWage"
	ActReport          ActionType = "report"
	ActRaiseChoice     ActionType = "raiseChoice" // v2.8：4 档涨薪比例
)

type Action struct {
	Type           ActionType `json:"type"`
	VisitorID      uint32     `json:"visitorId"`      // answer
	Option         string     `json:"option"`         // answer
	DogID          uint32     `json:"dogId"`          // answer（needDog）/ setShift / investigate / fire
	ApplicantDogID uint32     `json:"applicantDogId"` // hire / keepCard / rejectApplicant
	CardDogID      uint32     `json:"cardDogId"`      // inviteCard / discardCard（按 DogID 定位，不用下标，3.8）
	OrderIndex     int32      `json:"orderIndex"`     // serve：Today.Timeline 的订单下标（v2.3、3.6.1）
	ShopItem       int32      `json:"shopItem"`       // shopBuy：0 宣传 / 1 扩编（v2.5、3.8.2）
	Flag           bool       `json:"flag"`           // setShift：true = 上班；fire：true = 赔偿
	OfferWage      float64    `json:"offerWage"`      // offerWage：玩家开出的合同周薪
	CoffeeID       string     `json:"coffeeId"`       // toggleMenu：菜单咖啡 ID
	RaisePercent   float64    `json:"raisePercent"`   // raiseChoice：涨薪百分比
}

// Reason.Key 的取值（config/lines.json 的文本键，4.2）。
const (
	ErrNotImplemented  = "err.not_implemented"
	ErrWrongPhase      = "err.wrong_phase"
	ErrNoVisitor       = "err.no_visitor"
	ErrBadOption       = "err.bad_option"
	ErrNeedDog         = "err.need_dog"
	ErrNotToday        = "err.not_today"
	ErrStaffFull       = "err.staff_full"
	ErrCardsFull       = "err.cards_full"
	ErrNoDog           = "err.no_dog"
	ErrOnLeave         = "err.on_leave"
	ErrNotStarted      = "err.not_started"
	ErrNoEvidence      = "err.no_evidence"
	ErrLastDog         = "err.last_dog"
	ErrNoCard          = "err.no_card"
	ErrVisitorsPending = "err.visitors_pending"
	ErrNoStaff         = "err.no_staff"
	ErrNoSkill         = "err.no_skill" // v2.3 serve：狗不会做该饮品 / 不当班
	ErrNoCups          = "err.no_cups"  // v2.5 / S10-B：今日制作次数已用尽
	ErrMenuFull        = "err.menu_full"
	ErrMenuSkill       = "err.menu_skill"
	ErrMenuLocked      = "err.menu_locked"
	ErrMenuEmpty       = "err.menu_empty"
	ErrOfferBad        = "err.offer_bad"

	// VarPendingCount 是 err.visitors_pending 的变量名 {n}。
	VarPendingCount = "n"
)

// Visitor.Kind 的取值（4.1；notice 见 ASSUMPTIONS A35）。
const (
	VisitorApplicant = "applicant"
	VisitorRaise     = "raise"
	VisitorPoach     = "poach"
	VisitorResign    = "resign"
	VisitorTopSeller = "topSeller"
	VisitorUnion     = "union"
	VisitorCrisis    = "crisis"
	VisitorEvent     = "event"
	VisitorNotice    = "notice"
	VisitorScripted  = "scripted" // scripted 事件链生成的访客（A135）
)

// 非事件访客的选项文本键（ASSUMPTIONS A35）。每组最后一个为默认选项。
const (
	OptHire           = "opt.hire"
	OptKeepCard       = "opt.keep_card"
	OptReject         = "opt.reject"
	OptRaiseAccept    = "opt.raise_accept"
	OptRaiseRefuse    = "opt.raise_refuse"
	OptPoachRetain    = "opt.poach_retain"
	OptPoachFarewell  = "opt.poach_farewell"
	OptTopKeep        = "opt.top_keep"
	OptTopRelease     = "opt.top_release"
	OptUnionNegotiate = "opt.union_negotiate"
	OptUnionResist    = "opt.union_resist"
	OptConfirm        = "opt.confirm"
	OptOK             = "opt.ok"
	OptGiveWater      = "opt.give_water"
	OptNoThanks       = "opt.no_thanks"
	OptJBHarbor       = "opt.jb_harbor"
	OptJBReport       = "opt.jb_report"
	OptJBSurrender    = "opt.jb_surrender"
	OptReport         = "opt.report"
	OptOfferAccept    = "ui.offer.accept"
	OptOfferDecline   = "ui.offer.decline"
	OptOfferMinus     = "ui.offer.minus"
	OptOfferPlus      = "ui.offer.plus"
)

const (
	EndingComplete = "complete"
	EndingBankrupt = "bankrupt"

	LostNoSkill = "noSkill"
	LostBusy    = "busy"
	LostLeft    = "left" // v2.7：越狱狗被认出后当天客人离开
)

// 访客台词键、账本备注键（config/lines.json）、立绘、标记（ASSUMPTIONS A80、A81）。
const (
	LineApplicant     = "visit.applicant"
	LineRaise         = "visit.raise"
	LinePoach         = "visit.poach"
	LineResign        = "visit.resign"
	LineTopSeller     = "visit.top_seller"
	LineUnion         = "visit.union"
	LineCrisis        = "visit.crisis"
	LineDoorShiba     = "visit.door_shiba"
	LineJBPolice      = "visit.jailbreak_police"
	LineJBSpotPolice  = "visit.jailbreak_spot_police"
	LineDoorShibaName = "dog.door_shiba"

	NoteCardExpired    = "note.card_expired"
	NoteCardDeclined   = "note.card_declined"
	NoteRecruitToCard  = "note.recruit_to_card"
	NoteRecruitLeft    = "note.recruit_left"
	NoteFiredPaid      = "note.fired_paid"
	NoteFiredUnpaid    = "note.fired_unpaid"
	NoteStrike         = "note.strike"
	NoteDogLeft        = "note.dog_left"
	NoteCrisis         = "note.crisis"
	NoteCrisisResolved = "note.crisis_resolved"
	NoteSlyRevealed    = "note.sly_revealed"
	NoteEventExpired   = "note.event_expired"
	NoteRomanceBreakup = "note.romance_breakup"
	NoteJBFined        = "note.jailbreak_fined"
	NoteJBBounty       = "note.jailbreak_bounty"
	NoteJBSurrender    = "note.jailbreak_surrender"
	NoteJBReturn       = "note.jailbreak_return"
	NoteOfferDeclined  = "note.offer_declined"
	NoteOfferAccepted  = "note.offer_accepted"
	NoteReportTrue     = "note.report_true"
	NoteReportFalse    = "note.report_false"
	NoteJBSpot         = "note.jailbreak_spot"
	NotePoachPenalty   = "note.poach_penalty"

	NewsUnionFlyer = "EVT_UNION_FLYER"
	NewsJBPolice   = "EVT_JAILBREAK_POLICE"
	NewsJBSpot     = "EVT_JAILBREAK_SPOT"
	NewsCoffeeHot  = "EVT_COFFEE_HOT"

	SpriteDogPrefix   = "dog:"
	SpriteFoxHunter   = "npc_fox_hunter" // 立绘 id 与 5.6、4.4 一致（ASSUMPTIONS A121）
	SpriteUnionRep    = "npc_union_rep"
	SpriteAccountant  = "npc_owl_accountant"
	SpritePolice      = "npc_police"
	VarName           = "name"
	FlagGoodShop      = "good_shop"
	FlagSlyRevealed   = "sly_revealed"
	FlagStrike        = "strike"
	FlagRomanceActive = "romance_active"
	FlagDoorShibaSeen = "door_shiba_seen"
	FlagUnionFlyer    = "union_flyer"
	FlagJBSeen        = "jailbreak_seen"
	FlagJBHired       = "jailbreak_hired"
	FlagJBWeek        = "jailbreak_week"
)

// LineKeys 列出内核会写入状态的全部文本键（config_test 校验它们都在 lines.json 中）。
func LineKeys() []string {
	return []string{
		LineApplicant, LineRaise, LinePoach, LineResign, LineTopSeller, LineUnion, LineCrisis,
		NoteCardExpired, NoteCardDeclined, NoteRecruitToCard, NoteRecruitLeft, NoteFiredPaid, NoteFiredUnpaid,
		NoteStrike, NoteDogLeft, NoteCrisis, NoteCrisisResolved, NoteSlyRevealed, NoteEventExpired,
		LineDoorShiba, LineJBPolice, LineDoorShibaName,
		OptGiveWater, OptNoThanks, OptJBHarbor, OptJBReport, OptJBSurrender,
		NoteRomanceBreakup, NoteJBFined, NoteJBBounty, NoteJBSurrender, NoteJBReturn,
		NoteOfferDeclined, NoteOfferAccepted, NoteReportTrue, NoteReportFalse, NoteJBSpot,
		NotePoachPenalty,
		OptReport, OptOfferAccept, OptOfferDecline, OptOfferMinus, OptOfferPlus,
		LineJBSpotPolice,
		"evt.union_flyer.title", "evt.jailbreak_police.title",
		"evt.jailbreak_spot.title", "evt.coffee_hot.title",
	}
}
