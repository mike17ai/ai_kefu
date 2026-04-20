package rag

import (
	"strings"
)

// extractJSONField 从简单 JSON 行中提取字段值（避免引入额外依赖）
func extractJSONField(line, field string) string {
	// 查找 "field": "value" 模式
	pattern := `"` + field + `"`
	idx := strings.Index(line, pattern)
	if idx < 0 {
		return ""
	}

	// 跳过字段名和冒号
	rest := line[idx+len(pattern):]
	rest = strings.TrimLeft(rest, " :")

	// 提取值
	if len(rest) == 0 {
		return ""
	}

	if rest[0] == '"' {
		// 字符串值
		rest = rest[1:]
		end := strings.IndexByte(rest, '"')
		if end < 0 {
			return rest
		}
		return unescapeJSON(rest[:end])
	}

	// 非字符串值（数字、布尔等）
	end := strings.IndexAny(rest, ",} \t\n")
	if end < 0 {
		return rest
	}
	return rest[:end]
}

func unescapeJSON(s string) string {
	s = strings.ReplaceAll(s, `\\`, `\`)
	s = strings.ReplaceAll(s, `\"`, `"`)
	s = strings.ReplaceAll(s, `\n`, "\n")
	s = strings.ReplaceAll(s, `\t`, "\t")
	return s
}
