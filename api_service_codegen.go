package main

import (
	"fmt"
	"sort"
	"strings"
)

// generateServiceCode 根据服务配置生成完整的 Go HTTP 服务源码
func generateServiceCode(svc *ApiService) string {
	// 收集用户自定义 import
	userImports := []string{}
	for _, imp := range svc.Imports {
		imp = strings.TrimSpace(imp)
		if imp == "" {
			continue
		}
		imp = strings.Trim(imp, "\"")
		if !isStdImport(imp) {
			userImports = append(userImports, imp)
		}
	}

	// 定义标准库及对应的关键词（用于检测是否被使用）
	// key = import 路径, value = 用于检测的包名（代码中出现的标识符）
	stdImports := map[string]string{
		"encoding/json": "json",
		"fmt":           "fmt",
		"log":           "log",
		"net/http":      "http",
		"os":            "os",
		"strconv":       "strconv",
		"strings":       "strings",
		"time":          "time",
	}

	// 先生成所有代码（不含 import），用于后续检测哪些包被使用
	var body strings.Builder

	// === 环境变量自动读取 ===
	if len(svc.EnvVars) > 0 {
		body.WriteString("// ===== 环境变量（从 os.Getenv 读取） =====\n")
		for _, ev := range svc.EnvVars {
			ev.Key = strings.TrimSpace(ev.Key)
			if ev.Key == "" {
				continue
			}
			// 生成 var envXxx = os.Getenv("KEY")
			varName := "env_" + strings.ReplaceAll(ev.Key, "-", "_")
			varName = strings.ToLower(varName)
			body.WriteString(fmt.Sprintf("var %s = os.Getenv(%q)\n", varName, ev.Key))
		}
		body.WriteString("\n")
	}

	// === 全局变量/初始化代码 ===
	if svc.GlobalCode != "" {
		body.WriteString("// ===== 用户全局代码 =====\n")
		body.WriteString(svc.GlobalCode)
		if !strings.HasSuffix(svc.GlobalCode, "\n") {
			body.WriteString("\n")
		}
		body.WriteString("\n")
	}

	// === CORS 中间件 ===
	body.WriteString("// corsMiddleware 处理跨域\n")
	body.WriteString("func corsMiddleware(next http.Handler) http.Handler {\n")
	body.WriteString("\treturn http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {\n")
	body.WriteString("\t\tw.Header().Set(\"Access-Control-Allow-Origin\", \"*\")\n")
	body.WriteString("\t\tw.Header().Set(\"Access-Control-Allow-Methods\", \"GET, POST, PUT, DELETE, PATCH, OPTIONS\")\n")
	body.WriteString("\t\tw.Header().Set(\"Access-Control-Allow-Headers\", \"Content-Type, Authorization, X-Requested-With\")\n")
	body.WriteString("\t\tif r.Method == \"OPTIONS\" {\n")
	body.WriteString("\t\t\tw.WriteHeader(http.StatusOK)\n")
	body.WriteString("\t\t\treturn\n")
	body.WriteString("\t\t}\n")
	body.WriteString("\t\tnext.ServeHTTP(w, r)\n")
	body.WriteString("\t})\n")
	body.WriteString("}\n\n")

	// === JSON 响应辅助函数 ===
	body.WriteString("// jsonResp 返回 JSON 响应\n")
	body.WriteString("func jsonResp(w http.ResponseWriter, data interface{}, status ...int) {\n")
	body.WriteString("\tw.Header().Set(\"Content-Type\", \"application/json; charset=utf-8\")\n")
	body.WriteString("\tcode := http.StatusOK\n")
	body.WriteString("\tif len(status) > 0 {\n\t\t\tcode = status[0]\n\t\t}\n")
	body.WriteString("\tw.WriteHeader(code)\n")
	body.WriteString("\tjson.NewEncoder(w).Encode(data)\n")
	body.WriteString("}\n\n")

	// === 请求解析辅助函数 ===
	body.WriteString("// parseJSON 解析请求体 JSON\n")
	body.WriteString("func parseJSON(r *http.Request) (map[string]interface{}, error) {\n")
	body.WriteString("\tvar body map[string]interface{}\n")
	body.WriteString("\tif r.Body == nil {\n\t\t\treturn map[string]interface{}{}, nil\n\t\t}\n")
	body.WriteString("\tif err := json.NewDecoder(r.Body).Decode(&body); err != nil {\n")
	body.WriteString("\t\t\tif err.Error() == \"EOF\" {\n\t\t\t\treturn map[string]interface{}{}, nil\n\t\t\t}\n")
	body.WriteString("\t\t\treturn nil, err\n\t\t}\n")
	body.WriteString("\treturn body, nil\n")
	body.WriteString("}\n\n")

	// === 日志中间件 ===
	body.WriteString("// logMiddleware 请求日志\n")
	body.WriteString("func logMiddleware(next http.Handler) http.Handler {\n")
	body.WriteString("\treturn http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {\n")
	body.WriteString("\t\tstart := time.Now()\n")
	body.WriteString("\t\tnext.ServeHTTP(w, r)\n")
	body.WriteString("\t\tlog.Printf(\"%s %s %v\", r.Method, r.URL.Path, time.Since(start))\n")
	body.WriteString("\t})\n")
	body.WriteString("}\n\n")

	// === 用户中间件 ===
	for _, mw := range svc.Middleware {
		mw = strings.TrimSpace(mw)
		if mw == "" {
			continue
		}
		body.WriteString("// 用户中间件\n")
		body.WriteString(mw)
		if !strings.HasSuffix(mw, "\n") {
			body.WriteString("\n")
		}
		body.WriteString("\n")
	}

	// === 路由处理函数 ===
	for _, route := range svc.Routes {
		handlerName := generateHandlerName(route)
		body.WriteString(fmt.Sprintf("// %s - %s %s\n", handlerName, route.Method, route.Path))
		if route.Desc != "" {
			body.WriteString(fmt.Sprintf("// %s\n", route.Desc))
		}
		body.WriteString(fmt.Sprintf("func %s(w http.ResponseWriter, r *http.Request) {\n", handlerName))
		if route.Handler != "" {
			handlerCode := strings.TrimSpace(route.Handler)
			lines := strings.Split(handlerCode, "\n")
			for _, line := range lines {
				if strings.TrimSpace(line) == "" {
					body.WriteString("\n")
				} else {
					body.WriteString("\t" + line + "\n")
				}
			}
		} else {
			body.WriteString(fmt.Sprintf("\tjsonResp(w, map[string]interface{}{\n"))
			body.WriteString(fmt.Sprintf("\t\t\"message\": \"%s %s\",\n", route.Method, route.Path))
			body.WriteString(fmt.Sprintf("\t\t\"success\": true,\n"))
			body.WriteString(fmt.Sprintf("\t\t\"time\":     time.Now().Format(\"2006-01-02 15:04:05\"),\n"))
			body.WriteString(fmt.Sprintf("\t})\n"))
		}
		body.WriteString("}\n\n")
	}

	// === main 函数 ===
	body.WriteString("func main() {\n")
	body.WriteString(fmt.Sprintf("\tport := %d\n", svc.Port))
	body.WriteString(fmt.Sprintf("\tlog.Printf(\"[%%s] API 服务启动，监听 :%%d\", \"%s\", port)\n", escapeStr(svc.Name)))
	body.WriteString("\tmux := http.NewServeMux()\n\n")

	// 注册路由
	for _, route := range svc.Routes {
		handlerName := generateHandlerName(route)
		pattern := route.Path
		if strings.Contains(pattern, ":") {
			parts := strings.Split(pattern, "/")
			for i, p := range parts {
				if strings.HasPrefix(p, ":") {
					parts[i] = ""
				}
			}
			pattern = strings.Join(parts, "/")
			pattern = strings.TrimSuffix(pattern, "/") + "/"
		}
		body.WriteString(fmt.Sprintf("\tmux.HandleFunc(%q, %s)\n", pattern, handlerName))
	}

	body.WriteString("\n\t// 应用中间件\n")
	body.WriteString("\tvar handler http.Handler = mux\n")
	body.WriteString("\thandler = logMiddleware(handler)\n")
	body.WriteString("\thandler = corsMiddleware(handler)\n")
	body.WriteString("\n")

	// 健康检查
	body.WriteString("\t// 健康检查端点\n")
	body.WriteString("\tmux.HandleFunc(\"/health\", func(w http.ResponseWriter, r *http.Request) {\n")
	body.WriteString("\t\tjsonResp(w, map[string]interface{}{\n")
	body.WriteString(fmt.Sprintf("\t\t\t\"service\": \"%s\",\n", escapeStr(svc.Name)))
	body.WriteString("\t\t\t\"status\":  \"healthy\",\n")
	body.WriteString("\t\t\t\"uptime\":  time.Since(time.Now()).String(),\n")
	body.WriteString("\t\t})\n")
	body.WriteString("\t})\n\n")

	// 路由列表
	body.WriteString("\t// 路由列表端点\n")
	body.WriteString("\tmux.HandleFunc(\"/routes\", func(w http.ResponseWriter, r *http.Request) {\n")
	body.WriteString("\t\troutes := []map[string]string{\n")
	for _, route := range svc.Routes {
		body.WriteString(fmt.Sprintf("\t\t\t{\"method\": \"%s\", \"path\": \"%s\", \"desc\": \"%s\"},\n",
			route.Method, route.Path, escapeStr(route.Desc)))
	}
	body.WriteString("\t\t}\n")
	body.WriteString("\t\tjsonResp(w, routes)\n")
	body.WriteString("\t})\n\n")

	body.WriteString("\tsrv := &http.Server{\n")
	body.WriteString("\t\tAddr:         fmt.Sprintf(\":%d\", port),\n")
	body.WriteString("\t\tHandler:      handler,\n")
	body.WriteString("\t\tReadTimeout:  30 * time.Second,\n")
	body.WriteString("\t\tWriteTimeout: 30 * time.Second,\n")
	body.WriteString("\t}\n\n")

	body.WriteString("\tif err := srv.ListenAndServe(); err != nil {\n")
	body.WriteString("\t\tlog.Printf(\"服务启动失败: %v\", err)\n")
	body.WriteString("\t\tos.Exit(1)\n")
	body.WriteString("\t}\n")
	body.WriteString("}\n")

	// === 现在扫描代码，决定哪些 import 需要写入 ===
	codeStr := body.String()

	// 收集需要的标准库 import
	usedStdImports := []string{}
	for impPath, pkgName := range stdImports {
		if isPkgUsedInCode(codeStr, pkgName) {
			usedStdImports = append(usedStdImports, impPath)
		}
	}

	// 收集需要的用户 import（全部写入，保持与界面一致）
	usedUserImports := userImports

	// 排序 import
	sort.Strings(usedStdImports)
	sort.Strings(usedUserImports)

	// === 组装最终代码 ===
	var result strings.Builder
	result.WriteString("package main\n\n")
	result.WriteString("import (\n")
	for _, imp := range usedStdImports {
		result.WriteString(fmt.Sprintf("\t%q\n", imp))
	}
	for _, imp := range usedUserImports {
		result.WriteString(fmt.Sprintf("\t%q\n", imp))
	}
	result.WriteString(")\n\n")
	result.WriteString(codeStr)

	return result.String()
}

