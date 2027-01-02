<!-- 约定
职责：系统字典管理页面（Vben 风格）：左侧字典类型 VxeGrid + 右侧字典数据 VxeGrid 联动，抽屉表单编辑。
该改哪里：修改字典页面交互或操作回调时编辑本文件；列与表单 Schema 在 data.ts，抽屉位于 modules/。
禁止事项：不要在前端绕过后端校验；不要恢复 mock 数据；删除类型会级联删除其数据需明确提示；权限码须与 docs/permissions.md 一致。
相关文档：docs/frontend.md、docs/permissions.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type {
  OnActionClickParams,
  VxeTableGridOptions,
} from '#/adapter/vxe-table';
import type { DictApi } from '#/api/system/dict';

import { nextTick, ref } from 'vue';

import { Page, useVbenDrawer } from '@vben/common-ui';
import { Plus } from '@vben/icons';
import { $t } from '@vben/locales';

import { ElButton, ElMessage, ElMessageBox, ElTag } from 'element-plus';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  deleteDictDataApi,
  deleteDictTypeApi,
  getDictDataListApi,
  getDictTypeListApi,
} from '#/api/system/dict';

import {
  useDataColumns,
  useDataGridFormSchema,
  useTypeColumns,
  useTypeGridFormSchema,
} from './data';
import DataForm from './modules/data-form.vue';
import TypeForm from './modules/type-form.vue';

defineOptions({ name: 'SystemDict' });

const selectedType = ref<DictApi.DictTypeItem | null>(null);
let pendingSelectId: number | undefined;

const [TypeFormDrawer, typeFormDrawerApi] = useVbenDrawer({
  connectedComponent: TypeForm,
  destroyOnClose: true,
});

const [DataFormDrawer, dataFormDrawerApi] = useVbenDrawer({
  connectedComponent: DataForm,
  destroyOnClose: true,
});

const [TypeGrid, typeGridApi] = useVbenVxeGrid({
  formOptions: {
    schema: useTypeGridFormSchema(),
    submitOnChange: true,
  },
  gridEvents: {
    cellClick: ({ row }: { row: DictApi.DictTypeItem }) => {
      onSelectType(row);
    },
  },
  gridOptions: {
    columns: useTypeColumns(onTypeActionClick),
    height: 'auto',
    keepSource: true,
    proxyConfig: {
      ajax: {
        query: async ({ page }, formValues) => {
          const result = await getDictTypeListApi({
            keyword: formValues.keyword?.trim() || undefined,
            page: page.currentPage,
            pageSize: page.pageSize,
            status:
              typeof formValues.status === 'number'
                ? formValues.status
                : undefined,
          });
          const targetId = pendingSelectId ?? selectedType.value?.id;
          pendingSelectId = undefined;
          const matched =
            result.list.find((item) => item.id === targetId) ??
            result.list[0] ??
            null;
          const changed = matched?.id !== selectedType.value?.id;
          selectedType.value = matched;
          if (changed) {
            nextTick(() => {
              void dataGridApi.query();
            });
          }
          return { items: result.list, total: result.total };
        },
      },
    },
    rowConfig: {
      isCurrent: true,
      keyField: 'id',
    },
    toolbarConfig: {
      custom: true,
      export: false,
      refresh: true,
      search: true,
      zoom: true,
    },
  } as VxeTableGridOptions,
});

const [DataGrid, dataGridApi] = useVbenVxeGrid({
  formOptions: {
    schema: useDataGridFormSchema(),
    submitOnChange: true,
  },
  gridOptions: {
    columns: useDataColumns(onDataActionClick),
    height: 'auto',
    keepSource: true,
    proxyConfig: {
      ajax: {
        query: async ({ page }, formValues) => {
          if (!selectedType.value) {
            return { items: [], total: 0 };
          }
          const result = await getDictDataListApi({
            keyword: formValues.keyword?.trim() || undefined,
            page: page.currentPage,
            pageSize: page.pageSize,
            status:
              typeof formValues.status === 'number'
                ? formValues.status
                : undefined,
            typeCode: selectedType.value.code,
          });
          return { items: result.list, total: result.total };
        },
      },
    },
    rowConfig: {
      keyField: 'id',
    },
    toolbarConfig: {
      custom: true,
      export: false,
      refresh: true,
      search: true,
      zoom: true,
    },
  } as VxeTableGridOptions,
});

function onSelectType(row: DictApi.DictTypeItem) {
  if (selectedType.value?.id === row.id) return;
  selectedType.value = row;
  typeGridApi.grid?.setCurrentRow?.(row);
  void dataGridApi.query();
}

