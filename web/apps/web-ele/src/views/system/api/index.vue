<!-- 约定
职责：系统接口管理页面，支持搜索分页、接口增删改与路由同步。
该改哪里：修改页面交互或表单字段时编辑本文件；接口在 src/api/system/api.ts。
禁止事项：不要在前端绕过后端校验；不要恢复 mock 数据；接口路径必须以 /api/v1/ 开头；权限码须与 docs/permissions.md 一致。
相关文档：docs/frontend.md、docs/permissions.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type { FormInstance, FormRules } from 'element-plus';

import type { ApiApi } from '#/api/system/api';
import { $t } from '#/locales';

import { computed, onMounted, reactive, ref } from 'vue';

import {
  ElButton,
  ElCard,
  ElDialog,
  ElForm,
  ElFormItem,
  ElInput,
  ElMessage,
  ElMessageBox,
  ElOption,
  ElPagination,
  ElSelect,
  ElTable,
  ElTableColumn,
  ElTag,
} from 'element-plus';

import {
  createApiApi,
  deleteApiApi,
  getApiListApi,
  syncApi,
  updateApiApi,
} from '#/api/system/api';

interface ApiForm {
  group: string;
  method: string;
  name: string;
  path: string;
  remark: string;
}

const METHODS = ['GET', 'POST', 'PUT', 'DELETE', 'PATCH'];

defineOptions({ name: 'SystemApi' });

const loading = ref(false);
const syncing = ref(false);
const apis = ref<ApiApi.ApiItem[]>([]);
const total = ref(0);

const query = reactive<{
  group: string;
  keyword: string;
  method: string | undefined;
  page: number;
  pageSize: number;
}>({
  group: '',
  keyword: '',
  method: undefined,
  page: 1,
  pageSize: 20,
});

function emptyForm(): ApiForm {
  return { group: '', method: 'GET', name: '', path: '/api/v1/', remark: '' };
}

const dialogVisible = ref(false);
const isEdit = ref(false);
const editId = ref(0);
const submitting = ref(false);
const formRef = ref<FormInstance>();
const form = reactive<ApiForm>(emptyForm());

const rules = computed<FormRules>(() => ({
  name: [
    {
      message: $t('page.system.api.nameRequired'),
      required: true,
      trigger: 'blur',
    },
    {
      max: 100,
      message: $t('page.system.api.nameLength'),
      trigger: 'blur',
    },
  ],
  method: [
    {
      message: $t('page.system.api.methodRequired'),
      required: true,
      trigger: 'change',
    },
  ],
  path: [
    {
      message: $t('page.system.api.pathRequired'),
      required: true,
      trigger: 'blur',
    },
    {
      validator: (_rule, value, callback) => {
        const path = String(value ?? '').trim();
        if (!path.startsWith('/api/v1/')) {
          callback(new Error($t('page.system.api.pathInvalid')));
          return;
        }
        callback();
      },
      trigger: 'blur',
    },
  ],
}));

function normalizeQuery() {
  return {
    group: query.group.trim() || undefined,
    keyword: query.keyword.trim() || undefined,
    method: query.method || undefined,
    page: query.page,
    pageSize: query.pageSize,
  };
}

async function loadApis() {
  loading.value = true;
  try {
    const result = await getApiListApi(normalizeQuery());
    apis.value = result.list;
    total.value = result.total;
  } catch {
    apis.value = [];
    total.value = 0;
  } finally {
    loading.value = false;
  }
}

function handleSearch() {
  query.page = 1;
  loadApis();
}

function handleReset() {
  query.keyword = '';
  query.method = undefined;
  query.group = '';
  query.page = 1;
  loadApis();
}

function handleSizeChange() {
  query.page = 1;
  loadApis();
}

function formatTime(value: null | string) {
  return value ? value.replace('T', ' ').slice(0, 19) : '-';
}

