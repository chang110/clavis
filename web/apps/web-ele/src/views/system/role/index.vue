<!-- 约定
职责：系统角色管理页面，支持搜索分页、角色增删改、菜单分配与接口分配。
该改哪里：修改页面交互或表单字段时编辑本文件；接口在 src/api/system/role.ts、src/api/system/menu.ts、src/api/system/api.ts。
禁止事项：不要在前端绕过后端校验；不要恢复 mock 数据；内置角色不修改编码且不可删除；权限码须与 docs/permissions.md 一致。
相关文档：docs/frontend.md、docs/permissions.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type { FormInstance, FormRules } from 'element-plus';

import type { ApiApi } from '#/api/system/api';
import type { MenuApi } from '#/api/system/menu';
import type { RoleApi } from '#/api/system/role';
import { $t } from '#/locales';

import { computed, nextTick, onMounted, reactive, ref } from 'vue';

import {
  ElButton,
  ElCard,
  ElDialog,
  ElForm,
  ElFormItem,
  ElInput,
  ElInputNumber,
  ElMessage,
  ElMessageBox,
  ElOption,
  ElPagination,
  ElSelect,
  ElSwitch,
  ElTable,
  ElTableColumn,
  ElTag,
  ElTree,
} from 'element-plus';

import { getApiListApi } from '#/api/system/api';
import { MENU_TITLE_KEYS } from '#/api/core/menu';
import { getMenuListApi } from '#/api/system/menu';
import {
  createRoleApi,
  deleteRoleApi,
  getRoleApi,
  getRoleApisApi,
  getRoleListApi,
  getRoleMenusApi,
  updateRoleApi,
  updateRoleApisApi,
  updateRoleMenusApi,
} from '#/api/system/role';

interface RoleForm {
  code: string;
  name: string;
  remark: string;
  sort: number;
  status: number;
}

const BUILTIN_ROLES = new Set(['super_admin', 'admin', 'user']);

defineOptions({ name: 'SystemRole' });

const loading = ref(false);
const roles = ref<RoleApi.RoleItem[]>([]);
const total = ref(0);

const query = reactive<{
  keyword: string;
  page: number;
  pageSize: number;
  status: number | undefined;
}>({
  keyword: '',
  page: 1,
  pageSize: 20,
  status: undefined,
});

function emptyForm(): RoleForm {
  return { code: '', name: '', remark: '', sort: 0, status: 1 };
}

const dialogVisible = ref(false);
const isEdit = ref(false);
const editId = ref(0);
const editCode = ref('');
const submitting = ref(false);
const formRef = ref<FormInstance>();
const form = reactive<RoleForm>(emptyForm());

const rules = computed<FormRules>(() => ({
  code: [
    {
      message: $t('page.system.role.codeRequired'),
      required: true,
      trigger: 'blur',
    },
    {
      max: 50,
      message: $t('page.system.role.codeLength'),
      min: 2,
      trigger: 'blur',
    },
  ],
  name: [
    {
      message: $t('page.system.role.nameRequired'),
      required: true,
      trigger: 'blur',
    },
    {
      max: 50,
      message: $t('page.system.role.nameLength'),
      trigger: 'blur',
    },
  ],
}));

const menuDialogVisible = ref(false);
const menuTarget = ref<null | RoleApi.RoleItem>(null);
const menuTreeRef = ref<InstanceType<typeof ElTree>>();
const menuOptions = ref<MenuApi.MenuItem[]>([]);
const menuLoading = ref(false);
const menuSubmitting = ref(false);

const apiDialogVisible = ref(false);
const apiTarget = ref<null | RoleApi.RoleItem>(null);
const apiTableRef = ref<InstanceType<typeof ElTable>>();
const apiRows = ref<ApiApi.ApiItem[]>([]);
const apiSelection = ref<ApiApi.ApiItem[]>([]);
const apiLoading = ref(false);
const apiSubmitting = ref(false);

function normalizeQuery() {
  return {
    keyword: query.keyword.trim() || undefined,
    page: query.page,
    pageSize: query.pageSize,
    status: typeof query.status === 'number' ? query.status : undefined,
  };
}

async function loadRoles() {
  loading.value = true;
  try {
    const result = await getRoleListApi(normalizeQuery());
    roles.value = result.list;
    total.value = result.total;
  } catch {
    roles.value = [];
    total.value = 0;
  } finally {
    loading.value = false;
  }
}

