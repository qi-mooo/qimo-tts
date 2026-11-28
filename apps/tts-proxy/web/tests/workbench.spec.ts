import { expect, test, type Page } from "@playwright/test";
import AxeBuilder from "@axe-core/playwright";
import { readFile } from "node:fs/promises";

const status = {
  current: { text: "这是一段最近请求的文本。", speed: "1", time: "12:00:01" },
  errors: [
    {
      server: "node-2:5111",
      error: "上游暂时不可用 ".repeat(15),
      time: "12:00:02",
      responseTime: 50,
    },
  ],
  successes: [{ server: "node-1:5111", time: "12:00:03", responseTime: 100 }],
  stats: {
    "node-1:5111": {
      weight: 1.5,
      success_count: 12,
      error_count: 1,
      last_used: 0,
    },
    "node-2:5111": {
      weight: 1,
      success_count: 0,
      error_count: 0,
      last_used: 0,
    },
  },
  cache: {
    enabled: true,
    total_keys: 12,
    total_size: 2048,
    formatted_size: "2.0 KB",
  },
  timestamp: "12:00:04",
};
async function mockStatus(page: Page) {
  await page.route("**/api/status", (route) => route.fulfill({ json: status }));
}
function wav() {
  const samples = 8000;
  const buffer = Buffer.alloc(44 + samples * 2);
  buffer.write("RIFF", 0);
  buffer.writeUInt32LE(buffer.length - 8, 4);
  buffer.write("WAVEfmt ", 8);
  buffer.writeUInt32LE(16, 16);
  buffer.writeUInt16LE(1, 20);
  buffer.writeUInt16LE(1, 22);
  buffer.writeUInt32LE(8000, 24);
  buffer.writeUInt32LE(16000, 28);
  buffer.writeUInt16LE(2, 32);
  buffer.writeUInt16LE(16, 34);
  buffer.write("data", 36);
  buffer.writeUInt32LE(samples * 2, 40);
  for (let i = 0; i < samples; i++)
    buffer.writeInt16LE(
      Math.round(Math.sin((i * 2 * Math.PI * 440) / 8000) * 2000),
      44 + i * 2,
    );
  return buffer;
}

test("generate, decode and download the original result after editing settings", async ({
  page,
}) => {
  await mockStatus(page);
  let requested = "";
  const body = wav();
  await page.route("**/api?**", async (route) => {
    requested = route.request().url();
    await route.fulfill({
      contentType: "audio/wav",
      body,
      headers: { "X-Cache": "HIT" },
    });
  });
  await page.goto("/");
  await expect(
    page.getByRole("button", { name: "生成语音", exact: true }),
  ).toBeDisabled();
  await page.getByLabel("文本内容").fill("！？……");
  await expect(
    page.getByRole("button", { name: "生成语音", exact: true }),
  ).toBeDisabled();
  await page.getByLabel("文本内容").fill("你好，世界 & 100% + 测试");
  await page.getByRole("radio", { name: /云健/ }).check();
  await page.getByRole("tab", { name: /WAV/ }).click();
  await page.getByRole("slider").focus();
  await page.keyboard.press("ArrowRight");
  await page.getByLabel("文本内容").press("Control+Enter");
  await expect(page.getByRole("link", { name: "下载音频" })).toBeVisible();
  const url = new URL(requested);
  expect(url.searchParams.get("text")).toBe("你好，世界 & 100% + 测试");
  expect(url.searchParams.get("voice")).toBe("zh-CN-YunjianNeural");
  expect(url.searchParams.get("speed")).toBe("1.05");
  expect(url.searchParams.get("format")).toBe("wav");
  await expect
    .poll(() =>
      page.locator("audio").evaluate((el: HTMLAudioElement) => el.duration),
    )
    .toBe(1);
  await page.getByRole("tab", { name: /MP3/ }).click();
  await expect(page.getByText("参数已修改，可重新生成")).toBeVisible();
  const download = page.waitForEvent("download");
  await page.getByRole("link", { name: "下载音频" }).click();
  const file = await download;
  expect(file.suggestedFilename()).toBe("qimo-YunjianNeural.wav");
  expect(await readFile((await file.path())!)).toEqual(body);
});

