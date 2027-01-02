<!-- 约定
职责：角色分配接口抽屉（表格多选勾选角色可访问的 API）。
该改哪里：调整接口分配交互时编辑本文件；接口在 src/api/system/role.ts 与 src/api/system/api.ts。
禁止事项：不要在前端绕过后端校验；不要恢复 mock 数据。
相关文档：docs/frontend.md、docs/permissions.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type { ApiApi } from '#/api/system/api';
import type { RoleApi } from '#/api/system/role';

import { nextTick, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { ElMessage, ElTable, ElTableColumn, ElTag } from 'element-plus';

import { getApiListApi } from '#/api/system/api';
import { getRoleApisApi, updateRoleApisApi } from '#/api/system/role';

defineOptions({ name: 'SystemRoleApiAssign' });

const target = ref<RoleApi.RoleItem>();
const tableRef = ref<InstanceType<typeof ElTable>>();
const apiRows = ref<ApiApi.ApiItem[]>([]);
const selection = ref<ApiApi.ApiItem[]>([]);
const loading = ref(false);

async function fetchAllApis() {
  const rows: ApiApi.ApiItem[] = [];
  let page = 1;
  const pageSize = 100;
  for (;;) {
    const result = await getApiListApi({ page, pageSize });
    rows.push(...result.list);
    if (result.list.length === 0 || rows.length >= result.total) break;
    page += 1;
  }
  return rows;
}

const [Drawer, drawerApi] = useVbenDrawer({
  onConfirm: submit,
  async onOpenChange(isOpen) {
    if (!isOpen) return;
    const data = drawerApi.getData<RoleApi.RoleItem>();
    if (!data) return;
    target.value = data;
    apiRows.value = [];
    selection.value = [];
    loading.value = true;
    try {
      const [allApis, binding] = await Promise.all([
        fetchAllApis(),
        getRoleApisApi(data.id),
      ]);
      apiRows.value = allApis;
      const selectedSet = new Set(binding.apiIds ?? []);
      await nextTick();
      for (const api of allApis) {
        if (selectedSet.has(api.id)) {
          tableRef.value?.toggleRowSelection(api, true);
        }
      }
    } catch {
      drawerApi.close();
    } finally {
      loading.value = false;
    }
  },
});

async function submit() {
  if (!target.value) return;
  const apiIds = selection.value.map((item) => item.id);
  drawerApi.lock();
  try {
    await updateRoleApisApi(target.value.id, apiIds);
    ElMessage.success($t('page.system.role.apiAssignSuccess'));
    drawerApi.close();
  } catch {
    // 请求层已提示
  } finally {
    drawerApi.unlock();
  }
}
</script>

<template>
  <Drawer class="w-full max-w-200" :title="$t('page.system.role.assignApis')">
    <ElTable
      v-if="apiRows.length > 0"
      ref="tableRef"
      v-loading="loading"
      class="mx-4 w-auto"
      :data="apiRows"
      max-height="440"
      row-key="id"
      @selection-change="(rows: ApiApi.ApiItem[]) => (selection = rows)"
    >
      <ElTableColumn type="selection" width="50" />
      <ElTableColumn
        :label="$t('page.system.role.apiName')"
        min-width="150"
        prop="name"
      />
      <ElTableColumn :label="$t('page.system.role.method')" width="100">
        <template #default="{ row }">
          <ElTag type="info">{{ row.method }}</ElTag>
        </template>
      </ElTableColumn>
      <ElTableColumn
        :label="$t('page.system.role.path')"
        min-width="220"
        prop="path"
      />
      <ElTableColumn
        :label="$t('page.system.role.group')"
        min-width="100"
        prop="group"
      />
    </ElTable>
    <div
      v-else-if="!loading"
      class="py-8 text-center text-sm text-muted-foreground"
    >
      {{ $t('page.system.role.noApis') }}
    </div>
  </Drawer>
</template>
