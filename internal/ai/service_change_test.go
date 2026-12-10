package aiservice

import (
	"strings"
	"testing"

	"release-desk/internal/files"
	"release-desk/internal/storage/workspace"
	"release-desk/web"
)

// TestServiceChangeScanRoundTrip 核对扫描服务汇总的保存、增量合并和发布清单导出。
// 参数 t：测试上下文；仅使用隔离文件和模拟扫描结果，不读取业务仓库或调用 AI。
func TestServiceChangeScanRoundTrip(t *testing.T) {
	result := ScanResult{Summary: "本人目标版本服务改动", Items: []ScanItem{{
		ID: "service-example", Kind: "service_change", Action: "修改", Service: "example-service",
		Fields:   []ScanField{{Name: "name", Value: "example-service"}, {Name: "branch", Value: "release-qa"}, {Name: "description", Value: "同步订单状态并修复重复通知。"}},
		Evidence: []string{"qa-sha modules/example/OrderService.go"},
	}}}
	version, err := PrepareScanVersion(workspace.Version{Name: "qa-services"}, result)
	if err != nil {
		t.Fatal(err)
	}
	// 同一服务沿用稳定 ID，重扫更新简介且不丢失旧发布事项。
	old := workspace.Clone(version)
	old.Items = append(old.Items, workspace.Item{ID: "old-job", Kind: "job", Data: map[string]string{"handler": "exampleJob"}})
	version.Items[0].Data["description"] = "同步订单状态并修复重复通知，增加失败提示。"
	merged, err := workspace.MergeExternalVersion(old, version)
	if err != nil || len(merged.Items) != 2 || merged.Items[0].Data["description"] != version.Items[0].Data["description"] {
		t.Fatalf("服务汇总未正确增量合并：%+v，%v", merged.Items, err)
	}
	store, err := workspace.OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err = store.Save(merged); err != nil {
		t.Fatal(err)
	}
	// 从文件重新读取，确认新类型不会在重启或协议规范化时消失。
	reopened, err := workspace.OpenStore(store.Dir)
	if err != nil {
		t.Fatal(err)
	}
	report, err := fileservice.RenderReport(reopened.Versions[version.Version.Name])
	if err != nil || !strings.Contains(string(report), "release-qa") || !strings.Contains(string(report), "增加失败提示") {
		t.Fatalf("导出遗漏服务分支或简介：%v", err)
	}
	// 软件扫描输出协议必须允许新类型，避免模型结果在解析前被拒绝。
	schema, err := web.Assets.ReadFile("prompts/version-scan-schema.json")
	if err != nil || !strings.Contains(string(schema), `"service_change"`) {
		t.Fatalf("扫描 Schema 缺少服务汇总：%v", err)
	}
}
