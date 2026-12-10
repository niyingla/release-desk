package aiservice

import (
	"testing"

	"release-desk/internal/storage/workspace"
)

// TestVersionScanAcceptsJobClosure 验证 AI 扫描可保存关闭动作和任务简短描述。
// 参数 t：Go 测试上下文；只处理内存扫描结果，不启动 Codex 或调度系统。
func TestVersionScanAcceptsJobClosure(t *testing.T) {
	// 扫描记录包含来源；关闭沿用 action 字段，不创建平行状态字段。
	result := ScanResult{Summary: "目标版本关闭旧同步任务", Items: []ScanItem{{ID: "job-legacy", Kind: "job", Action: "关闭", Fields: []ScanField{{Name: "handler", Value: "legacySync"}}, Evidence: []string{"qa-sha JobHandler#legacySync"}}}}
	// 短文案和发布操作说明分开交给软件校验和保存。
	result.Items[0].Fields = append(result.Items[0].Fields,
		ScanField{Name: "short_description", Value: "同步订单状态"},
		ScanField{Name: "description", Value: "本版本停用旧任务。"},
	)
	version, err := PrepareScanVersion(workspace.Version{Name: "5.7.3"}, result)
	if err != nil {
		t.Fatal(err)
	}
	if len(version.Items) != 1 || version.Items[0].Action != "关闭" || version.Items[0].Online != "待上线" {
		t.Fatalf("AI 关闭操作未正确保留：%+v", version.Items)
	}
	if data := version.Items[0].Data; data["short_description"] != "同步订单状态" || data["description"] != "本版本停用旧任务。" {
		t.Fatalf("简短描述和详细说明应分别保存：%+v", data)
	}
	// 旧扫描格式只提交 handler 时，保留已填写的短文案。
	result.Items[0].Fields = result.Items[0].Fields[:1]
	incoming, err := PrepareScanVersion(version.Version, result)
	if err != nil {
		t.Fatal(err)
	}
	merged, err := workspace.MergeExternalVersion(version, incoming)
	if err != nil || len(merged.Items) != 1 || merged.Items[0].Data["short_description"] != "同步订单状态" {
		t.Fatalf("重扫省略简短描述时应保留旧值：%+v，错误：%v", merged.Items, err)
	}
}
