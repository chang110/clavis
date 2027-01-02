/* 约定
 * 职责：字典管理 VxeGrid 搜索表单、列定义与抽屉表单 Schema。
 * 该改哪里：调整字典类型/数据列表列、搜索项或表单校验时编辑本文件；接口在 src/api/system/dict.ts。
 * 禁止事项：不要写死 mock 数据；删除类型会级联删除其数据需明确提示；操作按钮显示受权限码控制。
 * 相关文档：docs/frontend.md、docs/permissions.md、docs/extension.md、AGENTS.md
 */
import type { VbenFormSchema } from '#/adapter/form';
import type {
  OnActionClickFn,
  VxeTableGridColumns,
} from '#/adapter/vxe-table';
import type { DictApi } from '#/api/system/dict';

import { useAccessStore } from '@vben/stores';

import { $t } from '#/locales';

export function useTypeGridFormSchema(): VbenFormSchema[] {
  return [
    {
      component: 'Input',
      componentProps: {
        allowClear: true,
        placeholder: $t('page.system.dict.typeSearchPlaceholder'),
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

export function useDataGridFormSchema(): VbenFormSchema[] {
  return [
    {
      component: 'Input',
      componentProps: {
        allowClear: true,
        placeholder: $t('page.system.dict.dataSearchPlaceholder'),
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

export function useTypeFormSchema(): VbenFormSchema[] {
  return [
    {
      component: 'Input',
      componentProps: {
        class: 'w-full',
        placeholder: $t('page.system.dict.typeCodePlaceholder'),
      },
      fieldName: 'code',
      label: $t('page.system.dict.typeCode'),
      rules: 'required',
    },
    {
      component: 'Input',
      componentProps: {
        class: 'w-full',
        placeholder: $t('page.system.dict.typeNamePlaceholder'),
      },
      fieldName: 'name',
      label: $t('page.system.dict.typeName'),
      rules: 'required',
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
        placeholder: $t('page.common.remarkOptional'),
        rows: 2,
        type: 'textarea',
      },
      fieldName: 'remark',
      label: $t('page.common.remark'),
    },
  ];
}

export function useDataFormSchema(): VbenFormSchema[] {
  return [
    {
      component: 'Input',
      componentProps: {
        class: 'w-full',
        disabled: true,
      },
      fieldName: 'typeCode',
      label: $t('page.system.dict.typeCode'),
    },
    {
      component: 'Input',
      componentProps: {
        class: 'w-full',
        placeholder: $t('page.system.dict.dataLabelPlaceholder'),
      },
      fieldName: 'label',
      label: $t('page.system.dict.dataLabel'),
      rules: 'required',
    },
    {
      component: 'Input',
      componentProps: {
        class: 'w-full',
        placeholder: $t('page.system.dict.dataValuePlaceholder'),
      },
      fieldName: 'value',
      label: $t('page.system.dict.dataValue'),
      rules: 'required',
    },
    {
      component: 'InputNumber',
      componentProps: {
        class: 'w-full',
        controlsPosition: 'right',
        min: 0,
        step: 1,
      },
      defaultValue: 0,
      fieldName: 'sort',
      label: $t('page.common.sort'),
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
        placeholder: $t('page.common.remarkOptional'),
        rows: 2,
        type: 'textarea',
      },
      fieldName: 'remark',
      label: $t('page.common.remark'),
    },
  ];
}

export function useTypeColumns(
  onActionClick: OnActionClickFn<DictApi.DictTypeItem>,
): VxeTableGridColumns<DictApi.DictTypeItem> {
  const accessStore = useAccessStore();
  const canUpdate = accessStore.accessCodes.includes('system:dict:update');
  const canDelete = accessStore.accessCodes.includes('system:dict:delete');
  return [
    {
      field: 'name',
      minWidth: 100,
      title: $t('page.system.dict.typeName'),
    },
    {
      field: 'code',
      minWidth: 120,
      title: $t('page.system.dict.typeCode'),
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
      width: 90,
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
      showOverflow: false,
      title: $t('page.common.actions'),
      width: 130,
    },
  ];
}

export function useDataColumns(
  onActionClick: OnActionClickFn<DictApi.DictDataItem>,
): VxeTableGridColumns<DictApi.DictDataItem> {
  const accessStore = useAccessStore();
  const canUpdate = accessStore.accessCodes.includes('system:dict:update');
  const canDelete = accessStore.accessCodes.includes('system:dict:delete');
  return [
    {
      field: 'label',
      minWidth: 120,
      title: $t('page.system.dict.dataLabel'),
    },
    {
      field: 'value',
      minWidth: 100,
      title: $t('page.system.dict.dataValue'),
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
      width: 90,
    },
    {
      field: 'remark',
      minWidth: 130,
      title: $t('page.common.remark'),
    },
    {
      align: 'center',
      cellRender: {
        attrs: {
          nameField: 'label',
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
      width: 130,
    },
  ];
}
