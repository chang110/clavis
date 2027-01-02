/* 约定
 * 职责：用户信息接口封装：获取当前登录用户，并规范化数字 userId。
 * 该改哪里：按需求修改本文件；跨模块约定见 docs/frontend.md。
 * 禁止事项：避免引入其他开源管理框架命名；上游文件保持最小改动。
 * 相关文档：docs/frontend.md、docs/extension.md、AGENTS.md
 */
import type { UserInfo } from '@vben/types';

import { requestClient } from '#/api/request';

interface RawUserInfo extends Omit<UserInfo, 'userId'> {
  userId: number | string;
}

/**
 * 获取用户信息
 */
export async function getUserInfoApi() {
  const info = await requestClient.get<RawUserInfo>('/user/info');
  return {
    ...info,
    userId: String(info.userId),
  } as UserInfo;
}
