package main

import (
	"fmt"
	"strings"
)

// generateServiceCode 根据服务配置生成完整的 Go HTTP 服务源码
func generateServiceCode(svc *ApiService) string {
	var buf strings.Builder

	// === package 和 import ===
	buf.WriteString("package main\n\n")
	buf.WriteString("import (\n")
	buf.WriteString("\t\"encoding/json\"\n")
	buf.WriteString("\t\"fmt\"\n")
	buf.WriteString("\t\"log\"\n")
	buf.WriteString("\t\"net/http\"\n")
	buf.WriteString("\t\"os\"\n")
	buf.WriteString("\t\"strconv\"\n")
	buf.WriteString("\t\"strings\"\n")
	buf.WriteString("\t\"time\"\n")

	// 用户自定义 import
	for _, imp := range svc.Imports {
		imp = strings.TrimSpace(imp)
		if imp == "" {
			continue
		}
		// 去掉可能的引号
		imp = strings.Trim(imp, "\"")
		// 跳过已添加的标准库
		if isStdImport(imp) {
			continue
		}
		buf.WriteString(fmt.Sprintf("\t%q\n", imp))
	}
	buf.WriteString(")\n\n")

	// === 全局变量/初始化代码 ===
	if svc.GlobalCode != "" {
		buf.WriteString("// ===== 用户全局代码 =====\n")
		buf.WriteString(svc.GlobalCode)
		if !strings.HasSuffix(svc.GlobalCode, "\n") {
			buf.WriteString("\n")
		}
		buf.WriteString("\n")
	}

	// === CORS 中间件 ===
	buf.WriteString("// corsMiddleware 处理跨域\n")
	buf.WriteString("func corsMiddleware(next http.Handler) http.Handler {\n")
	buf.WriteString("\treturn http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {\n")
	buf.WriteString("\t\tw.Header().Set(\"Access-Control-Allow-Origin\", \"*\")\n")
	buf.WriteString("\t\tw.Header().Set(\"Access-Control-Allow-Methods\", \"GET, POST, PUT, DELETE, PATCH, OPTIONS\")\n")
	buf.WriteString("\t\tw.Header().Set(\"Access-Control-Allow-Headers\", \"Content-Type, Authorization, X-Requested-With\")\n")
	buf.WriteString("\t\tif r.Method == \"OPTIONS\" {\n")
	buf.WriteString("\t\t\tw.WriteHeader(http.StatusOK)\n")
	buf.WriteString("\t\t\treturn\n")
	buf.WriteString("\t\t}\n")
	buf.WriteString("\t\tnext.ServeHTTP(w, r)\n")
	buf.WriteString("\t})\n")
	buf.WriteString("}\n\n")

	// === JSON 响应辅助函数 ===
	buf.WriteString("// jsonResp 返回 JSON 响应\n")
	buf.WriteString("func jsonResp(w http.ResponseWriter, data interface{}, status ...int) {\n")
	buf.WriteString("\tw.Header().Set(\"Content-Type\", \"application/json; charset=utf-8\")\n")
	buf.WriteString("\tcode := http.StatusOK\n")
	buf.WriteString("\tif len(status) > 0 {\n\t\t\tcode = status[0]\n\t\t}\n")
	buf.WriteString("\tw.WriteHeader(code)\n")
	buf.WriteString("\tjson.NewEncoder(w).Encode(data)\n")
	buf.WriteString("}\n\n")

	// === 请求解析辅助函数 ===
	buf.WriteString("// parseJSON 解析请求体 JSON\n")
	buf.WriteString("func parseJSON(r *http.Request) (map[string]interface{}, error) {\n")
	buf.WriteString("\tvar body map[string]interface{}\n")
	buf.WriteString("\tif r.Body == nil {\n\t\t\treturn map[string]interface{}{}, nil\n\t\t}\n")
	buf.WriteString("\tif err := json.NewDecoder(r.Body).Decode(&body); err != nil {\n")
	buf.WriteString("\t\t\tif err.Error() == \"EOF\" {\n\t\t\t\treturn map[string]interface{}{}, nil\n\t\t\t}\n")
	buf.WriteString("\t\t\treturn nil, err\n\t\t}\n")
	buf.WriteString("\treturn body, nil\n")
	buf.WriteString("}\n\n")

	// === 日志中间件 ===
	buf.WriteString("// logMiddleware 请求日志\n")
	buf.WriteString("func logMiddleware(next http.Handler) http.Handler {\n")
	buf.WriteString("\treturn http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {\n")
	buf.WriteString("\t\tstart := time.Now()\n")
	buf.WriteString("\t\tnext.ServeHTTP(w, r)\n")
	buf.WriteString("\t\tlog.Printf(\"%s %s %v\", r.Method, r.URL.Path, time.Since(start))\n")
	buf.WriteString("\t})\n")
	buf.WriteString("}\n\n")

	// === 用户中间件 ===
	for _, mw := range svc.Middleware {
		mw = strings.TrimSpace(mw)
		if mw == "" {
			continue
		}
		buf.WriteString("// 用户中间件\n")
		buf.WriteString(mw)
		if !strings.HasSuffix(mw, "\n") {
			buf.WriteString("\n")
		}
		buf.WriteString("\n")
	}

	// === 路由处理函数 ===
	for _, route := range svc.Routes {
		handlerName := generateHandlerName(route)
		buf.WriteString(fmt.Sprintf("// %s - %s %s\n", handlerName, route.Method, route.Path))
		if route.Desc != "" {
			buf.WriteString(fmt.Sprintf("// %s\n", route.Desc))
		}
		buf.WriteString(fmt.Sprintf("func %s(w http.ResponseWriter, r *http.Request) {\n", handlerName))
		// 写入用户处理代码
		if route.Handler != "" {
			handlerCode := strings.TrimSpace(route.Handler)
			// 确保代码缩进正确
			lines := strings.Split(handlerCode, "\n")
			for _, line := range lines {
				if strings.TrimSpace(line) == "" {
					buf.WriteString("\n")
				} else {
					buf.WriteString("\t" + line + "\n")
				}
			}
		} else {
			// 默认处理
			buf.WriteString(fmt.Sprintf("\tjsonResp(w, map[string]interface{}{\n"))
			buf.WriteString(fmt.Sprintf("\t\t\"message\": \"%s %s\",\n", route.Method, route.Path))
			buf.WriteString(fmt.Sprintf("\t\t\"success\": true,\n"))
			buf.WriteString(fmt.Sprintf("\t\t\"time\":     time.Now().Format(\"2006-01-02 15:04:05\"),\n"))
			buf.WriteString(fmt.Sprintf("\t})\n"))
		}
		buf.WriteString("}\n\n")
	}

	// === main 函数 ===
	buf.WriteString("func main() {\n")
	buf.WriteString(fmt.Sprintf("\tport := %d\n", svc.Port))
	buf.WriteString(fmt.Sprintf("\tlog.Printf(\"[%%s] API 服务启动，监听 :%%d\", \"%s\", port)\n", svc.Name))
	buf.WriteString("\tmux := http.NewServeMux()\n\n")

	// 注册路由
	for _, route := range svc.Routes {
		handlerName := generateHandlerName(route)
		pattern := route.Path
		// net/http 的 ServeMux 支持 path 前缀匹配
		// 对于带参数的路径如 /api/users/:id，需要转换为 /api/users/
		// 但我们用自己实现的路由匹配
		if strings.Contains(pattern, ":") {
			// 使用通配符模式
			parts := strings.Split(pattern, "/")
			for i, p := range parts {
				if strings.HasPrefix(p, ":") {
					parts[i] = ""
				}
			}
			pattern = strings.Join(parts, "/")
			// 去掉末尾多余斜杠
			pattern = strings.TrimSuffix(pattern, "/") + "/"
		}
		buf.WriteString(fmt.Sprintf("\tmux.HandleFunc(%q, %s)\n", pattern, handlerName))
	}

	buf.WriteString("\n\t// 应用中间件\n")
	buf.WriteString("\tvar handler http.Handler = mux\n")
	buf.WriteString("\thandler = logMiddleware(handler)\n")
	buf.WriteString("\thandler = corsMiddleware(handler)\n")
	buf.WriteString("\n")

	// 健康检查
	buf.WriteString("\t// 健康检查端点\n")
	buf.WriteString("\tmux.HandleFunc(\"/health\", func(w http.ResponseWriter, r *http.Request) {\n")
	buf.WriteString("\t\tjsonResp(w, map[string]interface{}{\n")
	buf.WriteString(fmt.Sprintf("\t\t\t\"service\": \"%s\",\n", escapeStr(svc.Name)))
	buf.WriteString("\t\t\t\"status\":  \"healthy\",\n")
	buf.WriteString("\t\t\t\"uptime\":  time.Since(time.Now()).String(),\n")
	buf.WriteString("\t\t})\n")
	buf.WriteString("\t})\n\n")

	// 路由列表
	buf.WriteString("\t// 路由列表端点\n")
	buf.WriteString("\tmux.HandleFunc(\"/routes\", func(w http.ResponseWriter, r *http.Request) {\n")
	buf.WriteString("\t\troutes := []map[string]string{\n")
	for _, route := range svc.Routes {
		buf.WriteString(fmt.Sprintf("\t\t\t{\"method\": \"%s\", \"path\": \"%s\", \"desc\": \"%s\"},\n",
			route.Method, route.Path, escapeStr(route.Desc)))
	}
	buf.WriteString("\t\t}\n")
	buf.WriteString("\t\tjsonResp(w, routes)\n")
	buf.WriteString("\t})\n\n")

	buf.WriteString("\tsrv := &http.Server{\n")
	buf.WriteString("\t\tAddr:         fmt.Sprintf(\":%d\", port),\n")
	buf.WriteString("\t\tHandler:      handler,\n")
	buf.WriteString("\t\tReadTimeout:  30 * time.Second,\n")
	buf.WriteString("\t\tWriteTimeout: 30 * time.Second,\n")
	buf.WriteString("\t}\n\n")

	buf.WriteString("\tif err := srv.ListenAndServe(); err != nil {\n")
	buf.WriteString("\t\tlog.Printf(\"服务启动失败: %%v\", err)\n")
	buf.WriteString("\t\tos.Exit(1)\n")
	buf.WriteString("\t}\n")
	buf.WriteString("}\n")

	return buf.String()
}

// generateHandlerName 根据路由生成处理函数名
func generateHandlerName(route ApiRoute) string {
	// 将路径转换为合法的函数名
	// /api/users/:id -> handle_api_users_id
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
