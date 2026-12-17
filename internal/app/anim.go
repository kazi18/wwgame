package app

// S8 的 8 种动画（spec 5.7、ASSUMPTIONS A182–A187）：
// 全部按毫秒逐帧切换、不做插值缓动；只改 View 里预格式化好的字段，Frame 不分配内存。
// #1 访客进出 / #2 说话帧 / #3 打字机 / #4 逐单客人 / #5 出品飘字 /
// #6 金币滚动 / #7 弹窗落下 / #8 打烊分步叠加。

func advance(dtMs int32) {
	f := &st.flow
	v := st.dbg.View
	if !f.hasGame || v == nil {
		return
	}
	l := st.dbg.Layout
	a := l.Anim
	dt := int64(dtMs)
	// 猫爪及晨报主播共用已有的走路周期时钟，不增动画配置或存档字段。
	if a.WalkMs > 0 {
		v.AmbientFrame = int(st.clockMs/int64(a.WalkMs)) % 2
	}

	// 画面 / 弹窗 / 订单切换时重置各自的计时器（UI 状态，不进存档）。
	if v.Screen != f.lastScreen {
		f.lastScreen = v.Screen
		f.closeMs, f.closeStep = 0, 0
	}
	if f.popup != f.lastPopup {
		f.lastPopup = f.popup
		f.popupMs, f.popupStep = 0, 0
	}
	if v.Screen == scrOpen && v.OrderIdx != f.lastOrderIdx {
		f.lastOrderIdx = v.OrderIdx
		f.customerMs, f.floatMs = 0, 0
		f.floatDone = false
	}

	// #1 访客进出 + #2 说话帧 + #3 打字机
	if v.ShowVisitor {
		walk := int64(a.WalkMs)
		if walk <= 0 {
			walk = 600
		}
		switch {
		case f.typeChars < 0: // 点击对话框：立即显示全文
			v.TypeChars = -1
			v.VisitorX = l.VisitorCounterX
			f.visitorPhase = vpWaiting
			f.visitorFrame = 0
		case f.visitorPhase == vpWalkIn:
			f.visitorMs += dt
			if f.visitorMs >= walk {
				f.visitorPhase, f.typeMs, f.talkMs = vpTyping, 0, 0
			}
			if a.WalkFrames > 1 && f.visitorMs >= walk/2 {
				v.VisitorX = l.VisitorCounterX
				f.visitorFrame = 1
			} else {
				v.VisitorX = l.VisitorDoorX
				f.visitorFrame = 0
			}
		case f.visitorPhase == vpTyping:
			v.VisitorX = l.VisitorCounterX
			f.typeMs += dt
			f.talkMs += dt
			cps := int64(a.TypeCps)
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
			talkStep := int64(a.TalkFrameMs)
			if talkStep <= 0 {
				talkStep = 150
			}
			f.visitorFrame = 2 + int(f.talkMs/talkStep)%2 // 说话 2 帧
		case f.visitorPhase == vpWalkOut:
			f.leaveMs += dt
			v.VisitorX = l.VisitorDoorX
			f.visitorFrame = 1
			if f.leaveMs >= walk/2 {
				f.visitorPhase, f.visitorMs, f.leaveMs = vpWalkIn, 0, 0
			}
		default:
			v.VisitorX = l.VisitorCounterX
			v.TypeChars = -1
			f.visitorFrame = 0
		}
		v.VisitorFrame = f.visitorFrame
	}

	// #4：同一位近景顾客沿已配置的时长逐帧入场；流失者在中点转身（A248）。
	if v.Screen == scrOpen && v.CustomerShow && !v.OrderDone {
		f.customerMs += dt
		walk := int64(a.WalkMs)
		if walk <= 0 {
			walk = 600
		}
		frames := a.WalkFrames
		if frames <= 0 {
			frames = 2
		}
		stepMs := walk / int64(frames)
		if stepMs <= 0 {
			stepMs = 1
		}
		v.CustomerFrame = int(f.customerMs/stepMs) % frames
		half := (l.VisitorDoorX + l.VisitorCounterX) / 2
		v.CustomerTurn = v.CustomerLost && f.customerMs >= walk/2
		switch {
		case v.CustomerLost && f.customerMs >= walk:
			v.CustomerShow = false
		case f.customerMs >= walk:
			v.CustomerX = l.VisitorCounterX
		case f.customerMs >= walk/2:
			v.CustomerX = half
		default:
			v.CustomerX = l.VisitorDoorX
		}
	} else {
		v.CustomerShow = false
	}

	// #5 出品飘字：floatMs 内上移 floatPx（总位移，分 4 步）
	if v.FloatShow && !f.floatDone {
		f.floatMs += dt
		total := int64(a.FloatMs)
		if total <= 0 {
			total = 500
		}
		steps := 4
		step := int(f.floatMs * int64(steps) / total)
		if step > steps {
			step = steps
		}
		v.FloatY = -a.FloatPx * step / steps
		if f.floatMs >= total {
			f.floatDone, v.FloatShow = true, false
		}
	} else if f.floatDone {
		v.FloatShow = false
	}

	// #6 金币滚动：只按步号取 buildView 预格式化的字符串
	if len(v.GoldSteps) > 0 {
		f.goldMs += dt
		total := int64(a.GoldMs)
		if total <= 0 {
			total = 500
		}
		n := len(v.GoldSteps)
		step := int(f.goldMs * int64(n) / total)
		if step >= n {
			step = n - 1
		}
		v.GoldText = v.GoldSteps[step]
	}

	// #7 弹窗落下：popupMs 内 popupSteps 步从上方落到居中
	if v.Popup != nil {
		f.popupMs += dt
		total := int64(a.PopupMs)
		if total <= 0 {
			total = 200
		}
		steps := a.PopupSteps
		if steps <= 0 {
			steps = 4
		}
		f.popupStep = int(f.popupMs * int64(steps) / total)
		if f.popupStep > steps {
			f.popupStep = steps
		}
		v.PopupOffset = -(steps - f.popupStep) * l.LineHeight / 2
	} else {
		v.PopupOffset = 0
	}

	// 完美饮品小动画：按配置周期循环 4 帧（0 分配）。
	if v.Popup != nil && v.Popup.Perfect != nil {
		period := int64(a.PerfectMs)
		if period <= 0 {
			period = 1200
		}
		v.Popup.Perfect.Phase = int(st.clockMs*4/period) % 4
	}

	// #8 打烊：closeMs 内 closeSteps 步增加夜色棋盘覆盖率
	if v.Screen == scrEvening {
		f.closeMs += dt
		total := int64(a.CloseMs)
		if total <= 0 {
			total = 400
		}
		steps := a.CloseSteps
		if steps <= 0 {
			steps = 4
		}
		f.closeStep = int(f.closeMs * int64(steps) / total)
		if f.closeStep > steps {
			f.closeStep = steps
		}
		v.CloseStep = f.closeStep
	}
}

func runeLen(s string) int {
	n := 0
	for range s {
		n++
	}
	return n
}
