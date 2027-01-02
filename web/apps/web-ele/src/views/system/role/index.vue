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

import { nextTick, onMounted, reactive, ref } from 'vue';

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

const rules: FormRules = {
  code: [
    { message: '请输入角色编码', required: true, trigger: 'blur' },
    { max: 50, message: '角色编码长度不能超过50位', min: 2, trigger: 'blur' },
  ],
  name: [
    { message: '请输入角色名称', required: true, trigger: 'blur' },
    { max: 50, message: '角色名称长度不能超过50位', trigger: 'blur' },
  ],
};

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
      ElMessage.success('更新成功');
    } else {
      await createRoleApi(payload);
      ElMessage.success('创建成功');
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
      '确认删除角色「' + row.name + '」吗？',
      '提示',
      { cancelButtonText: '取消', confirmButtonText: '删除', type: 'warning' },
    );
  } catch {
    return;
  }
  try {
    await deleteRoleApi(row.id);
    ElMessage.success('删除成功');
    if (roles.value.length === 1 && query.page > 1) query.page -= 1;
    await loadRoles();
  } catch {
    // 请求层已提示
  }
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
    menuOptions.value = tree;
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
    ElMessage.success('菜单分配成功');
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
    ElMessage.success('接口分配成功');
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
          placeholder="搜索角色编码/名称"
          @keyup.enter="handleSearch"
        />
        <ElSelect
          v-model="query.status"
          class="search-item"
          clearable
          placeholder="全部状态"
        >
          <ElOption label="启用" :value="1" />
          <ElOption label="禁用" :value="0" />
        </ElSelect>
        <ElButton type="primary" @click="handleSearch">查询</ElButton>
        <ElButton @click="handleReset">重置</ElButton>
        <div class="search-spacer"></div>
        <ElButton v-access:code="'system:role:create'" type="primary" @click="openCreate">
          新增角色
        </ElButton>
      </div>
    </ElCard>

    <ElCard shadow="never" class="table-card">
      <ElTable v-loading="loading" :data="roles" border stripe>
        <ElTableColumn label="角色编码" min-width="140" prop="code" />
        <ElTableColumn label="角色名称" min-width="140" prop="name" />
        <ElTableColumn label="排序" min-width="80" prop="sort" />
        <ElTableColumn label="状态" min-width="90">
          <template #default="{ row }">
            <ElTag :type="row.status === 1 ? 'success' : 'info'">
              {{ row.status === 1 ? '启用' : '禁用' }}
            </ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn label="备注" min-width="180" prop="remark" show-overflow-tooltip />
        <ElTableColumn label="创建时间" min-width="170">
          <template #default="{ row }">{{ formatTime(row.createdAt) }}</template>
        </ElTableColumn>
        <ElTableColumn fixed="right" label="操作" width="330">
          <template #default="{ row }">
            <div class="action-cell">
              <ElButton
                v-access:code="'system:role:update'"
                link
                type="primary"
                @click="openEdit(row)"
              >
                编辑
              </ElButton>
              <ElButton
                v-access:code="'system:role:assign'"
                link
                type="primary"
                @click="openMenuDialog(row)"
              >
                分配菜单
              </ElButton>
              <ElButton
                v-access:code="'system:role:assign'"
                link
                type="primary"
                @click="openApiDialog(row)"
              >
                分配接口
              </ElButton>
              <ElButton
                v-access:code="'system:role:delete'"
                :disabled="isBuiltin(row.code)"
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
          @current-change="loadRoles"
          @size-change="handleSizeChange"
        />
      </div>
    </ElCard>

    <ElDialog
      v-model="dialogVisible"
      :title="isEdit ? '编辑角色' : '新增角色'"
      destroy-on-close
      width="520px"
      @closed="formRef?.clearValidate()"
    >
      <ElForm ref="formRef" :model="form" :rules="rules" label-width="88px">
        <ElFormItem label="角色编码" prop="code">
          <ElInput
            v-model="form.code"
            :disabled="isEdit && isBuiltin(editCode)"
            maxlength="50"
            placeholder="如 operator"
          />
        </ElFormItem>
        <ElFormItem label="角色名称" prop="name">
          <ElInput v-model="form.name" maxlength="50" placeholder="请输入角色名称" />
        </ElFormItem>
        <ElFormItem label="排序" prop="sort">
          <ElInputNumber v-model="form.sort" :min="0" :step="1" controls-position="right" />
        </ElFormItem>
        <ElFormItem label="状态" prop="status">
          <ElSwitch
            v-model="form.status"
            :active-value="1"
            :disabled="isEdit && editCode === 'super_admin'"
            :inactive-value="0"
            active-text="启用"
            inactive-text="禁用"
          />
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

    <ElDialog v-model="menuDialogVisible" destroy-on-close title="分配菜单" width="480px">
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
        <div v-else-if="!menuLoading" class="empty-tip">暂无菜单</div>
      </div>
      <template #footer>
        <ElButton @click="menuDialogVisible = false">取消</ElButton>
        <ElButton :loading="menuSubmitting" type="primary" @click="submitMenus">
          确定
        </ElButton>
      </template>
    </ElDialog>

    <ElDialog v-model="apiDialogVisible" destroy-on-close title="分配接口" width="860px">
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
        <ElTableColumn label="接口名称" min-width="150" prop="name" />
        <ElTableColumn label="方法" min-width="90" prop="method" />
        <ElTableColumn label="路径" min-width="220" prop="path" />
        <ElTableColumn label="分组" min-width="100" prop="group" />
      </ElTable>
      <div v-else-if="!apiLoading" class="empty-tip">暂无接口，请先同步接口</div>
      <template #footer>
        <ElButton @click="apiDialogVisible = false">取消</ElButton>
        <ElButton :loading="apiSubmitting" type="primary" @click="submitApis">
          确定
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
