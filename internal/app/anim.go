package app

// S7 动画（spec 5.7 #1 / #3、5.4；ASSUMPTIONS A148、A156）：
// 按 clockMs 逐帧切换、不做插值缓动；只改 View 里的整数字段，Frame 不分配内存。

import "wwgame/internal/core"

func advance(dtMs int32) {
	f := &st.flow
	v := st.dbg.View
	if !f.hasGame || v == nil {
		return
	}
	l := st.dbg.Layout
	dt := int64(dtMs)

	// #1 访客进出：2 帧走路，walkMs 内从门口切到柜台中央。
	if v.ShowVisitor {
		switch {
		case f.typeChars < 0: // 点击对话框：立即显示全文
			v.TypeChars = -1
			v.VisitorX = l.VisitorCounterX
			f.visitorPhase = vpWaiting
		case f.visitorPhase == vpWalkIn:
			f.visitorMs += dt
			walk := int64(l.Anim.WalkMs)
			if walk <= 0 {
				walk = 600
			}
			if f.visitorMs >= walk {
				f.visitorPhase, f.typeMs = vpTyping, 0
			}
			if l.Anim.WalkFrames > 1 && f.visitorMs >= walk/2 {
				v.VisitorX = l.VisitorCounterX
			} else {
				v.VisitorX = l.VisitorDoorX
			}
		case f.visitorPhase == vpTyping:
			v.VisitorX = l.VisitorCounterX
			f.typeMs += dt
			cps := int64(l.Anim.TypeCps)
			if cps <= 0 {
				cps = 30
			}
			chars := int(f.typeMs * cps / 1000)
			total := runeLen(v.DialogText)
			if chars >= total {
				chars = total
				f.visitorPhase = vpWaiting
			}
			v.TypeChars = chars
		default:
			v.VisitorX = l.VisitorCounterX
			v.TypeChars = -1
		}
	}

	// 营业播放：openSeconds × 1000 毫秒，×2 / ×4 加速；播完自动 finishDay。
	if f.screen == scrOpen {
		f.playMs += dt * int64(f.playSpeed)
		total := int64(l.OpenSeconds) * 1000
		if total <= 0 {
			total = 20000
		}
		ratio := float64(f.playMs) / float64(total)
		if ratio > 1 {
			ratio = 1
		}
		v.PlayRatio = ratio
		if f.playMs >= total {
			applyAction(core.Action{Type: core.ActFinishDay})
		}
	}
}

func runeLen(s string) int {
	n := 0
	for range s {
		n++
	}
	return n
}
