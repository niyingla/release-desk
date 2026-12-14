package sqlscript

import (
	"strings"

	"github.com/xwb1989/sqlparser"
)

// parseSQLForScope 解析库范围检查所需的语法树，兼容服务商初始化中的当前库名表达式。
// 参数 source：单条 SQL 校验副本，兼容处理后的文本仅用于解析。
// 返回：返回解析后的语法树或语法错误，调用方仍须检查全部表引用。
func parseSQLForScope(source string) (sqlparser.Statement, error) {
	// 普通 SQL 沿用解析器，只有解析失败时才尝试兼容旧语法库。
	node, err := sqlparser.Parse(source)
	if err == nil {
		return node, nil
	}
	// 保留字符串词元，确保 DATABASE('参数') 不会被误识别成零参数调用。
	tokens, tokenErr := readSQLTokens(source, true)
	if tokenErr != nil {
		// 保留初次解析的诊断位置，词法失败时没有可靠的替换边界。
		return nil, err
	}
	compat := databaseSubstringForParse(source, tokens)
	if compat == source {
		// 其他不支持的扩展语法仍按现有规则拒绝。
		return nil, err
	}
	// 兼容后仍使用完整语法树，原有语法错误和跨库检查继续生效。
	return sqlparser.Parse(compat)
}

// databaseSubstringForParse 仅为解析器替换 SUBSTRING 的 DATABASE() 首参数。
// 参数 source：原始校验文本，SQL 执行与审计继续使用原来的脚本。
// 参数 tokens：保留字符串和原文结束偏移的词元，注释已由词法器跳过。
// 返回：返回兼容解析的文本，无匹配时返回原文。
func databaseSubstringForParse(source string, tokens []SQLToken) string {
	const databaseCallName = "database"
	var parsed strings.Builder
	previous := 0
	// 旧语法库把 SUBSTRING 和 SUBSTR 的首参数写成列名，只替换完整的无参 DATABASE()。
	for i := 2; i+3 < len(tokens); i++ {
		fn, delimiter := tokens[i-2].Kind, tokens[i+3].Kind
		// 用词元类型匹配函数名，反引号标识符或字符串里的同名文字继续按原样解析。
		// 紧随右括号的逗号或 FROM 表明 DATABASE() 是完整的首参数。
		if (fn != sqlparser.SUBSTRING && fn != sqlparser.SUBSTR) || tokens[i-1].Kind != '(' ||
			tokens[i].Kind != sqlparser.DATABASE || tokens[i+1].Kind != '(' || tokens[i+2].Kind != ')' ||
			(delimiter != ',' && delimiter != sqlparser.FROM) {
			continue
		}
		// DATABASE() 没有表引用，替换为无库前缀的虚拟列不会丢失范围信息。
		// 数值参数、筛选条件和嵌套查询保持原样，继续交给解析器检查。
		start := tokens[i].end - len(databaseCallName)
		parsed.WriteString(source[previous:start])
		parsed.WriteString("__rd_current_database")
		// 此处只跳过无参调用本身，其后的分隔符和 SQL 限定名仍留在校验文本中。
		previous = tokens[i+2].end
	}
	// 在一次遍历中用原文偏移处理多处调用，避免后一次替换被前一次改变的长度影响。
	parsed.WriteString(source[previous:])
	return parsed.String()
}
