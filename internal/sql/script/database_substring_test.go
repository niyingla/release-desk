package sqlscript

import (
	"strings"
	"testing"
)

// TestDatabaseSubstringPreservesInitializationSQL 核对服务商初始化常用写法的解析和原文保留。
// 参数 t：测试上下文；仅调用本地 SQL 拆分与校验。
func TestDatabaseSubstringPreservesInitializationSQL(t *testing.T) {
	source := "-- 按当前分库初始化\n" +
		"INSERT INTO rules (tenant_id, code, label) " +
		"SELECT CAST(SUBSTRING(DATABASE(), 3) AS UNSIGNED), 71, '留资组件失效' FROM DUAL " +
		"WHERE DATABASE() REGEXP '^sp[1-9][0-9]*$' AND NOT EXISTS " +
		"(SELECT 1 FROM rules WHERE tenant_id = CAST(SUBSTRING(DATABASE(), 3) AS UNSIGNED) AND code = 71)"
	for _, statement := range []string{
		source,
		"SELECT SUBSTRING ( DaTaBaSe /* 说明 */ ( /* 当前库 */ ), 3, 2), 'SUBSTRING(DATABASE(), 3)'",
		"CREATE TEMPORARY TABLE tmp AS SELECT SUBSTRING(DATABASE(), 3) AS suffix",
	} {
		parts, err := SplitSQL(statement + ";")
		if err != nil || len(parts) != 1 || parts[0] != statement {
			t.Errorf("预览未按原文接受初始化语句：%v %v", parts, err)
		}
	}
}

// TestDatabaseSubstringKeepsValidation 核对兼容后仍检查库范围及其余语法。
// 参数 t：测试上下文；使用虚拟表名，不连接数据库。
func TestDatabaseSubstringKeepsValidation(t *testing.T) {
	cases := map[string]string{
		"SELECT SUBSTRING(DATABASE(), 3) FROM other.rules": "数据库名前缀",
		"SELECT SUBSTRING(DATABASE(), )":                   "解析失败",
		"SELECT SUBSTRING(DATABASE('参数'), 3)":              "解析失败",
	}
	for source, expected := range cases {
		if _, err := SplitSQL(source); err == nil || !strings.Contains(err.Error(), expected) {
			t.Errorf("应拒绝无效语句 %q，错误=%v", source, err)
		}
	}
}
