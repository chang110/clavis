#!/usr/bin/env node
/**
 * 文档与约定检查（CI docs-check 与本地 `node scripts/check-docs.mjs` 使用）。
 *
 * 约定（详见 docs/development.md 与 docs/superpowers/specs/2027-01-01-clavis-design.md §10.5、§12.5）：
 * - 只使用 Node 内置模块，无第三方依赖（Node >= 20.11，依赖 import.meta.dirname）。
 * - 检查项：
 *   1. 必需文档存在且非空
 *   2. Markdown 相对链接有效（逐行剥离围栏代码块与行内代码，忽略外链与锚点）
 *   3. 关键文件头部前 40 行含「约定」或 CONVENTION 注释（按 glob 匹配，文件不存在则跳过；测试文件除外）
 *   4. docs/permissions.md 权限码与 server/internal/bootstrap/seed/*.go 中的权限码一致（两者都存在且 seed 中已出现权限码时才检查）
 *   5. 前端禁止出现第三方统计、运行时配置注入、SecureLS 与上游演示路由/品牌残留
 *   6. 文档中的 Node/pnpm 版本与 web/package.json 基线一致
 * - 新增必需文档 / 关键文件 glob / 检查项时，同步更新本文件与 docs/development.md。
 */

import { existsSync, readFileSync, readdirSync } from 'node:fs';
import { dirname, join, relative, resolve } from 'node:path';
import process from 'node:process';

const root = resolve(import.meta.dirname, '..');

const REQUIRED_FILES = [
  'README.md',
  'README.en.md',
  'CONTRIBUTING.md',
  'CHANGELOG.md',
  'AGENTS.md',
  'CLAUDE.md',
  '.github/copilot-instructions.md',
  'docs/architecture.md',
  'docs/extension.md',
  'docs/backend.md',
  'docs/frontend.md',
  'docs/configuration.md',
  'docs/database.md',
  'docs/permissions.md',
  'docs/development.md',
  'docs/deployment.md',
  'docs/roadmap.md',
];

// 说明：生成文件（dao/entity/do/service）不在此列表，由 "Code generated ... DO NOT EDIT" 标记约束；
// 测试文件（*_test.go、*.test.ts、*.spec.ts）不要求「约定」文件头。
const HEADER_CONVENTION_PATTERNS = [
  'server/internal/cmd/router.go',
  'server/internal/cmd/cmd.go',
  'server/internal/bootstrap/seed/seed.go',
  'server/internal/bootstrap/seed/seed_*.go',
  'server/api/*/v1/*.go',
  'server/internal/controller/*/*.go',
  'server/internal/logic/*/*.go',
  'server/internal/middleware/*.go',
  'server/internal/consts/code.go',
  'server/manifest/config/config.yaml',
  'server/manifest/sql/*.sql',
  'server/hack/config.yaml',
  'web/apps/web-ele/src/preferences.ts',
  'web/apps/web-ele/src/router/*.ts',
  'web/apps/web-ele/src/api/request.ts',
  'web/apps/web-ele/src/api/core/*.ts',
  'web/apps/web-ele/src/views/**/index.vue',
  'web/apps/web-ele/.env.*',
  'scripts/check-docs.mjs',
  '.github/workflows/ci.yml',
];

const errors = [];
const fail = (msg) => errors.push(msg);

// 1. 必需文件存在且非空
for (const rel of REQUIRED_FILES) {
  const abs = join(root, rel);
  if (!existsSync(abs)) {
    fail(`缺少必需文件: ${rel}`);
    continue;
  }
  if (readFileSync(abs, 'utf8').trim().length === 0) {
    fail(`必需文件为空: ${rel}`);
  }
}

// 遍历仓库一次，收集相对路径（posix 分隔符）
const SKIP_DIRS = new Set(['node_modules', '.git', 'dist', '.turbo']);
const allFiles = [];
const walk = (dir) => {
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    if (SKIP_DIRS.has(entry.name)) continue;
    const abs = join(dir, entry.name);
    if (entry.isDirectory()) walk(abs);
    else if (entry.isFile()) allFiles.push(relative(root, abs).split('\\').join('/'));
  }
};
walk(root);

