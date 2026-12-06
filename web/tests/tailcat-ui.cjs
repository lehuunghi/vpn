const assert = require("node:assert/strict");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const { spawn } = require("node:child_process");
const { chromium } = require("playwright");
const pause = ms => new Promise(resolve => setTimeout(resolve, ms));

(async () => {
  assert(process.env.VPN20_UI_BINARY);
  const work = fs.mkdtempSync(path.join(os.tmpdir(), "vpn20-tailcat-ui-"));
  let browser;
  const server = spawn(process.env.VPN20_UI_BINARY, [], {stdio: "ignore", env: {...process.env,
    VPN20_TRANSPORT: "tailcat", VPN20_DATA_DIR: work, VPN20_BACKEND: "mock", VPN20_HTTP_LISTEN: "127.0.0.1:52621",
    VPN20_MANAGE_SYSCTL: "false", VPN20_MANAGE_FIREWALL: "false", VPN20_UPDATE_MODE: "disabled",
  }});
  try {
    browser = await chromium.launch({headless: true});
    const context = await browser.newContext();
    const url = "http://127.0.0.1:52621";
    let ready = false;
    for (let i = 0; i < 150; i++) {
      try { if ((await context.request.get(url + "/api/health", {timeout: 1000})).ok()) { ready = true; break; } } catch {}
      await pause(100);
    }
    assert(ready, "VPN20 did not start");
    assert.equal((await context.request.post(url + "/api/setup", {data: {username: "admin", password: "tailcat-browser-test-password", endpointHost: "localhost"}})).status(), 201);
    const page = await context.newPage();
    const errors = []; page.on("pageerror", error => errors.push(error.message));
    await page.goto(url + "/settings");
    await page.getByRole("heading", {name: "Mặc định cho thiết bị", exact: true}).waitFor();
    assert.equal(await page.getByRole("heading", {name: "Kết nối Tailcat", exact: true}).count(), 0);
    assert.equal(await page.getByText("VPN20 chỉ kết nối qua Tailcat.", {exact: false}).count(), 0);
    assert.equal(await page.getByLabel("Mật khẩu relay", {exact: true}).count(), 0);
    assert.equal(await page.getByText("Subdomain", {exact: true}).count(), 0);
    assert.equal(await page.getByRole("heading", {name: "Điểm kết nối trực tiếp", exact: true}).count(), 0);
    await page.route("**/api/network/lan", route => route.fulfill({json: [{interface: "Ethernet", address: "192.168.88.66", prefix: "192.168.88.0/24"}]}));
    await page.getByRole("button", {name: "Tìm mạng LAN của Server", exact: true}).click();
    await page.getByRole("button", {name: "Thêm 192.168.88.0/24", exact: true}).click();
    const routesInput = page.getByLabel("Mạng VPN và LAN (AllowedIPs)", {exact:true});
    assert((await routesInput.inputValue()).includes("192.168.88.0/24"));
    const saved = page.waitForResponse(r => r.url() === url + "/api/settings" && r.request().method() === "PUT");
    await page.getByRole("button", {name: "Lưu cài đặt", exact:true}).click();
    assert.equal((await saved).status(), 200);
    assert((await (await context.request.get(url + "/api/settings")).json()).clientRoutes.includes("192.168.88.0/24"));
    await page.locator(".sidebar .user-btn").click();
    const menu = page.getByRole("menu");
    await menu.waitFor();
    assert.equal(await menu.getByText("Giao diện", {exact:true}).count(), 0);
    assert.equal(await menu.getByRole("button", {name:"Tối", exact:true}).count(), 0);
    assert.equal(await menu.getByRole("button", {name:"Sáng", exact:true}).count(), 0);
    assert.equal(await menu.getByRole("button", {name:"Hệ thống", exact:true}).count(), 0);
    await page.keyboard.press("Escape");
    await page.goto(url + "/peers");
    await page.getByLabel("Tên thiết bị", {exact: true}).fill("Android test");
    assert.equal(await page.getByLabel("Nền tảng", {exact: true}).count(), 0);
    const row = page.locator(".device-invite-row");
    const layout = await row.evaluate(element => {
      const heading = element.querySelector("h2").getBoundingClientRect();
      const input = element.querySelector("input").getBoundingClientRect();
      const button = element.querySelector("button").getBoundingClientRect();
      return Math.max(heading.top, input.top, button.top) < Math.min(heading.bottom, input.bottom, button.bottom);
    });
    assert(layout, "desktop create invitation controls are not on the same row");
    const response = page.waitForResponse(r => r.url() === url + "/api/tailcat/invites" && r.request().method() === "POST");
    await page.getByRole("button", {name: "Tạo mã mời", exact: true}).click();
    const created = await response;
    assert.equal(created.status(), 201);
    assert.equal((await created.json()).invite.platform, "client");
    assert.equal(await page.getByRole("button", {name: "Thêm WireGuard trực tiếp", exact: true}).count(), 0);
    // Do not put a live one-time invitation QR into a public CI screenshot.
    await page.reload();
    await page.getByRole("heading", {name: "Thêm thiết bị", exact: true}).waitFor();
    if (process.env.VPN20_UI_SCREENSHOT) await page.screenshot({path: process.env.VPN20_UI_SCREENSHOT.replace(/\.png$/, "-desktop.png"), fullPage: true});
    await page.locator(".workspace-bar").getByRole("button", {name: /^Giao diện:/}).click();
    assert.equal(await page.locator("html").getAttribute("data-theme"), "dark");
    await page.waitForFunction(() => getComputedStyle(document.querySelector(".nav a")).color === getComputedStyle(document.body).color);
    if (process.env.VPN20_UI_SCREENSHOT) await page.screenshot({path: process.env.VPN20_UI_SCREENSHOT.replace(/\.png$/, "-dark.png"), fullPage: true});
    await page.locator(".workspace-bar").getByRole("button", {name: /^Giao diện:/}).click();
    await page.setViewportSize({width: 390, height: 844});
    assert(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth + 1), "mobile page overflows");
    await page.getByRole("button", {name: "Mở menu", exact:true}).click();
    await page.locator(".sidebar.mobile-open").waitFor();
    await page.locator(".sidebar .nav").getByRole("link", {name:"Cài đặt", exact:true}).click();
    await page.getByRole("heading", {name:"Mặc định cho thiết bị", exact:true}).waitFor();
    assert.equal(await page.locator(".sidebar.mobile-open").count(), 0);
    if (process.env.VPN20_UI_SCREENSHOT) await page.screenshot({path: process.env.VPN20_UI_SCREENSHOT});
    assert.deepEqual(errors, []);
    console.log("Removed Tailcat descriptions, universal invite, desktop row and mobile layout PASS");
  } finally {
    if (browser) await browser.close();
    server.kill();
    await new Promise(resolve => { if (server.exitCode !== null) resolve(); else server.once("exit", resolve); });
    assert.equal(path.dirname(work), path.resolve(os.tmpdir()));
    fs.rmSync(work, {recursive: true, force: true});
  }
})().catch(error => { console.error(error); process.exitCode = 1; });
