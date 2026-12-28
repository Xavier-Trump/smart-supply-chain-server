from __future__ import annotations

import json
import os
import re
from datetime import date, timedelta
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import sync_playwright


ROOT = Path(__file__).resolve().parents[1]
FIXTURES = ROOT / "fixtures"
OUT_TEXTURES = ROOT / "public" / "textures" / "live"
OUT_DATA = ROOT / "src" / "sc"
ORIGIN = "http://127.0.0.1:5186"
VIEWPORT = {"width": 1536, "height": 864}
TODAY = date.fromisoformat(os.environ.get("PROMO_CAPTURE_DATE", "2026-12-29"))

OUT_TEXTURES.mkdir(parents=True, exist_ok=True)
OUT_DATA.mkdir(parents=True, exist_ok=True)


def at(clock: str) -> str:
    return f"{TODAY}T{clock}:00+08:00"


def series(name: str, counts: list[int]) -> list[dict[str, str]]:
    return [
        {name: str(TODAY - timedelta(days=i)) + "T10:00:00+08:00"}
        for i, count in enumerate(counts)
        for _ in range(count)
    ]


tree = json.loads((FIXTURES / "admin-tree.json").read_text(encoding="utf-8"))
bpmn = (FIXTURES / "purchase-preview.bpmn").read_text(encoding="utf-8-sig")
instance_id = "PO-" + TODAY.strftime("%Y%m%d") + "-016"

tasks = [
    {
        "taskId": str(i + 1),
        "procInsId": instance_id,
        "taskName": name,
        "procDefName": desc,
        "createTime": at(clock),
    }
    for i, (name, desc, clock) in enumerate(
        [
            ("采购复核", "采购申请审批 · 仓储设备", "15:20"),
            ("合同会签", "年度物流服务合同", "14:35"),
            ("入库确认", "华东仓 · 耗材补货", "13:10"),
            ("资质审核", "新供应商准入", "10:15"),
            ("费用核准", "干线运输费用结算", "09:35"),
        ]
    )
]

records = []
for key, title, owner, dept, begin, finish, elapsed, opinion in [
    (
        "department",
        "部门审批",
        "林岚",
        "仓储部",
        "14:50",
        "15:20",
        "30 分钟",
        "同意采购，按计划补充华东仓扫码设备。",
    ),
    (
        "budget",
        "财务核算",
        "陈悦",
        "财务部",
        "15:20",
        "15:46",
        "26 分钟",
        "预算充足，核准金额 12,800 元。",
    ),
    (
        "purchase",
        "采购复核",
        "周宁",
        "采购部",
        "15:20",
        None,
        "",
        "",
    ),
]:
    records.append(
        {
            "taskId": key,
            "activityId": key,
            "taskName": title,
            "activityType": "userTask",
            "assigneeName": owner,
            "deptName": dept,
            "createTime": at(begin),
            "finishTime": at(finish) if finish else None,
            "duration": elapsed,
            "comment": {"type": "1", "comment": opinion} if opinion else None,
        }
    )

fields = [
    ("warehouse", "申请部门", "仓储部 · 华东仓"),
    ("product", "采购物料", "手持式条码扫描器"),
    ("quantity", "采购数量", "16 台"),
    ("cost", "采购金额", "¥ 12,800.00"),
    ("reason", "申请事由", "补充入库工位设备，提升高峰期收货效率。"),
]
form = {
    "formJson": {
        "widgetList": [
            {
                "id": key,
                "type": "textarea" if key == "reason" else "input",
                "options": {"label": label},
            }
            for key, label, _ in fields
        ]
    },
    **{key: value for key, _, value in fields},
}
finished = series(
    "finishTime",
    [7, 10, 5, 8, 3, 5, 2, 1, 2, 1, 0, 1, 0, 1, 0, 0, 1, 0, 1, 0, 1, 0, 0, 0, 1],
)
started = series(
    "startTime",
    [5, 4, 7, 3, 4, 2, 3, 0, 1, 2, 1, 0, 0, 1, 1, 0, 1, 1, 0, 2, 0, 1, 0, 1, 1, 0, 2, 1, 1, 1],
)

