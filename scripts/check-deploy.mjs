// 文件约定（详见 docs/deployment.md 与 docs/development.md）：
//   - 职责：校验 deploy/ 模板、.dockerignore、Makefile/CI 接入与关键安全契约；可用时执行 docker compose config。
//   - 该改哪里：部署模板字段变更时同步本脚本与 docs/deployment.md；CI docs-check 通过 make deploy-check 调用。
//   - 禁止事项：不得在脚本中放宽密钥占位值/镜像许可证/反代路径等检查来绕过失败。
import { spawnSync } from 'node:child_process';
import { existsSync, readFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const failures = [];
const passed = [];

function fail(message) {
  failures.push(message);
}

function check(condition, message) {
  if (condition) {
    passed.push(message);
  } else {
    fail(message);
  }
}

function read(relative) {
  const absolute = path.join(root, relative);
  if (!existsSync(absolute)) {
    fail(`缺少文件：${relative}`);
    return '';
  }
  return readFileSync(absolute, 'utf8');
}

const requiredFiles = [
  'deploy/docker-compose.yml',
  'deploy/Dockerfile.server',
  'deploy/Dockerfile.web',
  'deploy/nginx.conf',
  'deploy/.env.example',
  '.dockerignore',
  'Makefile',
  '.github/workflows/ci.yml',
  'docs/deployment.md',
];
for (const file of requiredFiles) {
  check(existsSync(path.join(root, file)), `文件存在：${file}`);
}

const compose = read('deploy/docker-compose.yml');
check(/^\s{2}mysql:/m.test(compose), 'compose 定义 mysql 服务');
check(/^\s{2}server:/m.test(compose), 'compose 定义 server 服务');
check(/^\s{2}web:/m.test(compose), 'compose 定义 web 服务');
check(/^\s{2}redis:/m.test(compose), 'compose 定义 redis 服务');
check(/profiles:\s*\[\s*"redis"\s*\]/.test(compose), 'redis 通过 profiles ["redis"] 设为可选');
check(compose.includes('required: false'), 'server 对可选 redis 使用 required: false 依赖');
for (const variable of ['MYSQL_ROOT_PASSWORD', 'MYSQL_PASSWORD', 'GF_JWT_SECRET']) {
  check(compose.includes('${' + variable + ':?'), `compose 必填校验 ${variable}`);
}
check(compose.includes('GF_DATABASE_DEFAULT_LINK'), 'compose 注入 GF_DATABASE_DEFAULT_LINK');
check(compose.includes('tcp(mysql:3306)'), 'compose MySQL DSN 指向 mysql:3306');
check(compose.includes('GF_JWT_COOKIESECURE'), 'compose 注入 GF_JWT_COOKIESECURE');
check(compose.includes('GF_SERVER_ADDRESS'), 'compose 注入 GF_SERVER_ADDRESS');
check(compose.includes('GF_CORS_ALLOWORIGINS'), 'compose 注入 GF_CORS_ALLOWORIGINS');
check(compose.includes('db:init'), 'compose server 启动前执行 db:init');
check(/entrypoint:\s*\["\/bin\/sh",\s*"-c"\]/.test(compose) && /command:\s*\["\/app\/clavis db:init && exec \/app\/clavis"\]/.test(compose), 'compose 覆盖 ENTRYPOINT 为 sh -c 以串行执行 db:init 与主进程');
check(compose.includes('healthcheck:'), 'compose 配置健康检查');
check(compose.includes('wget -Y off -q -O /dev/null http://127.0.0.1:8000/api.json'), 'server 健康检查绕过代理访问本地');
check(compose.includes('wget -Y off -q -O /dev/null http://127.0.0.1/'), 'web 健康检查绕过代理访问本地');
check(compose.includes('mysql_data:') && compose.includes('redis_data:'), 'compose 定义 mysql_data/redis_data 卷');
check(compose.includes('dockerfile: deploy/Dockerfile.server'), 'compose 使用 deploy/Dockerfile.server');
check(compose.includes('dockerfile: deploy/Dockerfile.web'), 'compose 使用 deploy/Dockerfile.web');
check(/\$\{HTTP_PORT:-8080\}:80/.test(compose), 'compose web 通过 HTTP_PORT 暴露 80');

const dockerfileServer = read('deploy/Dockerfile.server');
check(/FROM\s+golang:1\.25-alpine\s+AS\s+\w+/i.test(dockerfileServer), 'Dockerfile.server 使用 golang:1.25-alpine 构建阶段');
check(/FROM\s+alpine:3\.20\b/i.test(dockerfileServer), 'Dockerfile.server 使用 alpine:3.20 运行阶段');
check(dockerfileServer.includes('COPY --from='), 'Dockerfile.server 多阶段复制二进制');
check(dockerfileServer.includes('manifest'), 'Dockerfile.server 复制 manifest 配置');
check(dockerfileServer.includes('LICENSE') && dockerfileServer.includes('THIRD_PARTY_NOTICES.md'), 'Dockerfile.server 携带根许可证与声明');
check(dockerfileServer.includes('web/LICENSE'), 'Dockerfile.server 携带 web/LICENSE');
check(dockerfileServer.includes('ENTRYPOINT ["/app/clavis"]'), 'Dockerfile.server 入口为 /app/clavis');

const dockerfileWeb = read('deploy/Dockerfile.web');
check(/FROM\s+node:22-alpine\s+AS\s+\w+/i.test(dockerfileWeb), 'Dockerfile.web 使用 node:22-alpine 构建阶段');
check(/FROM\s+nginx:1\.27-alpine\b/i.test(dockerfileWeb), 'Dockerfile.web 使用 nginx:1.27-alpine 运行阶段');
check(dockerfileWeb.includes('pnpm@10.33.4'), 'Dockerfile.web 固定 pnpm 10.33.4');
check(dockerfileWeb.includes('--frozen-lockfile'), 'Dockerfile.web 使用锁文件安装依赖');
check(dockerfileWeb.includes('build:ele'), 'Dockerfile.web 构建 web-ele');
check(dockerfileWeb.includes('deploy/nginx.conf'), 'Dockerfile.web 复制 nginx.conf');
check(dockerfileWeb.includes('/usr/share/nginx/html'), 'Dockerfile.web 复制前端产物到 Nginx root');
check(dockerfileWeb.includes('LICENSE') && dockerfileWeb.includes('THIRD_PARTY_NOTICES.md') && dockerfileWeb.includes('web/LICENSE'), 'Dockerfile.web 携带许可证与声明');

const nginx = read('deploy/nginx.conf');
check(/listen\s+80;/.test(nginx), 'nginx 监听 80');
check(/root\s+\/usr\/share\/nginx\/html;/.test(nginx), 'nginx root 指向前端产物');
check(/location\s+\/api\//.test(nginx), 'nginx 配置 /api/ 反代');
check(/resolver\s+127\.0\.0\.11\s+valid=10s\s+ipv6=off;/.test(nginx), 'nginx 使用 Docker 内置 DNS 动态解析上游');
check(/set\s+\$api_upstream\s+http:\/\/server:8000;/.test(nginx), 'nginx 上游变量指向 server:8000');
check(/proxy_pass\s+\$api_upstream;/.test(nginx), 'nginx proxy_pass 使用变量且不重写路径');
check(/try_files\s+\$uri\s+\$uri\/\s+\/index\.html;/.test(nginx), 'nginx SPA 回退 index.html');
check(nginx.includes('client_max_body_size'), 'nginx 限制请求体大小');
check(nginx.includes('no-cache'), 'nginx 禁止缓存 index.html');
check(/location\s+=\s+\/api\.json\s*\{[\s\S]*?return\s+404;/.test(nginx), 'nginx 显式拒绝 /api.json');
check(/location\s+\^~\s+\/swagger\s*\{[\s\S]*?return\s+404;/.test(nginx), 'nginx 显式拒绝 /swagger');
check(!/proxy_pass[^;]*(swagger|api\.json)/.test(nginx), 'nginx 不反代 swagger/api.json');

const dockerignoreLines = read('.dockerignore').split(/\r?\n/).map((line) => line.trim()).filter((line) => line && !line.startsWith('#'));
check(dockerignoreLines.some((line) => line === '.git'), '.dockerignore 排除 .git');
check(dockerignoreLines.some((line) => line === 'server/tmp'), '.dockerignore 排除 server/tmp');
check(dockerignoreLines.some((line) => line === 'node_modules' || line === '**/node_modules'), '.dockerignore 排除 node_modules');
check(dockerignoreLines.some((line) => line === 'dist' || line === '**/dist'), '.dockerignore 排除 dist');
check(dockerignoreLines.some((line) => line === 'deploy/.env'), '.dockerignore 排除 deploy/.env');
check(dockerignoreLines.some((line) => line === '**/.env'), '.dockerignore 排除嵌套 .env');
check(!dockerignoreLines.some((line) => line === '.env.*' || line === '*.env*' || line.includes('.env.development') || line.includes('.env.production')), '.dockerignore 不忽略 .env.development/.env.production');

const envExampleLines = read('deploy/.env.example').split(/\r?\n/).map((line) => line.trim()).filter((line) => line && !line.startsWith('#'));
const envExample = Object.fromEntries(envExampleLines.filter((line) => line.includes('=')).map((line) => { const index = line.indexOf('='); return [line.slice(0, index), line.slice(index + 1)]; }));
for (const key of ['MYSQL_ROOT_PASSWORD', 'MYSQL_DATABASE', 'MYSQL_USER', 'MYSQL_PASSWORD', 'GF_JWT_SECRET', 'HTTP_PORT', 'GF_JWT_COOKIESECURE', 'GF_CORS_ALLOWORIGINS', 'GF_REDIS_ADDRESS', 'TZ']) {
  check(Object.hasOwn(envExample, key), `deploy/.env.example 定义 ${key}`);
}
check(envExample.HTTP_PORT === '8080', 'HTTP_PORT 示例值 8080');
check(envExample.GF_JWT_COOKIESECURE === 'false', 'GF_JWT_COOKIESECURE 示例值 false（本地 HTTP）');
for (const key of ['MYSQL_ROOT_PASSWORD', 'MYSQL_PASSWORD', 'GF_JWT_SECRET']) {
  const value = envExample[key] ?? '';
  check(/change-me|replace-|CHANGE_ME/.test(value), `${key} 为明确占位值`);
}
check(envExample.GF_JWT_SECRET === 'change-me-in-production', 'GF_JWT_SECRET 示例使用会被后端拒绝的公开占位值');

const makefile = read('Makefile');
check(/^deploy-check:/m.test(makefile) && makefile.includes('node scripts/check-deploy.mjs'), 'Makefile 提供 deploy-check 目标');
const ci = read('.github/workflows/ci.yml');
check(/docs-check:[\s\S]*?make deploy-check/.test(ci), 'CI docs-check job 运行 make deploy-check');

const deploymentDoc = read('docs/deployment.md');
check(deploymentDoc.includes('docker compose') && deploymentDoc.includes('deploy/.env') && deploymentDoc.includes('db:init'), 'docs/deployment.md 含 Compose、deploy/.env 与 db:init 说明');
check(deploymentDoc.includes('GF_JWT_COOKIESECURE') && deploymentDoc.includes('备份') && deploymentDoc.includes('升级'), 'docs/deployment.md 含生产 HTTPS、备份与升级说明');
check(!deploymentDoc.includes('阶段 6 落地 `deploy/` 模板后'), 'docs/deployment.md 不再是阶段 6 占位');

let composeChecked = false;
const composeRun = spawnSync('docker', ['compose', '-f', 'deploy/docker-compose.yml', '--env-file', 'deploy/.env.example', 'config', '-q'], { cwd: root, encoding: 'utf8' });
if (composeRun.error && composeRun.error.code === 'ENOENT') {
  console.log('跳过 docker compose config：未找到 docker 命令');
} else if (composeRun.error) {
  fail(`docker compose config 执行失败：${composeRun.error.message}`);
} else if (composeRun.status !== 0) {
  fail(`docker compose config 校验失败：${(composeRun.stderr || composeRun.stdout || '').trim()}`);
} else {
  composeChecked = true;
  passed.push('docker compose config -q 通过');
}

if (failures.length > 0) {
  console.error(`deploy-check 失败（${failures.length} 项）：`);
  for (const item of failures) {
    console.error(`  ✗ ${item}`);
  }
  process.exit(1);
}
console.log(`deploy-check 通过：${passed.length} 项静态检查${composeChecked ? ' + docker compose config' : ''}`);
