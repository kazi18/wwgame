// Command checkrules 执行 spec 6.3 B-7 的静态规则检查（go/ast + go/types）。
//
// 检查项（只看非 _test.go 文件，ASSUMPTIONS A41）：
//   - internal/core（含子包）满足 D-1～D-9：禁用的包、math 超越函数、float32、range 遍历 map、
//     非稳定排序、go 语句、channel、panic、包级可变变量；encoding/json 只在 serialize.go；
//     除 detmath.go 和 const 声明外不含 0、1 以外的数字字面量（-1 = 一元负号 + 1）
//   - internal/render、internal/app、cmd/ 不含非 ASCII 字符串字面量
//   - unsafe 只出现在 cmd/wwgame-wasm
//   - 第三方依赖只在 2.1 白名单规定的包里使用；go.mod 的直接依赖只含白名单模块
//   - 分层（铁律 7）：core 只依赖标准库；render 不依赖 app/cmd；app 不依赖 cmd；
//     cmd/wwgame、cmd/wwgame-wasm 不直接依赖 core/render；render/app 不做 IO
//   - minigame/game.js ≤ 300 行
//   - cmd/wwgame 只用 Ebitengine 根包与 inpututil，不调用着色器 / 三角形绘制（2.10）
package main

import (
	"bufio"
	"errors"
	"fmt"
	"go/ast"
	"go/build/constraint"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	modulePath  = "wwgame"
	coreDir     = "internal/core"
	detmathFile = "internal/core/detmath.go"
	serialFile  = "internal/core/serialize.go"
	wasmDir     = "cmd/wwgame-wasm"
	gameJS      = "minigame/game.js"
	gameJSMax   = 300
)

// 第三方模块 → 唯一允许使用它的目录（spec 2.1 依赖白名单）。
var thirdParty = map[string]string{
	"github.com/hajimehoshi/ebiten/v2": "cmd/wwgame",
	"golang.org/x/image":               "tools/bakefont",
	"github.com/tetratelabs/wazero":    "tools/checkwasm",
	"github.com/andybalholm/brotli":    "tools/build",
}

// D-8：internal/core 禁止 import 的标准库（含其子包）。
var coreForbidden = []string{
	"math/rand", "crypto/rand", "time", "os", "io", "net", "syscall",
	"unsafe", "reflect", "sync", "runtime", "fmt",
}

// 2.10：cmd/wwgame 只用 Ebitengine 的窗口、图像上传、绘制一张图、鼠标、键盘。
const ebitenRoot = "github.com/hajimehoshi/ebiten/v2"

var (
	ebitenAllowedPkgs = map[string]bool{ebitenRoot: true, ebitenRoot + "/inpututil": true}
	ebitenForbidden   = map[string]bool{
		"NewShader": true, "DrawRectShader": true, "DrawTrianglesShader": true, "DrawTrianglesShader32": true,
		"DrawTriangles": true, "DrawTriangles32": true,
	}
)

// render / app 禁止的 IO 包（2.2）。
var ioForbidden = []string{"os", "net", "io/ioutil", "syscall"}

// D-2：math 中禁止的超越函数。
var mathForbidden = map[string]bool{
	"Pow": true, "Pow10": true, "Exp": true, "Exp2": true, "Expm1": true,
	"Log": true, "Log2": true, "Log10": true, "Log1p": true, "Logb": true, "Ilogb": true,
	"Sin": true, "Cos": true, "Tan": true, "Sincos": true, "Asin": true, "Acos": true, "Atan": true, "Atan2": true,
	"Sinh": true, "Cosh": true, "Tanh": true, "Asinh": true, "Acosh": true, "Atanh": true,
	"Cbrt": true, "Hypot": true, "Gamma": true, "Lgamma": true,
	"Erf": true, "Erfc": true, "Erfinv": true, "Erfcinv": true,
	"J0": true, "J1": true, "Jn": true, "Y0": true, "Y1": true, "Yn": true, "FMA": true,
}

// detmath.go 只允许用 math 的这几个函数（D-2）。
var detmathAllowed = map[string]bool{"Sqrt": true, "Floor": true, "Ceil": true, "Abs": true}

// D-6：禁止的非稳定排序。
var sortForbidden = map[string]map[string]bool{
	"sort":   {"Slice": true, "Sort": true, "Strings": true, "Ints": true, "Float64s": true},
	"slices": {"Sort": true, "SortFunc": true},
}

