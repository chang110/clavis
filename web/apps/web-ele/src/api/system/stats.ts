/* 约定
 * 职责：仪表盘统计 API 封装。
 * 该改哪里：后端统计字段变化时同步本文件与首页；跨模块约定见 docs/frontend.md。
 * 禁止事项：不要写死后端地址；避免引入其他开源管理框架命名。
 * 相关文档：docs/frontend.md、docs/extension.md、AGENTS.md
 */
import { requestClient } from '#/api/request';

export namespace StatsApi {
  export interface Stats {
    apiCount: number;
    articleCount: number;
    menuCount: number;
    roleCount: number;
    userCount: number;
  }
}

export async function getStatsApi() {
  return requestClient.get<StatsApi.Stats>('/system/stats');
}
