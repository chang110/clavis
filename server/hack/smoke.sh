#!/usr/bin/env bash
# 文件约定（详见 docs/backend.md、docs/extension.md 与 docs/development.md）：
#   - 职责：对运行中的 Clavis 后端执行端到端冒烟：管理员登录 → 权限码 → 文章列表 → 创建文章 → 删除文章。
#   - 该改哪里：接口路径/响应字段变化时同步本脚本与 docs/backend.md、docs/development.md；
#     可通过环境变量 BASE_URL、ADMIN_USER、ADMIN_PASS 指向临时端口与账号。
#   - 禁止事项：不要依赖 jq；不要连接或修改生产数据库；不要写入固定测试数据后不清理。
#   - 相关文档：docs/backend.md、docs/development.md、docs/extension.md
set -euo pipefail

BASE_URL="${BASE_URL:-http://127.0.0.1:8000}"
BASE_URL="${BASE_URL%/}"
ADMIN_USER="${ADMIN_USER:-admin}"
ADMIN_PASS="${ADMIN_PASS:-123456}"

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT
BODY_FILE="$TMP_DIR/body"

json_get() {
  local json="$1" key="$2"
  if command -v node >/dev/null 2>&1; then
    node -e "const d=JSON.parse(process.argv[1]);let v=d[process.argv[2]];if(v===undefined||v===null){v='';}else if(typeof v==='object'){v=JSON.stringify(v);}process.stdout.write(String(v));" "$json" "$key"
  elif command -v python3 >/dev/null 2>&1; then
    python3 -c "import json,sys;d=json.loads(sys.argv[1]);v=d.get(sys.argv[2]);v='' if v is None else (json.dumps(v,ensure_ascii=False) if isinstance(v,(dict,list)) else v);print(v,end='')" "$json" "$key"
  else
    echo "SMOKE FAILED: 需要 node 或 python3 解析 JSON" >&2
    exit 1
  fi
}

api() {
  local method="$1" url="$2" data="${3:-}" token="${4:-}"
  local -a args=(--noproxy "*" --silent --show-error --max-time 10 -X "$method" -o "$BODY_FILE" -w "%{http_code}")
  if [ -n "$token" ]; then
    args+=(-H "Authorization: Bearer $token")
  fi
  if [ -n "$data" ]; then
    args+=(-H "Content-Type: application/json" -d "$data")
  fi
  curl "${args[@]}" "$url"
}

assert_success() {
  local label="$1" status="$2" body="$3"
  if [ "$status" != "200" ]; then
    echo "SMOKE FAILED [$label]: HTTP $status" >&2
    echo "$body" >&2
    exit 1
  fi
  local code
  code="$(json_get "$body" "code")"
  if [ "$code" != "0" ]; then
    echo "SMOKE FAILED [$label]: code=$code" >&2
    echo "$body" >&2
    exit 1
  fi
}

if command -v node >/dev/null 2>&1; then
  login_payload="$(node -e "process.stdout.write(JSON.stringify({username:process.argv[1],password:process.argv[2]}))" "$ADMIN_USER" "$ADMIN_PASS")"
else
  login_payload="$(python3 -c "import json,sys;print(json.dumps({'username':sys.argv[1],'password':sys.argv[2]}))" "$ADMIN_USER" "$ADMIN_PASS")"
fi

# 1. 管理员登录，提取 accessToken。
status="$(api POST "$BASE_URL/api/v1/auth/login" "$login_payload")"
body="$(cat "$BODY_FILE")"
assert_success "login" "$status" "$body"
login_data="$(json_get "$body" "data")"
token="$(json_get "$login_data" "accessToken")"
if [ -z "$token" ]; then
  echo "SMOKE FAILED [login]: 响应缺少 data.accessToken" >&2
  echo "$body" >&2
  exit 1
fi

# 2. 读取权限码，确认包含种子权限。
status="$(api GET "$BASE_URL/api/v1/auth/codes" "" "$token")"
body="$(cat "$BODY_FILE")"
assert_success "auth/codes" "$status" "$body"
codes="$(json_get "$body" "data")"
if [ -z "$codes" ] || [ "$codes" = "[]" ] || [ "${codes#*system:user:list}" = "$codes" ]; then
  echo "SMOKE FAILED [auth/codes]: 权限码列表异常" >&2
  echo "$body" >&2
  exit 1
fi

# 3. 查询示例文章列表。
status="$(api GET "$BASE_URL/api/v1/example/articles?page=1&pageSize=10" "" "$token")"
body="$(cat "$BODY_FILE")"
assert_success "example/articles list" "$status" "$body"
list_data="$(json_get "$body" "data")"
total="$(json_get "$list_data" "total")"
if [ -z "$total" ] || [ "$total" -lt 1 ]; then
  echo "SMOKE FAILED [example/articles list]: total=$total" >&2
  echo "$body" >&2
  exit 1
fi

# 4. 创建测试文章并提取 id。
article_title="smoke-$(date +%s)-$$"
article_payload="$(printf '{"title":"%s","category":"tech","author":"smoke","content":"smoke test","status":1}' "$article_title")"
status="$(api POST "$BASE_URL/api/v1/example/articles" "$article_payload" "$token")"
body="$(cat "$BODY_FILE")"
assert_success "example/articles create" "$status" "$body"
article_data="$(json_get "$body" "data")"
article_id="$(json_get "$article_data" "id")"
if [ -z "$article_id" ]; then
  echo "SMOKE FAILED [example/articles create]: 响应缺少 data.id" >&2
  echo "$body" >&2
  exit 1
fi

# 5. 删除测试文章，确认清理成功。
status="$(api DELETE "$BASE_URL/api/v1/example/articles/$article_id" "" "$token")"
body="$(cat "$BODY_FILE")"
assert_success "example/articles delete" "$status" "$body"

echo "SMOKE OK: 登录成功；权限码包含 system:user:list；示例文章 total=$total；已创建并删除测试文章 id=$article_id"