// D-9：允许的包级只读查表（"目录:名字"），且包内不得对它赋值。
var readonlyVars = map[string]bool{
	"internal/core:AllDrinks": true,
}

type goFile struct {
	rel        string // 相对仓库根目录，正斜杠
	dir        string
	ast        *ast.File
	fset       *token.FileSet
	constraint constraint.Expr // //go:build 约束；nil = 无
}

// buildTagged：internal/core 中允许带 //go:build 约束的文件（不变式检查的开关，ASSUMPTIONS A97）。
// 类型检查按"不带任何自定义 tag"的构建选取文件，所以 invariants_on.go（wwdebug）不参与类型检查。
var buildTagged = map[string]bool{
	"internal/core/invariants_on.go":  true,
	"internal/core/invariants_off.go": true,
}

// inDefaultBuild：不带任何自定义 tag 时该文件是否参与构建。
func (f goFile) inDefaultBuild() bool {
	return f.constraint == nil || f.constraint.Eval(func(string) bool { return false })
}

func fileConstraint(f *ast.File) constraint.Expr {
	for _, g := range f.Comments {
		if g.Pos() > f.Package {
			break
		}
		for _, cm := range g.List {
			if constraint.IsGoBuild(cm.Text) {
				if e, err := constraint.Parse(cm.Text); err == nil {
					return e
				}
			}
		}
	}
	return nil
}

type checker struct {
	root  string
	fset  *token.FileSet
	files []goFile
	out   []string
}

func main() {
	root, err := findRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, "checkrules:", err)
		os.Exit(2)
	}
	c := &checker{root: root, fset: token.NewFileSet()}
	if err := c.load(); err != nil {
		fmt.Fprintln(os.Stderr, "checkrules:", err)
		os.Exit(2)
	}
	c.checkImports()
	c.checkEbitenAPI()
	c.checkASCII()
	c.checkCore()
	c.checkGoMod()
	c.checkGameJS()
	if len(c.out) > 0 {
		sort.Strings(c.out)
		for _, v := range c.out {
			fmt.Println(v)
		}
		fmt.Printf("checkrules: %d 处违规\n", len(c.out))
		os.Exit(1)
	}
	fmt.Println("checkrules: OK")
}

func (c *checker) report(pos token.Pos, format string, args ...any) {
	p := c.fset.Position(pos)
	rel, err := filepath.Rel(c.root, p.Filename)
	if err != nil {
		rel = p.Filename
	}
	c.out = append(c.out, fmt.Sprintf("%s:%d: %s", filepath.ToSlash(rel), p.Line, fmt.Sprintf(format, args...)))
}

func (c *checker) reportFile(rel, format string, args ...any) {
	c.out = append(c.out, fmt.Sprintf("%s: %s", rel, fmt.Sprintf(format, args...)))
}

func (c *checker) load() error {
	return filepath.WalkDir(c.root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if path != c.root && (strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") ||
				name == "testdata" || name == "node_modules" || name == "build") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(c.root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		f, err := parser.ParseFile(c.fset, path, nil, parser.ParseComments)
		if err != nil {
			return err
		}
		c.files = append(c.files, goFile{rel: rel, dir: pathDir(rel), ast: f, fset: c.fset, constraint: fileConstraint(f)})
		return nil
	})
}

func pathDir(rel string) string {
	if i := strings.LastIndex(rel, "/"); i >= 0 {
		return rel[:i]
	}
	return "."
}

func under(dir, prefix string) bool {
	return dir == prefix || strings.HasPrefix(dir, prefix+"/")
}

func hasPathPrefix(p, prefix string) bool {
	return p == prefix || strings.HasPrefix(p, prefix+"/")
}

func isThirdParty(p string) bool {
	first := p
	if i := strings.Index(p, "/"); i >= 0 {
		first = p[:i]
	}
	return strings.Contains(first, ".")
}

func isModule(p string) bool { return hasPathPrefix(p, modulePath) }

// ---------------------------------------------------------------- imports

func (c *checker) checkImports() {
	for _, f := range c.files {
		for _, spec := range f.ast.Imports {
			p, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				continue
			}
			pos := spec.Pos()
			if p == "unsafe" && f.dir != wasmDir {
				c.report(pos, "unsafe 只允许出现在 %s", wasmDir)
			}
			if isThirdParty(p) {
				allowed := ""
				for mod, dir := range thirdParty {
					if hasPathPrefix(p, mod) {
						allowed = dir
					}
				}
				switch {
				case allowed == "":
					c.report(pos, "第三方依赖 %s 不在白名单（spec 2.1）", p)
				case !under(f.dir, allowed):
					c.report(pos, "第三方依赖 %s 只允许在 %s 中使用", p, allowed)
				}
			}
			c.checkLayer(f, p, pos)
		}
	}
}