function handleSearch() {
  query.page = 1;
  loadRoles();
}

function handleReset() {
  query.keyword = '';
  query.status = undefined;
  query.page = 1;
  loadRoles();
}

function handleSizeChange() {
  query.page = 1;
  loadRoles();
}

function formatTime(value: null | string) {
  return value ? value.replace('T', ' ').slice(0, 19) : '-';
}

function isBuiltin(code: string) {
  return BUILTIN_ROLES.has(code);
}

function openCreate() {
  isEdit.value = false;
  editId.value = 0;
  editCode.value = '';
  Object.assign(form, emptyForm());
  dialogVisible.value = true;
}

async function openEdit(row: RoleApi.RoleItem) {
  try {
    const detail = await getRoleApi(row.id);
    isEdit.value = true;
    editId.value = detail.id;
    editCode.value = detail.code;
    Object.assign(form, {
      code: detail.code,
      name: detail.name,
      remark: detail.remark,
      sort: detail.sort,
      status: detail.status,
    });
    dialogVisible.value = true;
  } catch {
    // 请求层已提示
  }
}

async function submitForm() {
  if (!formRef.value) return;
  const valid = await formRef.value.validate().catch(() => false);
  if (!valid) return;
  submitting.value = true;
  try {
    const payload: RoleApi.SaveParams = {
      code: form.code.trim(),
      name: form.name.trim(),
      remark: form.remark.trim(),
      sort: form.sort,
      status: form.status,
    };
    if (isEdit.value) {
      await updateRoleApi(editId.value, payload);
      ElMessage.success($t('page.common.updateSuccess'));
    } else {
      await createRoleApi(payload);
      ElMessage.success($t('page.common.createSuccess'));
    }
    dialogVisible.value = false;
    await loadRoles();
  } catch {
    // 请求层已提示
  } finally {
    submitting.value = false;
  }
}