function methodTagType(method: string): 'danger' | 'info' | 'primary' | 'success' | 'warning' {
  switch (method.toUpperCase()) {
    case 'DELETE': {
      return 'danger';
    }
    case 'GET': {
      return 'success';
    }
    case 'PATCH': {
      return 'warning';
    }
    case 'POST': {
      return 'primary';
    }
    case 'PUT': {
      return 'warning';
    }
    default: {
      return 'info';
    }
  }
}

async function handleSync() {
  syncing.value = true;
  try {
    const result = await syncApi();
    const added = result?.added ?? 0;
    ElMessage.success($t('page.system.api.syncSuccess', { count: added }));
    await loadApis();
  } catch {
    // 请求层已提示
  } finally {
    syncing.value = false;
  }
}

function openCreate() {
  isEdit.value = false;
  editId.value = 0;
  Object.assign(form, emptyForm());
  dialogVisible.value = true;
}

function openEdit(row: ApiApi.ApiItem) {
  isEdit.value = true;
  editId.value = row.id;
  Object.assign(form, {
    group: row.group,
    method: row.method.toUpperCase(),
    name: row.name,
    path: row.path,
    remark: row.remark,
  });
  dialogVisible.value = true;
}

async function submitForm() {
  if (!formRef.value) return;
  const valid = await formRef.value.validate().catch(() => false);
  if (!valid) return;
  submitting.value = true;
  try {
    const payload: ApiApi.ApiSaveParams = {
      group: form.group.trim(),
      method: form.method,
      name: form.name.trim(),
      path: form.path.trim(),
      remark: form.remark.trim(),
    };
    if (isEdit.value) {
      await updateApiApi(editId.value, payload);
      ElMessage.success($t('page.common.updateSuccess'));
    } else {
      await createApiApi(payload);
      ElMessage.success($t('page.common.createSuccess'));
    }
    dialogVisible.value = false;
    await loadApis();
  } catch {
    // 请求层已提示
  } finally {
    submitting.value = false;
  }
}

async function handleDelete(row: ApiApi.ApiItem) {
  try {
    await ElMessageBox.confirm(
      $t('page.system.api.deleteConfirm', { name: row.name }),
      $t('page.common.tip'),
      {
        cancelButtonText: $t('page.common.cancel'),
        confirmButtonText: $t('page.common.delete'),
        type: 'warning',
      },
    );
  } catch {
    return;
  }
  try {
    await deleteApiApi(row.id);
    ElMessage.success($t('page.common.deleteSuccess'));
    if (apis.value.length === 1 && query.page > 1) query.page -= 1;
    await loadApis();
  } catch {
    // 请求层已提示
  }
}

onMounted(() => {
  loadApis();
});
</script>

