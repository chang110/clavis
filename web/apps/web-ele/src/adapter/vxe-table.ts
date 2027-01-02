/* 约定
 * 职责：VxeTable 适配（基于 @vben/plugins/vxe-table），注册 Element Plus 单元格渲染器（Tag/Switch/Operation 等）。
 * 该改哪里：需要新增 Grid 单元格渲染器或调整 vxe-table 全局配置时编辑本文件。
 * 禁止事项：不要手改生成文件；不要在页面内重复注册 renderer；不要引入其他开源管理框架命名。
 * 相关文档：docs/frontend.md、docs/extension.md、AGENTS.md
 */
import type { Recordable } from '@vben/types';

import type { VxeTableGridOptions } from '@vben/plugins/vxe-table';

import type { ComponentPropsMap, ComponentType } from './component';

import { h } from 'vue';

import { $t } from '@vben/locales';
import {
  setupVbenVxeTable,
  useVbenVxeGrid as useGrid,
} from '@vben/plugins/vxe-table';
import { isFunction, isString } from '@vben/utils';

import { ElButton, ElImage, ElSwitch, ElTag } from 'element-plus';

import { useVbenForm } from './form';

setupVbenVxeTable({
  configVxeTable: (vxeUI) => {
    vxeUI.setConfig({
      grid: {
        align: 'center',
        border: false,
        columnConfig: {
          resizable: true,
        },
        formConfig: {
          // 全局禁用vxe-table的表单配置，使用formOptions
          enabled: false,
        },
        minHeight: 180,
        proxyConfig: {
          autoLoad: true,
          response: {
            result: 'items',
            total: 'total',
            list: 'items',
          },
          showActiveMsg: true,
          showResponseMsg: false,
        },
        round: true,
        showOverflow: true,
        size: 'small',
      } as VxeTableGridOptions,
    });

    // 解决 vxeTable 在热更新时重复注册自定义渲染器导致的问题
    vxeUI.renderer.forEach((_item, key) => {
      if (key.startsWith('Cell')) {
        vxeUI.renderer.delete(key);
      }
    });

    // 表格配置项可以用 cellRender: { name: 'CellImage' },
    vxeUI.renderer.add('CellImage', {
      renderTableDefault(renderOpts, params) {
        const { props } = renderOpts;
        const { column, row } = params;
        const src = row[column.field];
        return h(ElImage, { src, previewSrcList: [src], ...props });
      },
    });

    // 表格配置项可以用 cellRender: { name: 'CellLink' },
    vxeUI.renderer.add('CellLink', {
      renderTableDefault(renderOpts) {
        const { props } = renderOpts;
        return h(
          ElButton,
          { size: 'small', link: true },
          { default: () => props?.text },
        );
      },
    });

    // 单元格渲染：Tag（options 项支持 type：primary/success/info/warning/danger）
    vxeUI.renderer.add('CellTag', {
      renderTableDefault(
        { options, props }: { options?: Recordable<any>[]; props?: Recordable<any> },
        { column, row }: { column: Recordable<any>; row: Recordable<any> },
      ) {
        const value = row[column.field];
        const tagOptions = options ?? [
          { label: $t('common.enabled'), type: 'success', value: 1 },
          { label: $t('common.disabled'), type: 'info', value: 0 },
        ];
        const tagItem = tagOptions.find((item) => item.value === value);
        return h(
          ElTag,
          {
            ...props,
            type: (tagItem?.type ?? 'info') as
              | 'danger'
              | 'info'
              | 'primary'
              | 'success'
              | 'warning',
          },
          { default: () => tagItem?.label ?? String(value ?? '') },
        );
      },
    });

    // 单元格渲染：Switch（支持 beforeChange 与 disabled 函数）
    vxeUI.renderer.add('CellSwitch', {
      renderTableDefault(
        { attrs, props }: { attrs?: Recordable<any>; props?: Recordable<any> },
        { column, row }: { column: Recordable<any>; row: Recordable<any> },
      ) {
        const disabled = isFunction(attrs?.disabled)
          ? attrs.disabled(row)
          : attrs?.disabled;
        return h(ElSwitch, {
          activeValue: 1,
          inactiveValue: 0,
          ...props,
          disabled: Boolean(disabled),
          modelValue: row[column.field],
          beforeChange: attrs?.beforeChange
            ? () => {
                const current = row[column.field];
                const next = current === 1 ? 0 : 1;
                return attrs.beforeChange(next, row);
              }
            : undefined,
          'onUpdate:modelValue': (val: boolean | number | string) => {
            row[column.field] = val;
          },
        });
      },
    });

    // 单元格渲染：Operation（链接按钮组，支持 edit/delete 预设与自定义操作）
    vxeUI.renderer.add('CellOperation', {
      renderTableDefault(
        {
          attrs,
          options,
        }: {
          attrs?: Recordable<any>;
          options?: Array<Recordable<any> | string>;
          props?: Recordable<any>;
        },
        { column, row }: { column: Recordable<any>; row: Recordable<any> },
      ) {
        let justifyContent = 'flex-end';
        switch (column.align) {
          case 'center': {
            justifyContent = 'center';
            break;
          }
          case 'left': {
            justifyContent = 'flex-start';
            break;
          }
          default: {
            justifyContent = 'flex-end';
          }
        }
        const presets: Recordable<Recordable<any>> = {
          delete: {
            danger: true,
            text: $t('common.delete'),
          },
          edit: {
            text: $t('common.edit'),
          },
        };
        const operations: Recordable<any>[] = (options || ['edit', 'delete'])
          .map((opt): Recordable<any> => {
            if (isString(opt)) {
              return presets[opt]
                ? { code: opt, ...presets[opt] }
                : { code: opt, text: opt };
            }
            return { ...presets[opt.code], ...opt };
          })
          .map((opt: Recordable<any>) => {
            const resolved: Recordable<any> = {};
            Object.keys(opt).forEach((key) => {
              resolved[key] = isFunction(opt[key]) ? opt[key](row) : opt[key];
            });
            return resolved;
          })
          .filter((opt) => opt.show !== false);

        const btns = operations.map((opt) =>
          h(
            ElButton,
            {
              key: String(opt.code ?? opt.text ?? ''),
              link: true,
              size: 'small' as const,
              type: opt.danger ? ('danger' as const) : ('primary' as const),
              onClick: () => attrs?.onClick?.({ code: opt.code, row }),
            },
            { default: () => opt.text },
          ),
        );
        return h(
          'div',
          {
            class: 'table-operations',
            style: {
              display: 'flex',
              gap: '8px',
              alignItems: 'center',
              justifyContent,
            },
          },
          btns,
        );
      },
    });

    // 这里可以自行扩展 vxe-table 的全局配置，比如自定义格式化
    // vxeUI.formats.add
  },
  useVbenForm,
});

export const useVbenVxeGrid = <T extends Record<string, any>>(
  ...rest: Parameters<typeof useGrid<T, ComponentType, ComponentPropsMap>>
) => useGrid<T, ComponentType, ComponentPropsMap>(...rest);

export type OnActionClickParams<T = Recordable<any>> = {
  code: string;
  row: T;
};
export type OnActionClickFn<T = Recordable<any>> = (
  params: OnActionClickParams<T>,
) => void;

export type * from '@vben/plugins/vxe-table';