api = {
    "/captchaImage": {"captchaEnabled": False},
    "/login": {"token": "shotcraft-capture-only"},
    "/getInfo": {
        "data": {
            "user": {
                "nickName": "演示用户",
                "userName": "demo",
                "userId": 7,
                "avatar": "",
            },
            "roles": ["demo"],
            "permissions": ["*:*:*"],
        }
    },
    "/getRouters": {"data": tree},
    "/flowable/task/todoList": {"rows": tasks, "total": 12},
    "/flowable/task/finishedList": {"rows": finished, "total": len(finished)},
    "/flowable/instance/myProcess": {"rows": started, "total": len(started)},
    "/flowable/definition/list": {"rows": [], "total": 16},
    "/flowable/instance/" + instance_id: {
        "data": {
            "id": instance_id,
            "procDefId": "purchase_apply",
            "businessKey": "华东仓扫码设备采购 · ¥ 12,800",
            "startTime": at("14:50"),
            "status": 1,
        }
    },
    "/flowable/definition/read/xml/purchase_apply": {"data": bpmn},
    "/flowable/task/flowRecord": {"data": {"flowList": records}},
    "/flowable/form/taskFormData": {"data": form},
}


def local(route):
    url = route.request.url
    if not url.startswith(ORIGIN + "/"):
        return route.abort()
    path = urlsplit(url).path
    if path.startswith("/dev-api/"):
        key = path[len("/dev-api") :]
        if key not in api:
            print("Missing fixture", key)
            return route.abort()
        return route.fulfill(json={"code": 200, **api[key]})
    return route.continue_()


def scale_box(box: dict) -> dict:
    factor = 1920 / VIEWPORT["width"]
    return {key: round(value * factor, 2) for key, value in box.items()}


def element_box(page, selector: str) -> dict | None:
    loc = page.locator(selector).first
    if not loc.count() or not loc.is_visible():
        return None
    box = loc.bounding_box()
    return scale_box(box) if box else None


def submenu(page, name: str):
    pattern = re.compile(f"^{re.escape(name)}$")
    return (
        page.locator(".sidebar .el-sub-menu")
        .filter(has=page.locator(".el-sub-menu__title", has_text=pattern))
        .first
    )


def open_only(page, name: str) -> None:
    opened = page.locator(".sidebar .el-sub-menu.is-opened")
    while opened.count():
        opened.first.locator(":scope > .el-sub-menu__title").click()
        page.wait_for_timeout(420)
    target = submenu(page, name)
    target.locator(":scope > .el-sub-menu__title").click()
    target.wait_for(state="visible")
    page.wait_for_function(
        "(name) => [...document.querySelectorAll('.sidebar .el-sub-menu.is-opened')].length === 1"
        " && [...document.querySelectorAll('.sidebar .el-sub-menu.is-opened')][0]"
        ".querySelector(':scope > .el-sub-menu__title span').textContent.trim() === name",
        arg=name,
    )
    page.wait_for_timeout(720)