test("failed and cancelled requests can be retried without a false success", async ({
  page,
}) => {
  await mockStatus(page);
  let mode: "fail" | "wait" | "success" = "fail";
  let release: (() => void) | undefined;
  await page.route("**/api?**", async (route) => {
    if (mode === "fail")
      return route.fulfill({ status: 502, body: "upstream unavailable" });
    if (mode === "wait") {
      await new Promise<void>((resolve) => {
        release = resolve;
      });
      await route
        .fulfill({ contentType: "audio/wav", body: wav() })
        .catch(() => {});
      return;
    }
    return route.fulfill({ contentType: "audio/wav", body: wav() });
  });
  await page.goto("/");
  await page.getByLabel("文本内容").fill("请求失败后重试");
  await page.getByRole("button", { name: "生成语音", exact: true }).click();
  await expect(page.getByRole("alert")).toContainText("语音节点暂时不可用");
  await expect(page.locator("audio")).toHaveCount(0);
  mode = "wait";
  await page.getByRole("button", { name: "生成语音", exact: true }).click();
  await expect.poll(() => Boolean(release)).toBe(true);
  await page.getByRole("button", { name: "取消生成" }).click();
  release!();
  await expect(
    page.getByRole("button", { name: "生成语音", exact: true }),
  ).toBeEnabled();
  await expect(page.locator("audio")).toHaveCount(0);
  mode = "success";
  await page.getByRole("button", { name: "生成语音", exact: true }).click();
  await expect(page.getByRole("link", { name: "下载音频" })).toBeVisible();
});

test("draft, examples, undo, theme and API examples survive page navigation", async ({
  page,
  context,
}) => {
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  await mockStatus(page);
  await page.goto("/");
  await page.getByRole("button", { name: "试试示例" }).click();
  await page.getByRole("menuitem", { name: "故事旁白" }).click();
  const draft = await page.getByLabel("文本内容").inputValue();
  await page.getByRole("button", { name: "清空文本", exact: true }).click();
  await expect(page.getByLabel("文本内容")).toHaveValue("");
  await page.getByRole("button", { name: "撤销" }).click();
  await expect(page.getByLabel("文本内容")).toHaveValue(draft);
  await page.getByRole("button", { name: "复制 API 地址" }).click();
  const copied = await page.evaluate(() => navigator.clipboard.readText());
  expect(new URL(copied).searchParams.get("text")).toBe(draft);
  await page.getByRole("button", { name: "切换深色模式" }).click();
  await expect(page.locator("html")).toHaveClass(/dark/);
  await page
    .getByRole("navigation", { name: "主导航" })
    .getByRole("link", { name: "API 接入" })
    .click();
  await expect(page.locator("pre")).toContainText(draft);
  await page
    .getByRole("navigation", { name: "主导航" })
    .getByRole("link", { name: "语音工作台" })
    .click();
  await expect(page.getByLabel("文本内容")).toHaveValue(draft);
  await expect(page.locator("html")).toHaveClass(/dark/);
});

test("maintenance requires confirmation and keeps errors visible", async ({
  page,
}) => {
  await mockStatus(page);
  let calls = 0;
  let fail = true;
  await page.route("**/log?**", (route) => {
    calls++;
    return fail
      ? route.fulfill({ status: 503, body: "Redis 连接失败" })
      : route.fulfill({ json: { message: "音频缓存已清空。" } });
  });
  await page.goto("/log");
  await expect(page.getByText("未使用", { exact: true })).toBeVisible();
  await page.getByRole("button", { name: "维护操作" }).click();
  await page.getByRole("menuitem", { name: "清空全部缓存" }).click();
  await expect(page.getByRole("alertdialog")).toBeVisible();
  expect(calls).toBe(0);
  await page.getByRole("button", { name: "取消", exact: true }).click();
  expect(calls).toBe(0);
  await page.getByRole("button", { name: "维护操作" }).click();
  await page.getByRole("menuitem", { name: "清空全部缓存" }).click();
  await page.getByRole("button", { name: "确认执行" }).click();
  await expect(page.getByRole("alertdialog")).toContainText("Redis 连接失败");
  fail = false;
  await page.getByRole("button", { name: "确认执行" }).click();
  await expect(page.getByRole("alertdialog")).not.toBeVisible();
  expect(calls).toBe(2);
  await expect(page.getByRole("button", { name: "维护操作" })).toBeFocused();
});