// isPkgUsedInCode 检测包名是否在代码中被使用
// 通过搜索 "pkgName." 模式来判断（Go 包调用总是以 包名. 开头）
func isPkgUsedInCode(code string, pkgName string) bool {
	if pkgName == "" {
		return false
	}
	// 搜索 "pkgName." 出现的位置
	target := pkgName + "."
	idx := strings.Index(code, target)
	if idx == -1 {
		return false
	}
	// 确保前面不是字母/数字/下划线（避免匹配到 xxxfmt. 之类）
	if idx > 0 {
		ch := code[idx-1]
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '_' {
			// 前面是标识符字符，可能是误匹配，继续搜索下一个
			rest := code[idx+1:]
			nextIdx := strings.Index(rest, target)
			if nextIdx == -1 {
				return false
			}
			// 递归检查下一个位置
			return isPkgUsedInCode(rest, pkgName)
		}
	}
	return true
}

// importToPkgName 从 import 路径提取包名
// 例如: github.com/gin-gonic/gin → gin
//       github.com/google/uuid → uuid
//       database/sql → sql
func importToPkgName(imp string) string {
	if imp == "" {
		return ""
	}
	// 取最后一段
	parts := strings.Split(imp, "/")
	last := parts[len(parts)-1]
	// 去掉版本号后缀如 v2, v3
	if len(last) > 1 && last[0] == 'v' && last[1] >= '0' && last[1] <= '9' {
		if len(parts) > 1 {
			last = parts[len(parts)-2]
		}
	}
	return last
}

