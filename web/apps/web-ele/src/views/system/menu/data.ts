/* 约定
 * 职责：菜单管理 VxeGrid 列定义与类型标签选项（对齐 Vben 菜单管理页面）。
 * 该改哪里：调整菜单列表列或类型标签时编辑本文件；列渲染依赖 src/adapter/vxe-table.ts 的 CellTag / CellOperation。
 * 禁止事项：不要写死 mock 数据；不要在列定义中直接发起请求；操作按钮显示受权限码控制。
 * 相关文档：docs/frontend.md、docs/extension.md、AGENTS.md
 */
import type {
  OnActionClickFn,
  VxeTableGridColumns,
} from '#/adapter/vxe-table';
import type { MenuApi } from '#/api/system/menu';

import { useAccessStore } from '@vben/stores';

import { $t } from '#/locales';

export function getMenuTypeOptions() {
  return [
    {
      label: $t('page.system.menu.typeCatalog'),
      type: 'primary',
      value: 'catalog',
    },
    { label: $t('page.system.menu.typeMenu'), type: 'info', value: 'menu' },
    {
      label: $t('page.system.menu.typeButton'),
      type: 'danger',
      value: 'button',
    },
  ];
}

export function useColumns(
  onActionClick: OnActionClickFn<MenuApi.MenuItem>,
): VxeTableGridColumns<MenuApi.MenuItem> {
  const accessStore = useAccessStore();
  const canCreate = accessStore.accessCodes.includes('system:menu:create');
  const canUpdate = accessStore.accessCodes.includes('system:menu:update');
  const canDelete = accessStore.accessCodes.includes('system:menu:delete');
  return [
    {
      align: 'left',
      field: 'name',
      fixed: 'left',
      slots: { default: 'title' },
      title: $t('page.system.menu.columnTitle'),
      treeNode: true,
      width: 250,
    },
    {
      align: 'center',
      cellRender: { name: 'CellTag', options: getMenuTypeOptions() },
      field: 'type',
      title: $t('page.system.menu.type'),
      width: 100,
    },
    {
      field: 'permission',
      title: $t('page.system.menu.permission'),
      width: 200,
    },
    {
      align: 'left',
      field: 'path',
      title: $t('page.system.menu.path'),
      width: 200,
    },
    {
      align: 'left',
      field: 'component',
      minWidth: 200,
      title: $t('page.system.menu.columnComponent'),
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
      align: 'right',
      cellRender: {
        attrs: {
          nameField: 'name',
          onClick: onActionClick,
        },
        name: 'CellOperation',
        options: [
          {
            code: 'append',
            show: (row: MenuApi.MenuItem) =>
              canCreate && row.type !== 'button',
            text: $t('page.system.menu.newSub'),
          },
          {
            code: 'edit',
            show: () => canUpdate,
            text: $t('page.system.menu.modify'),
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
      headerAlign: 'center',
      showOverflow: false,
      title: $t('page.common.actions'),
      width: 200,
    },
  ];
}
