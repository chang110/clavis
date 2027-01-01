#!/usr/bin/env node
/**
 * 文档与约定检查（CI docs-check 与本地 `node scripts/check-docs.mjs` 使用）。
 *
 * 约定（详见 docs/development.md 与 docs/superpowers/specs/2027-01-01-clavis-design.md §10.5、§12.5）：
 * - 只使用 Node 内置模块，无第三方依赖（Node >= 20）。
 * - 检查项：
 *   1. 必需文档存在且非空
 *   2. Markdown 相对链接有效
 *   3. 关键文件头部前 40 行含「约定」注释（文件存在时才检查）
 *   4. docs/permissions.md 权限码与 server/internal/bootstrap/seed/*.go 中的权限码一致（两者都存在时才检查）
 * - 新增必需文档 / 关键文件 / 检查项时，同步更新本文件与 docs/development.md。
 */

import { existsSync, readFileSync, readdirSync, statSync } from 'node:fs';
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

const HEADER_CONVENTION_FILES = [
  'server/internal/cmd/router.go',
  'server/internal/cmd/cmd.go',
  'server/internal/bootstrap/seed/seed.go',
  'server/internal/bootstrap/seed/seed_system.go',
  'server/api/system/v1/user.go',
  'server/internal/middleware/response.go',
  'server/internal/consts/code.go',
  'server/manifest/config/config.yaml',
  'server/manifest/sql/mysql.sql',
  'server/manifest/sql/sqlite.sql',
  'web/apps/web-ele/src/preferences.ts',
  'web/apps/web-ele/src/router/access.ts',
  'web/apps/web-ele/src/api/request.ts',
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

// 2. Markdown 相对链接检查（跳过代码块与外部链接）
const mdFiles = [];
const walk = (dir) => {
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    if (['node_modules', '.git', 'dist', '.turbo'].includes(entry.name)) continue;
    const abs = join(dir, entry.name);
    if (entry.isDirectory()) walk(abs);
    else if (entry.name.endsWith('.md')) mdFiles.push(abs);
  }
};
walk(root);

const linkRe = /\[[^\]]*\]\(([^)]+)\)/g;
for (const file of mdFiles) {
  const raw = readFileSync(file, 'utf8').replace(/```[\s\S]*?```/g, '');
  for (const m of raw.matchAll(linkRe)) {
    const target = m[1].trim().split(/\s+/)[0].split('#')[0];
    if (!target || /^(https?:|mailto:|#)/.test(target)) continue;
    const abs = resolve(dirname(file), target);
    if (!existsSync(abs)) fail(`失效链接: ${relative(root, file)} -> ${target}`);
  }
}

// 3. 关键文件头「约定」注释（文件存在时才检查）
for (const rel of HEADER_CONVENTION_FILES) {
  const abs = join(root, rel);
  if (!existsSync(abs) || !statSync(abs).isFile()) continue;
  const head = readFileSync(abs, 'utf8').split('\n').slice(0, 40).join('\n');
  if (!/约定|CONVENTION/.test(head)) fail(`文件头缺少「约定」注释: ${rel}`);
}

// 4. 权限码一致性（docs/permissions.md <-> seed/*.go），两者都存在时才检查
const permsDoc = join(root, 'docs/permissions.md');
const seedDir = join(root, 'server/internal/bootstrap/seed');
const codeRe = /[a-z][a-z0-9-]*:[a-z][a-z0-9-]*:[a-z][a-z0-9-]*/g;
if (existsSync(permsDoc) && existsSync(seedDir)) {
  const docCodes = new Set();
  for (const m of readFileSync(permsDoc, 'utf8').matchAll(codeRe)) docCodes.add(m[0]);
  const seedCodes = new Set();
  for (const entry of readdirSync(seedDir)) {
    if (!entry.endsWith('.go') || entry.endsWith('_test.go')) continue;
    const src = readFileSync(join(seedDir, entry), 'utf8');
    for (const m of src.matchAll(codeRe)) seedCodes.add(m[0]);
  }
  for (const c of seedCodes) {
    if (!docCodes.has(c)) fail(`权限码未写入 docs/permissions.md: ${c}`);
  }
  for (const c of docCodes) {
    if (!seedCodes.has(c)) fail(`docs/permissions.md 中的权限码未在 seed 定义: ${c}`);
  }
}

if (errors.length > 0) {
  console.error(`docs-check 失败（${errors.length} 项）：`);
  for (const e of errors) console.error(`  - ${e}`);
  process.exit(1);
}
console.log('docs-check 通过');
