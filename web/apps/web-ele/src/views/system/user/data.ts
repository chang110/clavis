/* 约定
 * 职责：用户管理 VxeGrid 搜索表单与列定义。
 * 该改哪里：调整用户列表搜索项、列或状态开关时编辑本文件；抽屉表单位于 modules/form.vue。
 * 禁止事项：不要写死 mock 数据；操作按钮显示受权限码控制；无 system:role:list 时不展示角色列数据请求。
 * 相关文档：docs/frontend.md、docs/permissions.md、docs/extension.md、AGENTS.md
 */
import type { VbenFormSchema } from '#/adapter/form';
import type {
  OnActionClickFn,
  VxeTableGridColumns,
} from '#/adapter/vxe-table';
import type { UserApi } from '#/api/system/user';

import { useAccessStore } from '@vben/stores';
import { formatDateTime } from '@vben/utils';

import { $t } from '#/locales';

export function useGridFormSchema(): VbenFormSchema[] {
  return [
    {
      component: 'Input',
      componentProps: {
        allowClear: true,
        placeholder: $t('page.system.user.searchPlaceholder'),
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
  onActionClick: OnActionClickFn<UserApi.UserItem>,
  onStatusChange: (newStatus: number, row: UserApi.UserItem) => Promise<boolean>,
): VxeTableGridColumns<UserApi.UserItem> {
  const accessStore = useAccessStore();
  const canUpdate = accessStore.accessCodes.includes('system:user:update');
  const canReset = accessStore.accessCodes.includes(
    'system:user:reset-password',
  );
  const canDelete = accessStore.accessCodes.includes('system:user:delete');
  return [
    {
      field: 'username',
      minWidth: 120,
      title: $t('page.system.user.username'),
    },
    {
      field: 'nickname',
      minWidth: 120,
      title: $t('page.system.user.nickname'),
    },
    {
      field: 'roleIds',
      minWidth: 160,
      slots: { default: 'roles' },
      title: $t('page.system.user.role'),
    },
    {
      field: 'email',
      minWidth: 180,
      title: $t('page.system.user.email'),
    },
    {
      field: 'phone',
      minWidth: 130,
      title: $t('page.system.user.phone'),
    },
    {
      cellRender: {
        attrs: {
          beforeChange: onStatusChange,
          disabled: (row: UserApi.UserItem) => row.username === 'admin',
        },
        name: canUpdate ? 'CellSwitch' : 'CellTag',
      },
      field: 'status',
      title: $t('page.common.status'),
      width: 110,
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
          nameField: 'username',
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
            code: 'reset',
            show: () => canReset,
            text: $t('page.system.user.resetPassword'),
          },
          {
            code: 'delete',
            show: (row: UserApi.UserItem) =>
              canDelete && row.username !== 'admin',
            text: $t('common.delete'),
          },
        ],
      },
      field: 'operation',
      fixed: 'right',
      showOverflow: false,
      title: $t('page.common.actions'),
      width: 220,
    },
  ];
}
