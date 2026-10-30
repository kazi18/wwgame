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
	ActExpandShop      ActionType = "expandShop"
	ActOpenShop        ActionType = "openShop"
	ActFinishDay       ActionType = "finishDay"
	ActNextDay         ActionType = "nextDay"
)

type Action struct {
	Type           ActionType `json:"type"`
	VisitorID      uint32     `json:"visitorId"`      // answer
	Option         string     `json:"option"`         // answer
	DogID          uint32     `json:"dogId"`          // answer（needDog）/ setShift / investigate / fire
	ApplicantDogID uint32     `json:"applicantDogId"` // hire / keepCard / rejectApplicant
	CardIndex      int32      `json:"cardIndex"`      // inviteCard
	Flag           bool       `json:"flag"`           // setShift：true = 上班；fire：true = 赔偿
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
	ErrAlreadyExpanded = "err.already_expanded"
	ErrNoMoney         = "err.no_money"
	ErrVisitorsPending = "err.visitors_pending"
	ErrNoStaff         = "err.no_staff"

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
)

const (
	EndingComplete = "complete"
	EndingBankrupt = "bankrupt"

	LostNoSkill = "noSkill"
	LostBusy    = "busy"
)