async function handleDelete(row: RoleApi.RoleItem) {
  try {
    await ElMessageBox.confirm(
      $t('page.system.role.deleteConfirm', { name: row.name }),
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
    await deleteRoleApi(row.id);
    ElMessage.success($t('page.common.deleteSuccess'));
    if (roles.value.length === 1 && query.page > 1) query.page -= 1;
    await loadRoles();
  } catch {
    // 请求层已提示
  }
}

function localizeMenuTree(items: MenuApi.MenuItem[]): MenuApi.MenuItem[] {
  return items.map((item) => {
    const titleKey = MENU_TITLE_KEYS[item.name];
    return {
      ...item,
      children: item.children ? localizeMenuTree(item.children) : item.children,
      name: titleKey ? $t(titleKey) : item.name,
    };
  });
}

function collectLeafMenuIds(items: MenuApi.MenuItem[]): number[] {
  const leafIds: number[] = [];
  for (const item of items) {
    if (item.children && item.children.length > 0) {
      leafIds.push(...collectLeafMenuIds(item.children));
    } else {
      leafIds.push(Number(item.id));
    }
  }
  return leafIds;
}

async function openMenuDialog(row: RoleApi.RoleItem) {
  menuTarget.value = row;
  menuOptions.value = [];
  menuDialogVisible.value = true;
  menuLoading.value = true;
  try {
    const [tree, binding] = await Promise.all([
      getMenuListApi({}),
      getRoleMenusApi(row.id),
    ]);
    menuOptions.value = localizeMenuTree(tree);
    await nextTick();
    // 只回显叶子节点：父节点若被直接勾选会级联勾选全部后代，导致只读角色被授予写按钮权限。
    const boundIds = new Set((binding.menuIds ?? []).map((id) => Number(id)));
    const checkedLeafIds = collectLeafMenuIds(menuOptions.value).filter((id) =>
      boundIds.has(id),
    );
    menuTreeRef.value?.setCheckedKeys(checkedLeafIds);
  } catch {
    menuDialogVisible.value = false;
  } finally {
    menuLoading.value = false;
  }
}

async function submitMenus() {
  if (!menuTarget.value || !menuTreeRef.value) return;
  const checked = menuTreeRef.value.getCheckedKeys(false);
  const halfChecked = menuTreeRef.value.getHalfCheckedKeys();
  const menuIds = [
    ...new Set([...checked, ...halfChecked].map((id) => Number(id))),
  ].sort((a, b) => a - b);
  menuSubmitting.value = true;
  try {
    await updateRoleMenusApi(menuTarget.value.id, menuIds);
    ElMessage.success($t('page.system.role.menuAssignSuccess'));
    menuDialogVisible.value = false;
  } catch {
    // 请求层已提示
  } finally {
    menuSubmitting.value = false;
  }
}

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

async function openApiDialog(row: RoleApi.RoleItem) {
  apiTarget.value = row;
  apiRows.value = [];
  apiSelection.value = [];
  apiDialogVisible.value = true;
  apiLoading.value = true;
  try {
    const [allApis, binding] = await Promise.all([
      fetchAllApis(),
      getRoleApisApi(row.id),
    ]);
    apiRows.value = allApis;
    const selectedSet = new Set(binding.apiIds ?? []);
    await nextTick();
    for (const api of allApis) {
      if (selectedSet.has(api.id)) {
        apiTableRef.value?.toggleRowSelection(api, true);
      }
    }
  } catch {
    apiDialogVisible.value = false;
  } finally {
    apiLoading.value = false;
  }
}

async function submitApis() {
  if (!apiTarget.value) return;
  const apiIds = apiSelection.value.map((item) => item.id);
  apiSubmitting.value = true;
  try {
    await updateRoleApisApi(apiTarget.value.id, apiIds);
    ElMessage.success($t('page.system.role.apiAssignSuccess'));
    apiDialogVisible.value = false;
  } catch {
    // 请求层已提示
  } finally {
    apiSubmitting.value = false;
  }
}

onMounted(() => {
  loadRoles();
});
</script>

<template>
  <div class="role-page">
    <ElCard shadow="never" class="search-card">
      <div class="search-row">
        <ElInput
          v-model="query.keyword"
          class="search-item"
          clearable
          :placeholder="$t('page.system.role.searchPlaceholder')"
          @keyup.enter="handleSearch"
        />
        <ElSelect
          v-model="query.status"
          class="search-item"
          clearable
          :placeholder="$t('page.common.allStatus')"
        >
          <ElOption :label="$t('page.common.enabled')" :value="1" />
          <ElOption :label="$t('page.common.disabled')" :value="0" />
        </ElSelect>
        <ElButton type="primary" @click="handleSearch">{{ $t('page.common.query') }}</ElButton>
        <ElButton @click="handleReset">{{ $t('page.common.reset') }}</ElButton>
        <div class="search-spacer"></div>
        <ElButton v-access:code="'system:role:create'" type="primary" @click="openCreate">
          {{ $t('page.system.role.newRole') }}
        </ElButton>
      </div>
    </ElCard>

    <ElCard shadow="never" class="table-card">
      <ElTable v-loading="loading" :data="roles" border stripe>
        <ElTableColumn :label="$t('page.system.role.code')" min-width="140" prop="code" />
        <ElTableColumn :label="$t('page.system.role.name')" min-width="140" prop="name" />
        <ElTableColumn :label="$t('page.common.sort')" min-width="80" prop="sort" />
        <ElTableColumn :label="$t('page.common.status')" min-width="90">
          <template #default="{ row }">
            <ElTag :type="row.status === 1 ? 'success' : 'info'">
              {{ row.status === 1 ? $t('page.common.enabled') : $t('page.common.disabled') }}
            </ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn :label="$t('page.common.remark')" min-width="180" prop="remark" show-overflow-tooltip />
        <ElTableColumn :label="$t('page.common.createdAt')" min-width="170">
          <template #default="{ row }">{{ formatTime(row.createdAt) }}</template>
        </ElTableColumn>
        <ElTableColumn fixed="right" :label="$t('page.common.actions')" width="330">
          <template #default="{ row }">
            <div class="action-cell">
              <ElButton
                v-access:code="'system:role:update'"
                link
                type="primary"
                @click="openEdit(row)"
              >
                {{ $t('page.common.edit') }}
              </ElButton>
              <ElButton
                v-access:code="'system:role:assign'"
                link
                type="primary"
                @click="openMenuDialog(row)"
              >
                {{ $t('page.system.role.assignMenus') }}
              </ElButton>
              <ElButton
                v-access:code="'system:role:assign'"
                link
                type="primary"
                @click="openApiDialog(row)"
              >
                {{ $t('page.system.role.assignApis') }}
              </ElButton>
              <ElButton
                v-access:code="'system:role:delete'"
                :disabled="isBuiltin(row.code)"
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
          @current-change="loadRoles"
          @size-change="handleSizeChange"
        />
      </div>
    </ElCard>

    <ElDialog
      v-model="dialogVisible"
      :title="isEdit
        ? $t('page.system.role.editRole')
        : $t('page.system.role.newRoleTitle')"
      destroy-on-close
      width="520px"
      @closed="formRef?.clearValidate()"
    >
      <ElForm ref="formRef" :model="form" :rules="rules" label-width="88px">
        <ElFormItem :label="$t('page.system.role.code')" prop="code">
          <ElInput
            v-model="form.code"
            :disabled="isEdit && isBuiltin(editCode)"
            maxlength="50"
            :placeholder="$t('page.system.role.codePlaceholder')"
          />
        </ElFormItem>
        <ElFormItem :label="$t('page.system.role.name')" prop="name">
          <ElInput v-model="form.name" maxlength="50" :placeholder="$t('page.system.role.namePlaceholder')" />
        </ElFormItem>
        <ElFormItem :label="$t('page.common.sort')" prop="sort">
          <ElInputNumber v-model="form.sort" :min="0" :step="1" controls-position="right" />
        </ElFormItem>
        <ElFormItem :label="$t('page.common.status')" prop="status">
          <ElSwitch
            v-model="form.status"
            :active-value="1"
            :disabled="isEdit && editCode === 'super_admin'"
            :inactive-value="0"
            :active-text="$t('page.common.enabled')"
            :inactive-text="$t('page.common.disabled')"
          />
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

    <ElDialog v-model="menuDialogVisible" destroy-on-close :title="$t('page.system.role.assignMenus')" width="480px">
      <div v-loading="menuLoading" class="menu-tree-wrap">
        <ElTree
          v-if="menuOptions.length > 0"
          ref="menuTreeRef"
          :data="menuOptions"
          :props="{ children: 'children', label: 'name' }"
          default-expand-all
          node-key="id"
          show-checkbox
        />
        <div v-else-if="!menuLoading" class="empty-tip">{{ $t('page.system.role.noMenus') }}</div>
      </div>
      <template #footer>
        <ElButton @click="menuDialogVisible = false">{{ $t('page.common.cancel') }}</ElButton>
        <ElButton :loading="menuSubmitting" type="primary" @click="submitMenus">
          {{ $t('page.common.confirm') }}
        </ElButton>
      </template>
    </ElDialog>

    <ElDialog v-model="apiDialogVisible" destroy-on-close :title="$t('page.system.role.assignApis')" width="860px">
      <ElTable
        v-if="apiRows.length > 0"
        ref="apiTableRef"
        v-loading="apiLoading"
        :data="apiRows"
        border
        max-height="440"
        row-key="id"
        stripe
        @selection-change="(rows: ApiApi.ApiItem[]) => (apiSelection = rows)"
      >
        <ElTableColumn type="selection" width="50" />
        <ElTableColumn :label="$t('page.system.role.apiName')" min-width="150" prop="name" />
        <ElTableColumn :label="$t('page.system.role.method')" min-width="90" prop="method" />
        <ElTableColumn :label="$t('page.system.role.path')" min-width="220" prop="path" />
        <ElTableColumn :label="$t('page.system.role.group')" min-width="100" prop="group" />
      </ElTable>
      <div v-else-if="!apiLoading" class="empty-tip">{{ $t('page.system.role.noApis') }}</div>
      <template #footer>
        <ElButton @click="apiDialogVisible = false">{{ $t('page.common.cancel') }}</ElButton>
        <ElButton :loading="apiSubmitting" type="primary" @click="submitApis">
          {{ $t('page.common.confirm') }}
        </ElButton>
      </template>
    </ElDialog>
  </div>
</template>

<style scoped>
.role-page {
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

.menu-tree-wrap {
  max-height: 440px;
  min-height: 120px;
  overflow-y: auto;
}

.empty-tip {
  padding: 24px 0;
  color: #909399;
  text-align: center;
}
</style>
