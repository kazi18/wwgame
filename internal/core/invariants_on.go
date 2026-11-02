//go:build wwdebug

package core

// -tags wwdebug：启用不变式检查（invariants.go）。本文件不参与 checkrules 的类型检查（A97）。

const invariantsEnabled = true

func invariantFailed(msg string) { panic(msg) }