with sync_playwright() as pw:
    browser = pw.chromium.launch(headless=True, args=["--disable-background-timer-throttling"])
    context = browser.new_context(
        viewport=VIEWPORT,
        device_scale_factor=2,
        locale="zh-CN",
        timezone_id="Asia/Shanghai",
    )
    context.route("**/*", local)
    page = context.new_page()
    page.set_default_timeout(12000)
    page.on("pageerror", lambda error: print("Page error:", str(error)[:180]))

    page.goto(ORIGIN + "/login", wait_until="networkidle")
    page.evaluate("document.fonts.ready")
    page.wait_for_timeout(500)
    page.locator(".brand-logo").screenshot(path=str(OUT_TEXTURES / "brand-logo.png"))
    page.screenshot(path=str(OUT_TEXTURES / "login.png"))

    page.locator("input[type=text]").fill("demo")
    page.locator("input[type=password]").fill("preview!")
    page.locator(".login-button").click()
    page.locator(".metrics .metric").nth(3).wait_for(state="visible")
    page.wait_for_function(
        "() => [...document.querySelectorAll('.metrics .metric strong')].length === 4"
        " && [...document.querySelectorAll('.metrics .metric strong')].every(el => el.textContent.trim() !== '—')"
    )
    page.locator(".trend .chart canvas").first.wait_for(state="visible")
    page.locator(".queue .task").first.wait_for(state="visible")
    page.wait_for_load_state("networkidle")
    page.evaluate("document.fonts.ready")
    page.wait_for_timeout(1100)

    groups = [
        ("系统管理", "system"),
        ("系统监控", "monitor"),
        ("系统工具", "tool"),
        ("流程管理", "flow"),
    ]
    layout: dict = {"viewport": VIEWPORT, "design": [1920, 1080], "pages": {}}
    for group_name, slug in groups:
        open_only(page, group_name)
        page.mouse.move(1480, 840)
        page.wait_for_timeout(180)
        page.screenshot(path=str(OUT_TEXTURES / f"dashboard-{slug}.png"))
        page_info = {
            "image": f"dashboard-{slug}.png",
            "sidebar": element_box(page, ".sidebar"),
            "header": element_box(page, ".header"),
            "main": element_box(page, ".main, .app-main, .content"),
            "metrics": element_box(page, ".metrics"),
            "trend": element_box(page, ".trend"),
            "queue": element_box(page, ".queue"),
            "menuGroup": element_box(
                page,
                f".sidebar .el-sub-menu.is-opened",
            ),
        }
        pages = page.evaluate(
            """() => [...document.querySelectorAll('.sidebar .menu > .el-sub-menu')].map(group => {
              const title = group.querySelector(':scope > .el-sub-menu__title');
              const items = [...group.querySelectorAll(':scope > .el-menu--inline > .el-menu-item')];
              const r = el => { const b = el.getBoundingClientRect(); return {x:b.x,y:b.y,w:b.width,h:b.height}; };
              return {name:title?.querySelector('span')?.textContent?.trim(),
                opened:group.classList.contains('is-opened'), box:r(group),
                titleBox:r(title), items:items.map(el => ({name:el.querySelector('span')?.textContent?.trim(), box:r(el)}))};
            })"""
        )
        factor = 1920 / VIEWPORT["width"]
        for group in pages:
            for key in ("box", "titleBox"):
                group[key] = {k: round(v * factor, 2) for k, v in group[key].items()}
            for item in group["items"]:
                item["box"] = {k: round(v * factor, 2) for k, v in item["box"].items()}
        page_info["sidebarGroups"] = pages
        layout["pages"][slug] = page_info
        print("captured", group_name)

    open_only(page, "流程管理")
    page.locator(".metrics").screenshot(path=str(OUT_TEXTURES / "metrics.png"))
    page.locator(".trend").screenshot(path=str(OUT_TEXTURES / "trend.png"))
    page.locator(".queue").screenshot(path=str(OUT_TEXTURES / "queue.png"))
    page.locator(".sidebar").screenshot(path=str(OUT_TEXTURES / "sidebar-flow.png"))

    first_task = page.locator(".queue .task").first
    assert "采购复核" in first_task.inner_text()
    first_task.click()
    page.wait_for_url("**/flowable/task/detail/*")
    page.locator(".vue-flow__node .node").first.wait_for(state="visible")
    page.wait_for_function("() => document.body.innerText.includes('华东仓扫码设备采购')")
    page.wait_for_load_state("networkidle")
    page.evaluate("document.fonts.ready")
    page.wait_for_timeout(1300)
    page.mouse.move(1480, 840)
    page.wait_for_timeout(160)
    page.screenshot(path=str(OUT_TEXTURES / "detail-flow.png"))
    diagram = page.locator(".diagram")
    diagram.screenshot(path=str(OUT_TEXTURES / "flow-diagram.png"))
    flow_nodes = page.evaluate(
        """() => {
          const root = document.querySelector('.diagram');
          if (!root) return [];
          const rr = root.getBoundingClientRect();
          return [...root.querySelectorAll('.vue-flow__node')].map(el => {
            const r = el.getBoundingClientRect();
            const n = el.querySelector('.node');
            return {label: n?.getAttribute('aria-label') || el.textContent?.trim(),
              cls: n?.className || el.className,
              box: {x:r.x-rr.x,y:r.y-rr.y,w:r.width,h:r.height}};
          });
        }"""
    )
    flow_box = diagram.bounding_box()
    layout["flow"] = {
        "diagram": scale_box(flow_box),
        "nodes": [
            {
                **n,
                "box": {
                    k: round(v * 1920 / VIEWPORT["width"], 2)
                    for k, v in n["box"].items()
                },
            }
            for n in flow_nodes
        ],
    }
    tokens = page.evaluate(
        """() => {
          const cs = el => el ? getComputedStyle(el) : null;
          const side = cs(document.querySelector('.sidebar'));
          const body = cs(document.body);
          const header = cs(document.querySelector('.header'));
          const panel = cs(document.querySelector('.panel'));
          return {bodyFont: body.fontFamily, bodyColor: body.color, bodyBackground: body.backgroundColor,
            sidebarBackground: side?.backgroundColor, sidebarColor: side?.color,
            headerBackground: header?.backgroundColor, panelBackground: panel?.backgroundColor,
            panelBorder: panel?.borderColor};
        }"""
    )
    (OUT_DATA / "ui-layout.json").write_text(
        json.dumps(layout, ensure_ascii=False, indent=2) + "\n", encoding="utf-8"
    )
    (OUT_DATA / "ui-tokens.json").write_text(
        json.dumps(tokens, ensure_ascii=False, indent=2) + "\n", encoding="utf-8"
    )
    print("detail nodes", len(flow_nodes), "tokens", tokens)

    context.close()
    browser.close()

print("Capture complete:", OUT_TEXTURES)
