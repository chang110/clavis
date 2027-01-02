/* 约定
 * 职责：角色管理 VxeGrid 搜索表单与列定义。
 * 该改哪里：调整角色列表搜索项、列或操作时编辑本文件；抽屉表单位于 modules/。
 * 禁止事项：不要写死 mock 数据；内置角色不可删除；操作按钮显示受权限码控制。
 * 相关文档：docs/frontend.md、docs/permissions.md、docs/extension.md、AGENTS.md
 */
import type { VbenFormSchema } from '#/adapter/form';
import type {
  OnActionClickFn,
  VxeTableGridColumns,
} from '#/adapter/vxe-table';
import type { RoleApi } from '#/api/system/role';

import { useAccessStore } from '@vben/stores';
import { formatDateTime } from '@vben/utils';

import { $t } from '#/locales';

const BUILTIN_ROLES = new Set(['super_admin', 'admin', 'user']);

export function isBuiltinRole(code: string) {
  return BUILTIN_ROLES.has(code);
}

export function useGridFormSchema(): VbenFormSchema[] {
  return [
    {
      component: 'Input',
      componentProps: {
        allowClear: true,
        placeholder: $t('page.system.role.searchPlaceholder'),
      },
      fieldName: 'keyword',
      label: $t('page.common.keyword'),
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

export function useColumns(
  onActionClick: OnActionClickFn<RoleApi.RoleItem>,
): VxeTableGridColumns<RoleApi.RoleItem> {
  const accessStore = useAccessStore();
  const canUpdate = accessStore.accessCodes.includes('system:role:update');
  const canAssign = accessStore.accessCodes.includes('system:role:assign');
  const canDelete = accessStore.accessCodes.includes('system:role:delete');
  return [
    {
      field: 'code',
      minWidth: 130,
      title: $t('page.system.role.code'),
    },
    {
      field: 'name',
      minWidth: 130,
      title: $t('page.system.role.name'),
    },
    {
      field: 'sort',
      title: $t('page.common.sort'),
      width: 80,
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
      field: 'remark',
      minWidth: 160,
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
            code: 'assignMenus',
            show: () => canAssign,
            text: $t('page.system.role.assignMenus'),
          },
          {
            code: 'assignApis',
            show: () => canAssign,
            text: $t('page.system.role.assignApis'),
          },
          {
            code: 'edit',
            show: () => canUpdate,
            text: $t('common.edit'),
          },
          {
            code: 'delete',
            show: (row: RoleApi.RoleItem) =>
              canDelete && !isBuiltinRole(row.code),
            text: $t('common.delete'),
          },
        ],
      },
      field: 'operation',
      fixed: 'right',
      showOverflow: false,
      title: $t('page.common.actions'),
      width: 300,
    },
  ];
}
