/* 约定
 * 职责：文章管理 VxeGrid 搜索表单、列定义与抽屉表单 Schema。
 * 该改哪里：调整文章列表列、搜索项或表单校验时编辑本文件；接口在 src/api/example/article.ts。
 * 禁止事项：不要写死 mock 数据；分类选项来自字典 article_category；操作按钮显示受权限码控制。
 * 相关文档：docs/frontend.md、docs/permissions.md、docs/extension.md、AGENTS.md
 */
import type { VbenFormSchema } from '#/adapter/form';
import type {
  OnActionClickFn,
  VxeTableGridColumns,
} from '#/adapter/vxe-table';
import type { ArticleApi } from '#/api/example/article';

import { useAccessStore } from '@vben/stores';
import { formatDateTime } from '@vben/utils';

import { getDictByTypeApi } from '#/api/system/dict';
import { $t } from '#/locales';

function categoryApi() {
  return getDictByTypeApi('article_category');
}

export function useGridFormSchema(): VbenFormSchema[] {
  return [
    {
      component: 'Input',
      componentProps: {
        allowClear: true,
        placeholder: $t('page.example.article.searchPlaceholder'),
      },
      fieldName: 'keyword',
      label: $t('page.common.keyword'),
    },
    {
      component: 'ApiSelect',
      componentProps: {
        allowClear: true,
        api: categoryApi,
        class: 'w-full',
        placeholder: $t('page.example.article.allCategories'),
      },
      fieldName: 'category',
      label: $t('page.example.article.category'),
    },
    {
      component: 'Select',
      componentProps: {
        allowClear: true,
        options: [
          { label: $t('page.common.enabled'), value: 1 },
          { label: $t('page.common.disabled'), value: 0 },
        ],
      },
      fieldName: 'status',
      label: $t('page.common.status'),
    },
  ];
}

export function useFormSchema(): VbenFormSchema[] {
  return [
    {
      component: 'Input',
      componentProps: {
        class: 'w-full',
        placeholder: $t('page.example.article.titlePlaceholder'),
      },
      fieldName: 'title',
      label: $t('page.example.article.title'),
      rules: 'required',
    },
    {
      component: 'ApiSelect',
      componentProps: {
        allowClear: true,
        api: categoryApi,
        class: 'w-full',
        placeholder: $t('page.example.article.categoryPlaceholder'),
      },
      fieldName: 'category',
      label: $t('page.example.article.category'),
    },
    {
      component: 'Input',
      componentProps: {
        class: 'w-full',
        placeholder: $t('page.example.article.authorPlaceholder'),
      },
      fieldName: 'author',
      label: $t('page.example.article.author'),
    },
    {
      component: 'RadioGroup',
      componentProps: {
        buttonStyle: 'solid',
        options: [
          { label: $t('page.common.enabled'), value: 1 },
          { label: $t('page.common.disabled'), value: 0 },
        ],
        optionType: 'button',
      },
      defaultValue: 1,
      fieldName: 'status',
      label: $t('page.common.status'),
    },
    {
      component: 'Input',
      componentProps: {
        class: 'w-full',
        placeholder: $t('page.example.article.contentPlaceholder'),
        rows: 6,
        type: 'textarea',
      },
      fieldName: 'content',
      label: $t('page.example.article.content'),
    },
  ];
}

export function useColumns(
  onActionClick: OnActionClickFn<ArticleApi.ArticleItem>,
): VxeTableGridColumns<ArticleApi.ArticleItem> {
  const accessStore = useAccessStore();
  const canUpdate = accessStore.accessCodes.includes('example:article:update');
  const canDelete = accessStore.accessCodes.includes('example:article:delete');
  return [
    {
      field: 'title',
      minWidth: 220,
      title: $t('page.example.article.title'),
    },
    {
      field: 'category',
      minWidth: 110,
      slots: { default: 'category' },
      title: $t('page.example.article.category'),
    },
    {
      field: 'author',
      minWidth: 110,
      title: $t('page.example.article.author'),
    },
    {
      cellRender: {
        name: 'CellTag',
        options: [
          { label: $t('common.enabled'), type: 'success', value: 1 },
          { label: $t('common.disabled'), type: 'info', value: 0 },
        ],
      },
      field: 'status',
      title: $t('page.common.status'),
      width: 100,
    },
    {
      field: 'createdAt',
      formatter: ({ cellValue }: { cellValue: null | string }) =>
        cellValue ? formatDateTime(cellValue) : '-',
      title: $t('page.common.createdAt'),
      width: 180,
    },
    {
      align: 'center',
      cellRender: {
        attrs: {
          nameField: 'title',
          onClick: onActionClick,
        },
        name: 'CellOperation',
        options: [
          {
            code: 'edit',
            show: () => canUpdate,
            text: $t('common.edit'),
          },
          {
            code: 'delete',
            show: () => canDelete,
            text: $t('common.delete'),
          },
        ],
      },
      field: 'operation',
      fixed: 'right',
      showOverflow: false,
      title: $t('page.common.actions'),
      width: 140,
    },
  ];
}
