/* 约定
 * 职责：接口管理 VxeGrid 搜索表单、列定义与抽屉表单 Schema。
 * 该改哪里：调整接口列表列、搜索项或表单校验时编辑本文件；接口在 src/api/system/api.ts。
 * 禁止事项：不要写死 mock 数据；接口路径必须以 /api/v1/ 开头；操作按钮显示受权限码控制。
 * 相关文档：docs/frontend.md、docs/permissions.md、docs/extension.md、AGENTS.md
 */
import type { VbenFormSchema } from '#/adapter/form';
import type {
  OnActionClickFn,
  VxeTableGridColumns,
} from '#/adapter/vxe-table';
import type { ApiApi } from '#/api/system/api';

import { useAccessStore } from '@vben/stores';
import { formatDateTime } from '@vben/utils';

import { $t } from '#/locales';

export const METHODS = ['GET', 'POST', 'PUT', 'DELETE', 'PATCH'];

const METHOD_OPTIONS = METHODS.map((method) => ({ label: method, value: method }));

export function useGridFormSchema(): VbenFormSchema[] {
  return [
    {
      component: 'Input',
      componentProps: {
        allowClear: true,
        placeholder: $t('page.system.api.searchPlaceholder'),
      },
      fieldName: 'keyword',
      label: $t('page.common.keyword'),
    },
    {
      component: 'Select',
      componentProps: {
        allowClear: true,
        options: METHOD_OPTIONS,
        placeholder: $t('page.system.api.methodPlaceholder'),
      },
      fieldName: 'method',
      label: $t('page.system.api.method'),
    },
    {
      component: 'Input',
      componentProps: {
        allowClear: true,
        placeholder: $t('page.system.api.groupPlaceholder'),
      },
      fieldName: 'group',
      label: $t('page.system.api.group'),
    },
  ];
}

export function useFormSchema(): VbenFormSchema[] {
  return [
    {
      component: 'Input',
      componentProps: {
        class: 'w-full',
        placeholder: $t('page.system.api.namePlaceholder'),
      },
      fieldName: 'name',
      label: $t('page.system.api.name'),
      rules: 'required',
    },
    {
      component: 'Select',
      componentProps: {
        class: 'w-full',
        options: METHOD_OPTIONS,
      },
      defaultValue: 'GET',
      fieldName: 'method',
      label: $t('page.system.api.requestMethod'),
      rules: 'selectRequired',
    },
    {
      component: 'Input',
      componentProps: {
        class: 'w-full',
        placeholder: $t('page.system.api.pathPlaceholder'),
      },
      fieldName: 'path',
      label: $t('page.system.api.path'),
      rules: 'required',
    },
    {
      component: 'Input',
      componentProps: {
        class: 'w-full',
        placeholder: $t('page.system.api.groupAutoPlaceholder'),
      },
      fieldName: 'group',
      label: $t('page.system.api.group'),
    },
    {
      component: 'Input',
      componentProps: {
        class: 'w-full',
        placeholder: $t('page.common.remarkOptional'),
        rows: 2,
        type: 'textarea',
      },
      fieldName: 'remark',
      label: $t('page.common.remark'),
    },
  ];
}

export function useColumns(
  onActionClick: OnActionClickFn<ApiApi.ApiItem>,
): VxeTableGridColumns<ApiApi.ApiItem> {
  const accessStore = useAccessStore();
  const canUpdate = accessStore.accessCodes.includes('system:api:update');
  const canDelete = accessStore.accessCodes.includes('system:api:delete');
  return [
    {
      field: 'name',
      minWidth: 160,
      title: $t('page.system.api.name'),
    },
    {
      cellRender: {
        name: 'CellTag',
        options: [
          { label: 'GET', type: 'success', value: 'GET' },
          { label: 'POST', type: 'primary', value: 'POST' },
          { label: 'PUT', type: 'warning', value: 'PUT' },
          { label: 'PATCH', type: 'warning', value: 'PATCH' },
          { label: 'DELETE', type: 'danger', value: 'DELETE' },
        ],
      },
      field: 'method',
      title: $t('page.system.api.method'),
      width: 100,
    },
    {
      field: 'path',
      minWidth: 220,
      title: $t('page.system.api.pathColumn'),
    },
    {
      field: 'group',
      minWidth: 100,
      title: $t('page.system.api.group'),
    },
    {
      field: 'remark',
      minWidth: 140,
      title: $t('page.common.remark'),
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
          nameField: 'name',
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
