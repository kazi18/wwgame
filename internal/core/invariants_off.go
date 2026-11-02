//go:build !wwdebug

package core

// 正常构建：不变式检查为空操作（invariants.go）。

const invariantsEnabled = false

func invariantFailed(string) {}