func (c *checker) checkLayer(f goFile, p string, pos token.Pos) {
	switch {
	case under(f.dir, coreDir):
		if isThirdParty(p) || (isModule(p) && !hasPathPrefix(p, modulePath+"/"+coreDir)) {
			c.report(pos, "internal/core 只能依赖标准库（2.2），不能 import %s", p)
		}
		for _, bad := range coreForbidden {
			if hasPathPrefix(p, bad) {
				c.report(pos, "internal/core 禁止 import %s（D-1 / D-8）", p)
			}
		}
		if p == "encoding/json" && f.rel != serialFile {
			c.report(pos, "encoding/json 只允许在 %s 中使用（D-8）", serialFile)
		}
	case under(f.dir, "internal/render"):
		if hasPathPrefix(p, modulePath+"/internal/app") || hasPathPrefix(p, modulePath+"/cmd") {
			c.report(pos, "internal/render 不能依赖 %s（2.2）", p)
		}
		c.checkIO(p, pos, "internal/render")
	case under(f.dir, "internal/app"):
		if hasPathPrefix(p, modulePath+"/cmd") {
			c.report(pos, "internal/app 不能依赖 %s（2.2）", p)
		}
		c.checkIO(p, pos, "internal/app")
	case under(f.dir, "cmd/wwgame"), under(f.dir, wasmDir):
		if hasPathPrefix(p, modulePath+"/internal/core") || hasPathPrefix(p, modulePath+"/internal/render") {
			c.report(pos, "平台外壳只能调用 internal/app 的 Host 接口，不能 import %s（2.6）", p)
		}
		if hasPathPrefix(p, ebitenRoot) && !ebitenAllowedPkgs[p] {
			c.report(pos, "cmd/wwgame 只能用 Ebitengine 的窗口、图像、鼠标、键盘，不能 import %s（2.10）", p)
		}
	}
}

// checkEbitenAPI：cmd/wwgame 不得调用 Ebitengine 的着色器 / 三角形绘制（2.10）。
// 这些名字足够特殊，函数（ebiten.NewShader）与方法（img.DrawTriangles）一律按名字判定。
func (c *checker) checkEbitenAPI() {
	for _, f := range c.files {
		if !under(f.dir, "cmd/wwgame") {
			continue
		}
		ast.Inspect(f.ast, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok && ebitenForbidden[sel.Sel.Name] {
				c.report(sel.Pos(), "cmd/wwgame 禁止使用 Ebitengine 的 %s（2.10：只画一张图）", sel.Sel.Name)
			}
			return true
		})
	}
}

func (c *checker) checkIO(p string, pos token.Pos, layer string) {
	for _, bad := range ioForbidden {
		if hasPathPrefix(p, bad) {
			c.report(pos, "%s 禁止 IO，不能 import %s（2.2）", layer, p)
		}
	}
}

// ---------------------------------------------------------------- ASCII

func (c *checker) checkASCII() {
	for _, f := range c.files {
		if !under(f.dir, "internal/render") && !under(f.dir, "internal/app") && !under(f.dir, "cmd") {
			continue
		}
		ast.Inspect(f.ast, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || (lit.Kind != token.STRING && lit.Kind != token.CHAR) {
				return true
			}
			v := lit.Value
			if u, err := strconv.Unquote(lit.Value); err == nil {
				v = u
			}
			if !isASCII(lit.Value) || !isASCII(v) {
				c.report(lit.Pos(), "非 ASCII 字符串字面量（文字应来自 config/lines.json，5.8）")
			}
			return true
		})
	}
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------- core

type srcImporter struct {
	c     *checker
	std   types.Importer
	src   types.Importer
	cache map[string]*types.Package
}

