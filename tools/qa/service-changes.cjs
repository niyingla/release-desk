// 使用真实 EXE 的隔离数据检查服务汇总；只写测试记录，不启动 AI 或查询业务环境。
const { chromium } = require("playwright");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");

(async () => {
  const browser = await chromium.launch({ channel: "msedge", headless: true });
  const page = await browser.newPage({
    viewport: { width: 1440, height: 960 },
  });
  const errors = [];
  page.on("pageerror", (error) => errors.push(error.message));
  try {
    await page.goto(process.argv[2]);
    await page
      .getByRole("heading", { name: "版本总览", exact: true })
      .waitFor();
    await page.evaluate(async () => {
      await api("version/save", { name: "qa-services", status: "计划中" });
      await api("item/save", {
        version: "qa-services",
        item: { id: "old-job", kind: "job", data: { handler: "existingJob" } },
      });
      await refresh(true);
    });
    await page.locator('#side-versions [data-name="qa-services"]').click();
    await page
      .locator('[data-action="tab"][data-kind="service_change"]')
      .click();
    for (const name of ["服务名称", "分支", "改动简介"]) {
      await page.getByRole("columnheader", { name, exact: true }).waitFor();
    }
    await page.locator('[data-action="new-item"]').click();
    await page.locator('#item-form [name="name"]').fill("example-live");
    await page.locator('#item-form [name="branch"]').fill("release-qa");
    await page
      .locator('#item-form [name="description"]')
      .fill("直播通知增加月累计指标，并修复重复推送。");
    await page.locator('[data-action="save-item"]').click();
    const row = page.locator("tbody tr").filter({ hasText: "example-live" });
    await row.waitFor();
    assert.equal(await row.locator('td[data-copy="release-qa"]').count(), 1);
    assert.match(await row.innerText(), /月累计指标/);
    assert.equal(await row.locator('input[type="checkbox"]').count(), 0);
    assert.equal(await row.getByText("验证", { exact: true }).count(), 0);
    // 真实表单编辑后重新加载，既检查落盘，也检查旧版本事项仍可打开。
    await row.locator('[data-action="edit-item"]').click();
    await page
      .locator('#item-form [name="description"]')
      .fill("直播通知增加月累计指标，修复重复推送和遗漏统计。");
    await page.locator('[data-action="save-item"]').click();
    await page.reload();
    await page.locator('#side-versions [data-name="qa-services"]').click();
    await page
      .locator('[data-action="tab"][data-kind="service_change"]')
      .click();
    await row.waitFor();
    assert.match(await row.innerText(), /遗漏统计/);
    assert.match(await page.locator(".stats").innerText(), /共 1 项/);
    await page.locator("#table-search").fill("不存在的服务");
    await page.getByText("还没有服务改动记录", { exact: true }).waitFor();
    await page.locator("#table-search").fill("example-live");
    await row.waitFor();
    const output = path.resolve(__dirname, "../../.work/qa/artifacts");
    fs.mkdirSync(output, { recursive: true });
    await page.screenshot({
      path: path.join(output, "service-changes.png"),
      fullPage: true,
    });
    await page.locator('[data-action="tab"][data-kind="job"]').click();
    await page.locator('tr[data-select="old-job"]').waitFor();
    assert.deepEqual(errors, []);
    console.log(
      "UI PASS: 服务改动页、新增编辑、复制值、搜索、刷新保存、旧记录兼容与发布进度隔离。外部扫描未调用。",
    );
  } finally {
    await browser.close();
  }
})().catch((error) => {
  console.error(
    String(error.message).replace(
      /(x-release-token:\s*)[^\s'"\]]+/gi,
      "$1[redacted]",
    ),
  );
  process.exitCode = 1;
});