<template>
  <div class="api-page">
    <ElCard shadow="never" class="search-card">
      <div class="search-row">
        <ElInput
          v-model="query.keyword"
          class="search-item"
          clearable
          :placeholder="$t('page.system.api.searchPlaceholder')"
          @keyup.enter="handleSearch"
        />
        <ElSelect
          v-model="query.method"
          class="search-item narrow"
          clearable
          :placeholder="$t('page.system.api.methodPlaceholder')"
        >
          <ElOption v-for="method in METHODS" :key="method" :label="method" :value="method" />
        </ElSelect>
        <ElInput
          v-model="query.group"
          class="search-item narrow"
          clearable
          :placeholder="$t('page.system.api.groupPlaceholder')"
          @keyup.enter="handleSearch"
        />
        <ElButton type="primary" @click="handleSearch">{{ $t('page.common.query') }}</ElButton>
        <ElButton @click="handleReset">{{ $t('page.common.reset') }}</ElButton>
        <div class="search-spacer"></div>
        <ElButton
          v-access:code="'system:api:sync'"
          :loading="syncing"
          @click="handleSync"
        >
          {{ $t('page.system.api.sync') }}
        </ElButton>
        <ElButton v-access:code="'system:api:create'" type="primary" @click="openCreate">
          {{ $t('page.system.api.newApi') }}
        </ElButton>
      </div>
    </ElCard>

    <ElCard shadow="never" class="table-card">
      <ElTable v-loading="loading" :data="apis" border stripe>
        <ElTableColumn :label="$t('page.system.api.name')" min-width="170" prop="name" />
        <ElTableColumn :label="$t('page.system.api.method')" min-width="90">
          <template #default="{ row }">
            <ElTag :type="methodTagType(row.method)">{{ row.method }}</ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn :label="$t('page.system.api.pathColumn')" min-width="260" prop="path" show-overflow-tooltip />
        <ElTableColumn :label="$t('page.system.api.group')" min-width="100" prop="group" />
        <ElTableColumn :label="$t('page.common.remark')" min-width="160" prop="remark" show-overflow-tooltip />
        <ElTableColumn :label="$t('page.common.createdAt')" min-width="170">
          <template #default="{ row }">{{ formatTime(row.createdAt) }}</template>
        </ElTableColumn>
        <ElTableColumn fixed="right" :label="$t('page.common.actions')" width="160">
          <template #default="{ row }">
            <div class="action-cell">
              <ElButton
                v-access:code="'system:api:update'"
                link
                type="primary"
                @click="openEdit(row)"
              >
                {{ $t('page.common.edit') }}
              </ElButton>
              <ElButton
                v-access:code="'system:api:delete'"
                link
                type="danger"
                @click="handleDelete(row)"
              >
                {{ $t('page.common.delete') }}
              </ElButton>
            </div>
          </template>
        </ElTableColumn>
      </ElTable>

      <div class="pagination-row">
        <ElPagination
          v-model:current-page="query.page"
          v-model:page-size="query.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="total"
          layout="total, sizes, prev, pager, next"
          @current-change="loadApis"
          @size-change="handleSizeChange"
        />
      </div>
    </ElCard>

    <ElDialog
      v-model="dialogVisible"
      :title="isEdit
        ? $t('page.system.api.editApi')
        : $t('page.system.api.newApiTitle')"
      destroy-on-close
      width="560px"
      @closed="formRef?.clearValidate()"
    >
      <ElForm ref="formRef" :model="form" :rules="rules" label-width="88px">
        <ElFormItem :label="$t('page.system.api.name')" prop="name">
          <ElInput v-model="form.name" maxlength="100" :placeholder="$t('page.system.api.namePlaceholder')" />
        </ElFormItem>
        <ElFormItem :label="$t('page.system.api.requestMethod')" prop="method">
          <ElSelect v-model="form.method" :placeholder="$t('page.system.api.methodRequired')" style="width: 100%">
            <ElOption
              v-for="method in METHODS"
              :key="method"
              :label="method"
              :value="method"
            />
          </ElSelect>
        </ElFormItem>
        <ElFormItem :label="$t('page.system.api.path')" prop="path">
          <ElInput v-model="form.path" :placeholder="$t('page.system.api.pathPlaceholder')" />
        </ElFormItem>
        <ElFormItem :label="$t('page.system.api.group')" prop="group">
          <ElInput v-model="form.group" :placeholder="$t('page.system.api.groupAutoPlaceholder')" />
        </ElFormItem>
        <ElFormItem :label="$t('page.common.remark')" prop="remark">
          <ElInput
            v-model="form.remark"
            :rows="2"
            maxlength="200"
            :placeholder="$t('page.common.remarkOptional')"
            type="textarea"
          />
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="dialogVisible = false">{{ $t('page.common.cancel') }}</ElButton>
        <ElButton :loading="submitting" type="primary" @click="submitForm">
          {{ $t('page.common.confirm') }}
        </ElButton>
      </template>
    </ElDialog>
  </div>
</template>

<style scoped>
.api-page {
  padding: 16px;
}

.search-card {
  margin-bottom: 16px;
}

.search-row {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  align-items: center;
}

.search-item {
  width: 220px;
}

.search-item.narrow {
  width: 130px;
}

.search-spacer {
  flex: 1;
}

.pagination-row {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

.action-cell {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}
</style>