func (im *srcImporter) Import(path string) (*types.Package, error) {
	if pkg, ok := im.cache[path]; ok {
		return pkg, nil
	}
	if isModule(path) {
		dir := strings.TrimPrefix(strings.TrimPrefix(path, modulePath), "/")
		files := im.c.filesIn(dir)
		if len(files) == 0 {
			return nil, errors.New("找不到包 " + path)
		}
		conf := types.Config{Importer: im}
		pkg, err := conf.Check(path, im.c.fset, files, nil)
		if err != nil {
			return nil, err
		}
		im.cache[path] = pkg
		return pkg, nil
	}
	pkg, err := im.std.Import(path)
	if err != nil {
		pkg, err = im.src.Import(path)
	}
	if err == nil {
		im.cache[path] = pkg
	}
	return pkg, err
}

func (c *checker) filesIn(dir string) []*ast.File {
	var out []*ast.File
	for _, f := range c.files {
		if f.dir == dir && f.inDefaultBuild() {
			out = append(out, f.ast)
		}
	}
	return out
}

func (c *checker) checkCore() {
	im := &srcImporter{
		c:     c,
		std:   importer.Default(),
		src:   importer.ForCompiler(c.fset, "source", nil),
		cache: map[string]*types.Package{},
	}
	dirs := map[string]bool{}
	for _, f := range c.files {
		if under(f.dir, coreDir) {
			dirs[f.dir] = true
			if f.constraint != nil && !buildTagged[f.rel] {
				c.reportFile(f.rel, "internal/core 中只有不变式开关文件可以带 //go:build 约束（A97）")
			}
		}
	}
	var sorted []string
	for d := range dirs {
		sorted = append(sorted, d)
	}
	sort.Strings(sorted)
	for _, dir := range sorted {
		files := c.filesIn(dir)
		info := &types.Info{
			Types: map[ast.Expr]types.TypeAndValue{},
			Uses:  map[*ast.Ident]types.Object{},
			Defs:  map[*ast.Ident]types.Object{},
		}
		conf := types.Config{Importer: im, Error: func(err error) {
			c.out = append(c.out, "类型检查失败："+err.Error())
		}}
		_, _ = conf.Check(modulePath+"/"+dir, c.fset, files, info)
		for _, f := range c.files {
			if f.dir == dir {
				c.checkCoreFile(f, info)
			}
		}
		c.checkPackageVars(dir, files, info)
	}
}

func (c *checker) checkCoreFile(f goFile, info *types.Info) {
	isDetmath := f.rel == detmathFile
	var constRanges [][2]token.Pos
	ast.Inspect(f.ast, func(n ast.Node) bool {
		if g, ok := n.(*ast.GenDecl); ok && g.Tok == token.CONST {
			constRanges = append(constRanges, [2]token.Pos{g.Pos(), g.End()})
		}
		return true
	})
	inConst := func(p token.Pos) bool {
		for _, r := range constRanges {
			if p >= r[0] && p < r[1] {
				return true
			}
		}
		return false
	}
	float32Type := types.Universe.Lookup("float32")
	panicObj := types.Universe.Lookup("panic")

	ast.Inspect(f.ast, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.GoStmt:
			c.report(x.Pos(), "禁止 go 语句（D-8）")
		case *ast.ChanType:
			c.report(x.Pos(), "禁止 channel（D-8）")
		case *ast.SendStmt:
			c.report(x.Pos(), "禁止 channel 发送（D-8）")
		case *ast.SelectStmt:
			c.report(x.Pos(), "禁止 select（D-8）")
		case *ast.UnaryExpr:
			if x.Op == token.ARROW {
				c.report(x.Pos(), "禁止 channel 接收（D-8）")
			}
		case *ast.Ident:
			if obj := info.Uses[x]; obj != nil {
				if obj == float32Type {
					c.report(x.Pos(), "禁止 float32（D-3）")
				}
				if obj == panicObj {
					c.report(x.Pos(), "core 禁止 panic（2.5）")
				}
			}
		case *ast.SelectorExpr:
			obj := info.Uses[x.Sel]
			fn, ok := obj.(*types.Func)
			if !ok || fn.Pkg() == nil {
				break
			}
			pkg, name := fn.Pkg().Path(), fn.Name()
			if pkg == "math" {
				if mathForbidden[name] {
					c.report(x.Pos(), "禁止 math.%s，改用 detmath（D-2）", name)
				} else if isDetmath && !detmathAllowed[name] {
					c.report(x.Pos(), "detmath.go 只允许 math.Sqrt / Floor / Ceil / Abs，不能用 math.%s（D-2）", name)
				}
			}
			if sortForbidden[pkg][name] {
				c.report(x.Pos(), "禁止 %s.%s，只用 slices.SortStableFunc / sort.SliceStable（D-6）", pkg, name)
			}
		case *ast.RangeStmt:
			if t := info.TypeOf(x.X); t != nil {
				if _, isMap := t.Underlying().(*types.Map); isMap {
					c.report(x.Pos(), "禁止 range 遍历 map，先 sortedKeys（D-5）")
				}
			}
		case *ast.BasicLit:
			if isDetmath || inConst(x.Pos()) {
				break
			}
			if x.Kind != token.INT && x.Kind != token.FLOAT && x.Kind != token.IMAG {
				break
			}
			v := constant.MakeFromLiteral(x.Value, x.Kind, 0)
			if !(constant.Compare(v, token.EQL, constant.MakeInt64(0)) || constant.Compare(v, token.EQL, constant.MakeInt64(1))) {
				c.report(x.Pos(), "数字字面量 %s：数值应来自 config/*.json（铁律 3）", x.Value)
			}
		}
		return true
	})
}