// 2. Markdown 链接检查（逐行剥离围栏代码块与行内代码，忽略外链与锚点）
const FENCE_OPEN_RE = /^ {0,3}(`{3,}|~{3,})(.*)$/;
const stripInlineCode = (line) => line.replace(/``[^`]*``/g, '').replace(/`[^`]*`/g, '');
const stripCode = (text) => {
  const kept = [];
  let open = null;
  for (const line of text.split('\n')) {
    if (open) {
      const m = FENCE_OPEN_RE.exec(line);
      if (m && m[1][0] === open.char && m[1].length >= open.length && m[2].trim() === '') {
        open = null;
      }
      continue;
    }
    const m = FENCE_OPEN_RE.exec(line);
    if (m) {
      open = { char: m[1][0], length: m[1].length };
      continue;
    }
    kept.push(stripInlineCode(line));
  }
  return kept.join('\n');
};

const linkRe = /\[[^\]]*\]\(\s*(?:<([^>]+)>|([^)\s]+))(?:\s+["'][^"']*["'])?\s*\)/g;
const schemeRe = /^[A-Za-z][A-Za-z0-9+.-]*:/;
const decodePath = (p) => {
  try {
    return decodeURIComponent(p);
  } catch {
    return p;
  }
};
for (const rel of allFiles) {
  if (!rel.endsWith('.md')) continue;
  const file = join(root, rel);
  const raw = stripCode(readFileSync(file, 'utf8'));
  for (const m of raw.matchAll(linkRe)) {
    const target = (m[1] ?? m[2] ?? '').trim();
    if (!target || target.startsWith('#') || schemeRe.test(target) || target.startsWith('//')) continue;
    const hash = target.indexOf('#');
    const pathPart = decodePath(hash >= 0 ? target.slice(0, hash) : target);
    if (!pathPart) continue;
    const abs = pathPart.startsWith('/')
      ? resolve(root, pathPart.slice(1))
      : resolve(dirname(file), pathPart);
    if (!existsSync(abs)) fail(`失效链接: ${rel} -> ${target}`);
  }
}

// 3. 关键文件头「约定」注释（glob 匹配，文件存在时才检查）
const globToRegExp = (pattern) => {
  let re = '^';
  for (let i = 0; i < pattern.length; i++) {
    const ch = pattern[i];
    if (ch === '*') {
      if (pattern[i + 1] === '*') {
        re += '.*';
        i++;
      } else {
        re += '[^/]*';
      }
    } else if (/[.+?^${}()|[\]\\]/.test(ch)) {
      re += `\\${ch}`;
    } else {
      re += ch;
    }
  }
  return new RegExp(`${re}$`);
};
const headerMatchers = HEADER_CONVENTION_PATTERNS.map((p) => [p, globToRegExp(p)]);
for (const [pattern, re] of headerMatchers) {
  for (const rel of allFiles) {
    if (!re.test(rel)) continue;
    if (/_test\.go$|\.(test|spec)\.ts$/.test(rel)) continue;
    const head = readFileSync(join(root, rel), 'utf8').split('\n').slice(0, 40).join('\n');
    if (!/约定|CONVENTION/.test(head)) fail(`文件头缺少「约定」注释: ${rel}`);
  }
}

// 4. 权限码一致性（docs/permissions.md <-> seed/*.go），两者都存在且 seed 中已出现权限码时才检查
const permsDoc = join(root, 'docs/permissions.md');
const seedDir = join(root, 'server/internal/bootstrap/seed');
const codeRe =
  /(?<![A-Za-z0-9_:-])[a-z][a-z0-9_-]*:[a-z0-9][a-z0-9_-]*:[a-z][a-z0-9_-]*(?![A-Za-z0-9_-])/g;
if (existsSync(permsDoc) && existsSync(seedDir)) {
  const seedSources = [];
  for (const entry of readdirSync(seedDir, { withFileTypes: true })) {
    if (!entry.isFile() || !entry.name.endsWith('.go') || entry.name.endsWith('_test.go')) continue;
    seedSources.push(readFileSync(join(seedDir, entry.name), 'utf8').replace(/\/\/[^\n]*/g, ''));
  }
  if (seedSources.length > 0) {
    const docCodes = new Set();
    for (const m of readFileSync(permsDoc, 'utf8').matchAll(codeRe)) docCodes.add(m[0]);
    const seedCodes = new Set();
    for (const src of seedSources) {
      for (const m of src.matchAll(codeRe)) seedCodes.add(m[0]);
    }
    // 仅在 seed 已实际定义权限码时才比对（阶段 2 种子框架 All 为空，不触发）
    if (seedCodes.size > 0) {
      for (const c of seedCodes) {
        if (!docCodes.has(c)) fail(`权限码未写入 docs/permissions.md: ${c}`);
      }
      for (const c of docCodes) {
        if (!seedCodes.has(c)) fail(`docs/permissions.md 中的权限码未在 seed 定义: ${c}`);
      }
    }
  }
}


// 5. 前端安全与上游残留检查
const WEB_SCAN_PREFIXES = [
  'web/apps/web-ele/',
  'web/packages/',
  'web/internal/',
];
const WEB_DANGEROUS_RE = /hm\.baidu\.com|_VBEN_ADMIN_PRO_APP_CONF_/;
for (const rel of allFiles) {
  if (!WEB_SCAN_PREFIXES.some((prefix) => rel.startsWith(prefix))) continue;
  if (!/\.(html|js|ts|vue|json|ya?ml|css|scss|env)$/.test(rel)) continue;
  const text = readFileSync(join(root, rel), "utf8");
  if (WEB_DANGEROUS_RE.test(text)) fail(`前端源码禁止出现第三方统计或运行时配置注入: ${rel}`);
}
const APP_SOURCE_PREFIXES = [
  'web/apps/web-ele/src/',
];
const APP_BRAND_RE = /ann\.vben@gmail\.com|avatar\.vercel\.sh|doc\.vben\.pro|demos\.vben|VBEN_DOC_URL|VBEN_GITHUB_URL/;
for (const rel of allFiles) {
  if (!APP_SOURCE_PREFIXES.some((prefix) => rel.startsWith(prefix))) continue;
  if (!/\.(ts|vue|json)$/.test(rel)) continue;
  const text = readFileSync(join(root, rel), "utf8");
  if (APP_BRAND_RE.test(text)) fail(`应用源码残留上游演示/品牌内容: ${rel}`);
}
const appHtml = readFileSync(join(root, "web/apps/web-ele/index.html"), "utf8");
if (appHtml.includes("_app.config.js") || appHtml.includes("_VBEN_ADMIN_PRO_APP_CONF_")) fail("index.html 禁止注入运行时配置脚本");
const storesPkg = readFileSync(join(root, "web/packages/stores/package.json"), "utf8");
if (storesPkg.includes("secure-ls")) fail("stores 包禁止依赖 secure-ls");
const workspaceYaml = readFileSync(join(root, "web/pnpm-workspace.yaml"), "utf8");
if (/^\s+secure-ls:/m.test(workspaceYaml)) fail("pnpm-workspace.yaml 禁止保留 secure-ls catalog");
const lockfile = readFileSync(join(root, "web/pnpm-lock.yaml"), "utf8");
for (const removed of ["apps/backend-mock", "apps/web-antd", "apps/web-antdv-next", "apps/web-naive", "apps/web-tdesign", "docs"]) {
  if (new RegExp(`^  ${removed}:`, "m").test(lockfile)) fail(`pnpm-lock.yaml 残留已删除项目 importer: ${removed}`);
}
if (lockfile.includes("secure-ls@") || lockfile.includes("ant-design-vue@") || lockfile.includes("antdv-next@") || lockfile.includes("naive-ui@") || lockfile.includes("tdesign-vue-next@")) fail("pnpm-lock.yaml 残留已删除依赖");

// 6. 版本文档一致性（以 web/package.json 的 packageManager / engines 为准）
const webPackage = JSON.parse(readFileSync(join(root, "web/package.json"), "utf8"));
const expectedPnpm = String(webPackage.packageManager || "").replace(/^pnpm@/, "");
for (const rel of ["AGENTS.md", "CONTRIBUTING.md", "docs/development.md", "docs/frontend.md", "README.md", "README.en.md"]) {
  if (!existsSync(join(root, rel))) continue;
  const text = readFileSync(join(root, rel), "utf8");
  if (/pnpm\s+11\.16|pnpm@11|\^24\.12/.test(text)) fail(`文档包含过期 Node/pnpm 版本: ${rel}`);
  if (["AGENTS.md", "CONTRIBUTING.md", "docs/development.md", "docs/frontend.md"].includes(rel) && !text.includes(expectedPnpm)) fail(`文档缺少当前 pnpm 版本 ${expectedPnpm}: ${rel}`);
}
if (errors.length > 0) {
  console.error(`docs-check 失败（${errors.length} 项）：`);
  for (const e of errors) console.error(`  - ${e}`);
  process.exit(1);
}
console.log('docs-check 通过');
