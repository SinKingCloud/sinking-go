"""访问公开接口和一个需要登录的只读接口，检查 Admin 是否可以响应请求。"""

import json
import sys
from urllib.request import Request, urlopen


def check(base, path, body, expected):
    request = Request(base + path, data=json.dumps(body).encode(),
                      headers={"Content-Type": "application/json"})
    with urlopen(request, timeout=5) as response:
        reply = json.load(response)
    if reply.get("code") != expected:
        raise SystemExit(f"{path} 检查失败，预期业务码 {expected}，实际 {reply.get('code')}")
    print(f"{path}  code={expected}")
    return reply.get("data")


if __name__ == "__main__":
    base = sys.argv[1].rstrip("/") if len(sys.argv) > 1 else "http://127.0.0.1:1000"
    site = check(base, "/info", {}, 200)
    if not isinstance(site, dict) or "title" not in site:
        raise SystemExit("站点信息缺少 title")
    enums = check(base, "/enum", {"name": "cron.task,pay.order"}, 200)
    if not isinstance(enums, dict) or not {"cron.task", "pay.order"}.issubset(enums):
        raise SystemExit("枚举结果不完整")
    check(base, "/admin/cron/list", {"page": 1, "page_size": 10}, 403)