function onTypeActionClick({
  code,
  row,
}: OnActionClickParams<DictApi.DictTypeItem>) {
  switch (code) {
    case 'delete': {
      onTypeDelete(row);
      break;
    }
    case 'edit': {
      typeFormDrawerApi.setData({ isEdit: true, type: row }).open();
      break;
    }
    default: {
      break;
    }
  }
}

function onDataActionClick({
  code,
  row,
}: OnActionClickParams<DictApi.DictDataItem>) {
  switch (code) {
    case 'delete': {
      onDataDelete(row);
      break;
    }
    case 'edit': {
      dataFormDrawerApi
        .setData({
          data: row,
          isEdit: true,
          typeCode: selectedType.value?.code ?? row.typeCode,
        })
        .open();
      break;
    }
    default: {
      break;
    }
  }
}

function onTypeCreate() {
  typeFormDrawerApi.setData({ isEdit: false }).open();
}

function onDataCreate() {
  if (!selectedType.value) return;
  dataFormDrawerApi
    .setData({ isEdit: false, typeCode: selectedType.value.code })
    .open();
}

function onTypeSaved(savedId?: number) {
  if (savedId) pendingSelectId = savedId;
  void typeGridApi.query();
}

function onDataSaved() {
  void dataGridApi.query();
}

async function onTypeDelete(row: DictApi.DictTypeItem) {
  try {
    await ElMessageBox.confirm(
      $t('page.system.dict.deleteTypeConfirm', { name: row.name }),
      $t('page.common.tip'),
      {
        cancelButtonText: $t('page.common.cancel'),
        confirmButtonClass: 'el-button--danger',
        confirmButtonText: $t('page.common.delete'),
        type: 'warning',
      },
    );
  } catch {
    return;
  }
  try {
    await deleteDictTypeApi(row.id);
    ElMessage.success($t('page.common.deleteSuccess'));
    if (selectedType.value?.id === row.id) selectedType.value = null;
    void typeGridApi.query();
  } catch {
    // 请求层已提示
  }
}

async function onDataDelete(row: DictApi.DictDataItem) {
  try {
    await ElMessageBox.confirm(
      $t('page.system.dict.deleteDataConfirm', { label: row.label }),
      $t('page.common.tip'),
      {
        cancelButtonText: $t('page.common.cancel'),
        confirmButtonClass: 'el-button--danger',
        confirmButtonText: $t('page.common.delete'),
        type: 'warning',
      },
    );
  } catch {
    return;
  }
  try {
    await deleteDictDataApi(row.id);
    ElMessage.success($t('page.common.deleteSuccess'));
    void dataGridApi.query();
  } catch {
    // 请求层已提示
  }
}
</script>

<template>
  <Page auto-content-height>
    <TypeFormDrawer @success="onTypeSaved" />
    <DataFormDrawer @success="onDataSaved" />
    <div class="flex h-full min-h-0 flex-col gap-4 lg:flex-row">
      <div class="h-full min-h-0 w-full lg:w-[420px] lg:shrink-0">
        <TypeGrid>
          <template #toolbar-actions>
            <span class="text-[1rem] font-bold">
              {{ $t('page.system.dict.typeListTitle') }}
            </span>
          </template>
          <template #toolbar-tools>
            <ElButton
              v-access:code="'system:dict:create'"
              type="primary"
              @click="onTypeCreate"
            >
              <Plus class="size-5" />
              {{ $t('page.system.dict.newType') }}
            </ElButton>
          </template>
        </TypeGrid>
      </div>
      <div class="h-full min-h-0 min-w-0 flex-1">
        <DataGrid>
          <template #toolbar-actions>
            <div class="flex items-center gap-2">
              <span class="text-[1rem] font-bold">
                {{ $t('page.system.dict.dataListTitle') }}
              </span>
              <ElTag v-if="selectedType" type="primary">
                {{ selectedType.code }}
              </ElTag>
              <span v-else class="text-xs text-muted-foreground">
                {{ $t('page.system.dict.selectTypeHint') }}
              </span>
            </div>
          </template>
          <template #toolbar-tools>
            <ElButton
              v-access:code="'system:dict:create'"
              :disabled="!selectedType"
              type="primary"
              @click="onDataCreate"
            >
              <Plus class="size-5" />
              {{ $t('page.system.dict.newData') }}
            </ElButton>
          </template>
        </DataGrid>
      </div>
    </div>
  </Page>
</template>