// generateHandlerName 根据路由生成处理函数名
func generateHandlerName(route ApiRoute) string {
	name := route.Path
	name = strings.ReplaceAll(name, "/", "_")
	name = strings.ReplaceAll(name, ":", "")
	name = strings.ReplaceAll(name, "-", "_")
	name = strings.ReplaceAll(name, ".", "_")
	name = strings.Trim(name, "_")

	method := strings.ToLower(route.Method)
	return fmt.Sprintf("handle_%s_%s", method, name)
}

// escapeStr 转义字符串中的特殊字符
func escapeStr(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	return s
}

// isStdImport 判断是否是标准库
func isStdImport(imp string) bool {
	stds := []string{
		"encoding/json", "fmt", "log", "net/http", "os",
		"strconv", "strings", "time", "io", "bytes",
		"context", "errors", "sync", "math", "sort",
		"database/sql", "path/filepath", "regexp",
	}
	for _, s := range stds {
		if imp == s {
			return true
		}
	}
	return false
}

// parseHandlersFromCode 从生成的 main.go 源码中反向解析每个路由的 handler 代码
// 返回 map[handlerName] => handler 代码（去除了缩进）
func parseHandlersFromCode(source string) map[string]string {
	result := make(map[string]string)
	lines := strings.Split(source, "\n")

	i := 0
	for i < len(lines) {
		line := lines[i]
		// 查找 func handle_xxx_yyy(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(line, "func handle_") && strings.Contains(line, "(w http.ResponseWriter, r *http.Request) {") {
			// 提取函数名
			funcName := strings.TrimSpace(strings.TrimPrefix(line, "func "))
			funcName = strings.TrimSuffix(funcName, "(w http.ResponseWriter, r *http.Request) {")
			funcName = strings.TrimSpace(funcName)

			// 收集函数体（直到匹配的 } ）
			i++
			var bodyLines []string
			braceDepth := 1
			for i < len(lines) && braceDepth > 0 {
				bodyLine := lines[i]
				// 统计大括号深度
				for _, ch := range bodyLine {
					if ch == '{' {
						braceDepth++
					} else if ch == '}' {
						braceDepth--
					}
				}
				if braceDepth <= 0 {
					// 这是闭合大括号行，不包含
					break
				}
				bodyLines = append(bodyLines, bodyLine)
				i++
			}

			// 去除每行前的一个 tab 缩进（生成时添加的）
			var handlerCode strings.Builder
			for _, bl := range bodyLines {
				trimmed := strings.TrimPrefix(bl, "\t")
				if trimmed == bl {
					// 可能是空格缩进，尝试去掉
					trimmed = strings.TrimPrefix(bl, "    ")
				}
				handlerCode.WriteString(trimmed)
				handlerCode.WriteString("\n")
			}
			result[funcName] = strings.TrimRight(handlerCode.String(), "\n")
		}
		i++
	}
	return result
}

