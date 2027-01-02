/* 约定
 * 职责：示例文章 API 封装（列表、详情、增改删）。
 * 该改哪里：后端接口变化时同步本文件与页面类型；跨模块约定见 docs/frontend.md。
 * 禁止事项：不要写死后端地址；不要手改生成文件；避免引入其他开源管理框架命名。
 * 相关文档：docs/frontend.md、docs/extension.md、AGENTS.md
 */
import { requestClient } from '#/api/request';

export namespace ArticleApi {
  export interface ArticleItem {
    author: string;
    category: string;
    content: string;
    createdAt: null | string;
    id: number;
    status: number;
    title: string;
    updatedAt: null | string;
  }

  export interface ListParams {
    category?: string;
    keyword?: string;
    page?: number;
    pageSize?: number;
    status?: number;
  }

  export interface ListResult {
    list: ArticleItem[];
    page: number;
    pageSize: number;
    total: number;
  }

  export interface SaveParams {
    author?: string;
    category?: string;
    content?: string;
    status?: number;
    title: string;
  }
}

export async function getArticleListApi(params?: ArticleApi.ListParams) {
  return requestClient.get<ArticleApi.ListResult>('/example/articles', { params });
}

export async function getArticleApi(id: number) {
  return requestClient.get<ArticleApi.ArticleItem>(`/example/articles/${id}`);
}

export async function createArticleApi(data: ArticleApi.SaveParams) {
  return requestClient.post<ArticleApi.ArticleItem>('/example/articles', data);
}

export async function updateArticleApi(id: number, data: ArticleApi.SaveParams) {
  return requestClient.put<ArticleApi.ArticleItem>(`/example/articles/${id}`, data);
}

export async function deleteArticleApi(id: number) {
  return requestClient.delete(`/example/articles/${id}`);
}
