/* 约定
 * 职责：核心接口出口，统一导出认证、菜单与用户 API。
 * 该改哪里：按需求修改本文件；跨模块约定见 docs/frontend.md。
 * 禁止事项：避免引入其他开源管理框架命名；生成/上游文件保持最小改动。
 * 相关文档：docs/frontend.md、docs/extension.md、AGENTS.md
 */
export * from './auth';
export * from './menu';
export * from './user';