// parseImportsFromCode 从 main.go 源码中解析 import 语句
// 返回用户自定义的 import 路径列表（排除标准库）
func parseImportsFromCode(source string) []string {
	lines := strings.Split(source, "\n")
	inImportBlock := false
	var imports []string

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		// 检测 import 块开始
		if trimmed == "import (" {
			inImportBlock = true
			continue
		}

		// 单行 import
		if strings.HasPrefix(trimmed, "import ") && !inImportBlock {
			impStr := strings.TrimPrefix(trimmed, "import ")
			impStr = strings.TrimSpace(impStr)
			// 去掉引号
			impStr = strings.Trim(impStr, "\"")
			if impStr != "" && !isStdImport(impStr) {
				imports = append(imports, impStr)
			}
			continue
		}

		if inImportBlock {
			if trimmed == ")" {
				inImportBlock = false
				continue
			}
			// 解析 import 行，可能是：
			//   "fmt"
			//   alias "github.com/pkg/imp"
			//   _ "github.com/pkg/sideeffect"
			impStr := trimmed
			// 去掉注释
			if idx := strings.Index(impStr, "//"); idx >= 0 {
				impStr = strings.TrimSpace(impStr[:idx])
			}
			// 取最后一个引号对中的内容
			firstQuote := strings.Index(impStr, "\"")
			lastQuote := strings.LastIndex(impStr, "\"")
			if firstQuote >= 0 && lastQuote > firstQuote {
				impPath := impStr[firstQuote+1 : lastQuote]
				if impPath != "" && !isStdImport(impPath) {
					imports = append(imports, impPath)
				}
			}
		}
	}
	return imports
}

// syncRoutesFromCode 从 main.go 源码中解析 handler 代码和 import，同步到服务配置中
func syncRoutesFromCode(svc *ApiService, source string) {
	// 同步 import
	parsedImports := parseImportsFromCode(source)
	if len(parsedImports) > 0 {
		svc.Imports = parsedImports
	}

	// 同步路由 handler
	parsed := parseHandlersFromCode(source)
	if len(parsed) == 0 {
		return
	}
	for i := range svc.Routes {
		handlerName := generateHandlerName(svc.Routes[i])
		if code, ok := parsed[handlerName]; ok {
			svc.Routes[i].Handler = code
		}
	}
}