func (c *checker) checkPackageVars(dir string, files []*ast.File, info *types.Info) {
	allowed := map[types.Object]string{}
	for _, f := range files {
		for _, decl := range f.Decls {
			g, ok := decl.(*ast.GenDecl)
			if !ok || g.Tok != token.VAR {
				continue
			}
			for _, spec := range g.Specs {
				for _, name := range spec.(*ast.ValueSpec).Names {
					if name.Name == "_" {
						continue
					}
					if !readonlyVars[dir+":"+name.Name] {
						c.report(name.Pos(), "禁止包级变量 %s（D-9）", name.Name)
						continue
					}
					if obj := info.Defs[name]; obj != nil {
						allowed[obj] = name.Name
					}
				}
			}
		}
	}
	if len(allowed) == 0 {
		return
	}
	root := func(e ast.Expr) *ast.Ident {
		for {
			switch x := e.(type) {
			case *ast.Ident:
				return x
			case *ast.IndexExpr:
				e = x.X
			case *ast.SelectorExpr:
				e = x.X
			case *ast.StarExpr:
				e = x.X
			case *ast.ParenExpr:
				e = x.X
			default:
				return nil
			}
		}
	}
	mark := func(e ast.Expr) {
		if id := root(e); id != nil {
			if name, ok := allowed[info.Uses[id]]; ok {
				c.report(id.Pos(), "只读查表 %s 不得被修改或取地址（D-9）", name)
			}
		}
	}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.AssignStmt:
				for _, l := range x.Lhs {
					mark(l)
				}
			case *ast.IncDecStmt:
				mark(x.X)
			case *ast.UnaryExpr:
				if x.Op == token.AND {
					mark(x.X)
				}
			}
			return true
		})
	}
}

// ---------------------------------------------------------------- go.mod / game.js

func (c *checker) checkGoMod() {
	f, err := os.Open(filepath.Join(c.root, "go.mod"))
	if err != nil {
		c.reportFile("go.mod", "无法读取：%v", err)
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	inBlock := false
	line := 0
	for sc.Scan() {
		line++
		text := strings.TrimSpace(sc.Text())
		var mod string
		switch {
		case inBlock && text == ")":
			inBlock = false
			continue
		case inBlock:
			mod = text
		case text == "require (":
			inBlock = true
			continue
		case strings.HasPrefix(text, "require "):
			mod = strings.TrimSpace(strings.TrimPrefix(text, "require "))
		default:
			continue
		}
		if mod == "" || strings.HasPrefix(mod, "//") || strings.Contains(mod, "// indirect") {
			continue
		}
		path := strings.Fields(mod)[0]
		if _, ok := thirdParty[path]; !ok {
			c.reportFile(fmt.Sprintf("go.mod:%d", line), "直接依赖 %s 不在白名单（spec 2.1）", path)
		}
	}
}

func (c *checker) checkGameJS() {
	b, err := os.ReadFile(filepath.Join(c.root, gameJS))
	if errors.Is(err, fs.ErrNotExist) {
		return
	}
	if err != nil {
		c.reportFile(gameJS, "无法读取：%v", err)
		return
	}
	n := strings.Count(string(b), "\n")
	if len(b) > 0 && b[len(b)-1] != '\n' {
		n++
	}
	if n > gameJSMax {
		c.reportFile(gameJS, "%d 行，超过 %d 行（2.9）", n, gameJSMax)
	}
}

func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("找不到 go.mod（请在仓库内运行）")
		}
		dir = parent
	}
}
