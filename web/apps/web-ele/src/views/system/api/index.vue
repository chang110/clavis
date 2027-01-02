<!-- 约定
职责：系统接口管理页面，支持搜索分页、接口增删改与路由同步。
该改哪里：修改页面交互或表单字段时编辑本文件；接口在 src/api/system/api.ts。
禁止事项：不要在前端绕过后端校验；不要恢复 mock 数据；接口路径必须以 /api/v1/ 开头；权限码须与 docs/permissions.md 一致。
相关文档：docs/frontend.md、docs/permissions.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type { FormInstance, FormRules } from 'element-plus';

import type { ApiApi } from '#/api/system/api';

import { onMounted, reactive, ref } from 'vue';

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

const rules: FormRules = {
  name: [
    { message: '请输入接口名称', required: true, trigger: 'blur' },
    { max: 100, message: '接口名称不能超过100个字符', trigger: 'blur' },
  ],
  method: [{ message: '请选择请求方法', required: true, trigger: 'change' }],
  path: [
    { message: '请输入接口路径', required: true, trigger: 'blur' },
    {
      validator: (_rule, value, callback) => {
        const path = String(value ?? '').trim();
        if (!path.startsWith('/api/v1/')) {
          callback(new Error('接口路径必须以 /api/v1/ 开头'));
          return;
        }
        callback();
      },
      trigger: 'blur',
    },
  ],
};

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
    ElMessage.success('接口同步完成，新增 ' + added + ' 条');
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
      ElMessage.success('更新成功');
    } else {
      await createApiApi(payload);
      ElMessage.success('创建成功');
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
      '确认删除接口「' + row.name + '」吗？',
      '提示',
      { cancelButtonText: '取消', confirmButtonText: '删除', type: 'warning' },
    );
  } catch {
    return;
  }
  try {
    await deleteApiApi(row.id);
    ElMessage.success('删除成功');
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
          placeholder="搜索接口名称/路径"
          @keyup.enter="handleSearch"
        />
        <ElSelect
          v-model="query.method"
          class="search-item narrow"
          clearable
          placeholder="请求方法"
        >
          <ElOption v-for="method in METHODS" :key="method" :label="method" :value="method" />
        </ElSelect>
        <ElInput
          v-model="query.group"
          class="search-item narrow"
          clearable
          placeholder="分组"
          @keyup.enter="handleSearch"
        />
        <ElButton type="primary" @click="handleSearch">查询</ElButton>
        <ElButton @click="handleReset">重置</ElButton>
        <div class="search-spacer"></div>
        <ElButton
          v-access:code="'system:api:sync'"
          :loading="syncing"
          @click="handleSync"
        >
          同步接口
        </ElButton>
        <ElButton v-access:code="'system:api:create'" type="primary" @click="openCreate">
          新增接口
        </ElButton>
      </div>
    </ElCard>

    <ElCard shadow="never" class="table-card">
      <ElTable v-loading="loading" :data="apis" border stripe>
        <ElTableColumn label="接口名称" min-width="170" prop="name" />
        <ElTableColumn label="方法" min-width="90">
          <template #default="{ row }">
            <ElTag :type="methodTagType(row.method)">{{ row.method }}</ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn label="路径" min-width="260" prop="path" show-overflow-tooltip />
        <ElTableColumn label="分组" min-width="100" prop="group" />
        <ElTableColumn label="备注" min-width="160" prop="remark" show-overflow-tooltip />
        <ElTableColumn label="创建时间" min-width="170">
          <template #default="{ row }">{{ formatTime(row.createdAt) }}</template>
        </ElTableColumn>
        <ElTableColumn fixed="right" label="操作" width="160">
          <template #default="{ row }">
            <div class="action-cell">
              <ElButton
                v-access:code="'system:api:update'"
                link
                type="primary"
                @click="openEdit(row)"
              >
                编辑
              </ElButton>
              <ElButton
                v-access:code="'system:api:delete'"
                link
                type="danger"
                @click="handleDelete(row)"
              >
                删除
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
      :title="isEdit ? '编辑接口' : '新增接口'"
      destroy-on-close
      width="560px"
      @closed="formRef?.clearValidate()"
    >
      <ElForm ref="formRef" :model="form" :rules="rules" label-width="88px">
        <ElFormItem label="接口名称" prop="name">
          <ElInput v-model="form.name" maxlength="100" placeholder="请输入接口名称" />
        </ElFormItem>
        <ElFormItem label="请求方法" prop="method">
          <ElSelect v-model="form.method" placeholder="请选择请求方法" style="width: 100%">
            <ElOption
              v-for="method in METHODS"
              :key="method"
              :label="method"
              :value="method"
            />
          </ElSelect>
        </ElFormItem>
        <ElFormItem label="接口路径" prop="path">
          <ElInput v-model="form.path" placeholder="如 /api/v1/system/users" />
        </ElFormItem>
        <ElFormItem label="分组" prop="group">
          <ElInput v-model="form.group" placeholder="留空由后端根据路径自动推导" />
        </ElFormItem>
        <ElFormItem label="备注" prop="remark">
          <ElInput
            v-model="form.remark"
            :rows="2"
            maxlength="200"
            placeholder="备注（可选）"
            type="textarea"
          />
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="dialogVisible = false">取消</ElButton>
        <ElButton :loading="submitting" type="primary" @click="submitForm">
          确定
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