test("connection failure is distinct from empty data and stale data is labelled", async ({
  page,
}) => {
  let fail = true;
  await page.route("**/api/status", (route) =>
    fail ? route.fulfill({ status: 503 }) : route.fulfill({ json: status }),
  );
  await page.goto("/log");
  await expect(page.getByText("状态连接中断")).toBeVisible();
  await expect(page.getByText("尚未获取缓存状态。")).toBeVisible();
  await expect(page.getByText("已连接", { exact: true })).toHaveCount(0);
  fail = false;
  await page.getByRole("button", { name: "重试", exact: true }).click();
  await expect(page.getByText("已连接", { exact: true })).toBeVisible();
  fail = true;
  await page.getByRole("button", { name: "刷新状态" }).click();
  await expect(page.getByText(/当前显示上次成功获取的数据/)).toBeVisible();
});

for (const width of [320, 390, 768, 1440]) {
  test(`pages fit ${width}px and core accessibility checks pass`, async ({
    page,
  }, testInfo) => {
    const errors: string[] = [];
    page.on("pageerror", (error) => errors.push(error.message));
    await mockStatus(page);
    await page.setViewportSize({ width, height: 900 });
    for (const path of ["/", "/log", "/docs"]) {
      await page.goto(path);
      await expect(page.locator("h1")).toBeVisible();
      await expect(page.getByText("网关已连接")).toBeVisible();
      expect(
        await page.evaluate(
          () => document.documentElement.scrollWidth <= innerWidth,
        ),
      ).toBe(true);
      if (width === 1440 || width === 390) {
        const result = await new AxeBuilder({ page })
          .withTags(["wcag2a", "wcag2aa", "wcag21aa"])
          .analyze();
        expect(
          result.violations.map((item) => ({
            id: item.id,
            nodes: item.nodes.map((node) => node.target),
          })),
        ).toEqual([]);
        await page.screenshot({
          path: testInfo.outputPath(
            `${path === "/" ? "studio" : path.slice(1)}.png`,
          ),
          fullPage: true,
        });
      }
    }
    expect(errors).toEqual([]);
  });
}

test("dark appearance stays monochrome and accessible on all pages", async ({
  page,
}, testInfo) => {
  await mockStatus(page);
  await page.addInitScript(() => localStorage.setItem("qimo-theme", "dark"));
  for (const path of ["/", "/log", "/docs"]) {
    await page.goto(path);
    await expect(page.getByText("网关已连接")).toBeVisible();
    await expect(page.locator("html")).toHaveClass(/dark/);
    const colors = await page.evaluate(() => {
      const style = getComputedStyle(document.documentElement);
      return [
        "--background",
        "--foreground",
        "--primary",
        "--accent",
        "--border",
        "--card",
        "--sidebar",
      ].map((key) => style.getPropertyValue(key).trim());
    });
    expect(colors.every((color) => /^#([0-9a-f]{2})\1\1$/i.test(color))).toBe(
      true,
    );
    const result = await new AxeBuilder({ page })
      .withTags(["wcag2a", "wcag2aa", "wcag21aa"])
      .analyze();
    expect(
      result.violations.map((item) => ({
        id: item.id,
        nodes: item.nodes.map((node) => node.target),
      })),
    ).toEqual([]);
    await page.screenshot({
      path: testInfo.outputPath(
        `${path === "/" ? "studio" : path.slice(1)}-dark.png`,
      ),
      fullPage: true,
    });
  }
});

test("pausing automatic refresh stops polling while manual refresh still works", async ({
  page,
}) => {
  await page.clock.install();
  let requests = 0;
  await page.route("**/api/status", (route) => {
    requests++;
    return route.fulfill({ json: status });
  });
  await page.goto("/log");
  await expect(page.getByText("已连接", { exact: true })).toBeVisible();
  await page.getByRole("switch", { name: "每 5 秒自动刷新" }).uncheck();
  const paused = requests;
  await page.clock.fastForward(15000);
  expect(requests).toBe(paused);
  await page.getByRole("button", { name: "刷新状态" }).click();
  await expect.poll(() => requests).toBe(paused + 1);
  await page.getByRole("switch", { name: "每 5 秒自动刷新" }).check();
  await page.clock.fastForward(5000);
  await expect.poll(() => requests).toBeGreaterThan(paused + 1);
});
