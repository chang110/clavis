<!-- 约定
职责：系统用户管理页面，支持搜索分页、新增/编辑、重置密码、启用禁用与删除。
该改哪里：修改页面字段或交互时编辑本文件；接口在 src/api/system/user.ts，角色选项来自 src/api/system/role.ts。
禁止事项：不要在前端绕过后端校验；不要恢复 mock 数据；按钮权限码须与 docs/permissions.md 一致。
相关文档：docs/frontend.md、docs/permissions.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type { FormInstance, FormRules } from 'element-plus';

import type { RoleApi } from '#/api/system/role';
import type { UserApi } from '#/api/system/user';

import { onMounted, reactive, ref } from 'vue';

import { useAccessStore } from '@vben/stores';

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
  ElSwitch,
  ElTable,
  ElTableColumn,
  ElTag,
} from 'element-plus';

import { getRoleListApi } from '#/api/system/role';
import {
  createUserApi,
  deleteUserApi,
  getUserApi,
  getUserListApi,
  resetUserPasswordApi,
  updateUserApi,
  updateUserStatusApi,
} from '#/api/system/user';

interface UserForm {
  avatar: string;
  email: string;
  nickname: string;
  password: string;
  phone: string;
  remark: string;
  roleIds: number[];
  status: number;
  username: string;
}

defineOptions({ name: 'SystemUser' });

const loading = ref(false);
const users = ref<UserApi.UserItem[]>([]);
const total = ref(0);
const roleOptions = ref<RoleApi.RoleItem[]>([]);
const accessStore = useAccessStore();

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

function emptyForm(): UserForm {
  return {
    avatar: '',
    email: '',
    nickname: '',
    password: '',
    phone: '',
    remark: '',
    roleIds: [],
    status: 1,
    username: '',
  };
}

const dialogVisible = ref(false);
const isEdit = ref(false);
const editId = ref(0);
const editUsername = ref('');
const submitting = ref(false);
const formRef = ref<FormInstance>();
const form = reactive<UserForm>(emptyForm());

const rules: FormRules = {
  username: [
    { message: '请输入用户名', required: true, trigger: 'blur' },
    { max: 32, message: '用户名长度必须在3到32位之间', min: 3, trigger: 'blur' },
  ],
  password: [
    { message: '请输入密码', required: true, trigger: 'blur' },
    { max: 64, message: '密码长度必须在6到64位之间', min: 6, trigger: 'blur' },
  ],
  email: [{ message: '请输入正确的邮箱地址', trigger: 'blur', type: 'email' }],
};

const resetVisible = ref(false);
const resetTarget = ref<null | UserApi.UserItem>(null);
const resetSubmitting = ref(false);
const resetFormRef = ref<FormInstance>();
const resetForm = reactive({ password: '' });
const resetRules: FormRules = {
  password: [
    { message: '请输入新密码', required: true, trigger: 'blur' },
    { max: 64, message: '密码长度必须在6到64位之间', min: 6, trigger: 'blur' },
  ],
};

function normalizeQuery() {
  return {
    keyword: query.keyword.trim() || undefined,
    page: query.page,
    pageSize: query.pageSize,
    status: typeof query.status === 'number' ? query.status : undefined,
  };
}

async function loadUsers() {
  loading.value = true;
  try {
    const result = await getUserListApi(normalizeQuery());
    users.value = result.list;
    total.value = result.total;
  } catch {
    users.value = [];
    total.value = 0;
  } finally {
    loading.value = false;
  }
}

async function loadRoles() {
  // 只读用户没有角色列表权限时跳过请求，避免页面加载就产生 403；角色列回退显示角色 ID。
  if (!accessStore.accessCodes.includes('system:role:list')) {
    roleOptions.value = [];
    return;
  }
  try {
    const result = await getRoleListApi({ page: 1, pageSize: 100 });
    roleOptions.value = result.list;
  } catch {
    roleOptions.value = [];
  }
}

function handleSearch() {
  query.page = 1;
  loadUsers();
}

function handleReset() {
  query.keyword = '';
  query.status = undefined;
  query.page = 1;
  loadUsers();
}

function handleSizeChange() {
  query.page = 1;
  loadUsers();
}

function roleName(id: number) {
  return roleOptions.value.find((item) => item.id === id)?.name ?? String(id);
}

function formatTime(value: null | string) {
  return value ? value.replace('T', ' ').slice(0, 19) : '-';
}

function openCreate() {
  isEdit.value = false;
  editId.value = 0;
  editUsername.value = '';
  Object.assign(form, emptyForm());
  dialogVisible.value = true;
}

async function openEdit(row: UserApi.UserItem) {
  try {
    const detail = await getUserApi(row.id);
    isEdit.value = true;
    editId.value = detail.id;
    editUsername.value = detail.username;
    Object.assign(form, {
      avatar: detail.avatar,
      email: detail.email,
      nickname: detail.nickname,
      password: '',
      phone: detail.phone,
      remark: detail.remark,
      roleIds: [...detail.roleIds],
      status: detail.status,
      username: detail.username,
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
    if (isEdit.value) {
      await updateUserApi(editId.value, {
        avatar: form.avatar.trim(),
        email: form.email.trim(),
        nickname: form.nickname.trim(),
        phone: form.phone.trim(),
        remark: form.remark.trim(),
        roleIds: form.roleIds,
        status: form.status,
      });
      ElMessage.success('更新成功');
    } else {
      await createUserApi({
        avatar: form.avatar.trim(),
        email: form.email.trim(),
        nickname: form.nickname.trim(),
        password: form.password,
        phone: form.phone.trim(),
        remark: form.remark.trim(),
        roleIds: form.roleIds,
        status: form.status,
        username: form.username.trim(),
      });
      ElMessage.success('创建成功');
    }
    dialogVisible.value = false;
    await loadUsers();
  } catch {
    // 请求层已提示
  } finally {
    submitting.value = false;
  }
}

async function handleStatusChange(
  row: UserApi.UserItem,
  value: boolean | number | string,
) {
  const nextStatus = value ? 1 : 0;
  try {
    await updateUserStatusApi(row.id, nextStatus);
    row.status = nextStatus;
    ElMessage.success(nextStatus === 1 ? '已启用' : '已禁用');
  } catch {
    // 请求层已提示，开关保持原状态
  }
}

function openReset(row: UserApi.UserItem) {
  resetTarget.value = row;
  resetForm.password = '';
  resetVisible.value = true;
}

async function submitReset() {
  if (!resetFormRef.value || !resetTarget.value) return;
  const valid = await resetFormRef.value.validate().catch(() => false);
  if (!valid) return;
  resetSubmitting.value = true;
  try {
    await resetUserPasswordApi(resetTarget.value.id, resetForm.password);
    ElMessage.success('密码重置成功');
    resetVisible.value = false;
  } catch {
    // 请求层已提示
  } finally {
    resetSubmitting.value = false;
  }
}

async function handleDelete(row: UserApi.UserItem) {
  try {
    await ElMessageBox.confirm(
      '确认删除用户「' + row.username + '」吗？',
      '提示',
      { cancelButtonText: '取消', confirmButtonText: '删除', type: 'warning' },
    );
  } catch {
    return;
  }
  try {
    await deleteUserApi(row.id);
    ElMessage.success('删除成功');
    if (users.value.length === 1 && query.page > 1) query.page -= 1;
    await loadUsers();
  } catch {
    // 请求层已提示
  }
}

onMounted(async () => {
  await Promise.all([loadRoles(), loadUsers()]);
});
</script>

<template>
  <div class="user-page">
    <ElCard shadow="never" class="search-card">
      <div class="search-row">
        <ElInput
          v-model="query.keyword"
          class="search-item"
          clearable
          placeholder="搜索用户名/昵称/邮箱/手机号"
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
        <ElButton v-access:code="'system:user:create'" type="primary" @click="openCreate">
          新增用户
        </ElButton>
      </div>
    </ElCard>

    <ElCard shadow="never" class="table-card">
      <ElTable v-loading="loading" :data="users" border stripe>
        <ElTableColumn label="用户名" min-width="120" prop="username" />
        <ElTableColumn label="昵称" min-width="120" prop="nickname" />
        <ElTableColumn label="角色" min-width="160">
          <template #default="{ row }">
            <ElTag
              v-for="roleId in row.roleIds"
              :key="roleId"
              class="role-tag"
              type="info"
            >
              {{ roleName(roleId) }}
            </ElTag>
            <span v-if="row.roleIds.length === 0">-</span>
          </template>
        </ElTableColumn>
        <ElTableColumn label="邮箱" min-width="180" prop="email" />
        <ElTableColumn label="手机号" min-width="130" prop="phone" />
        <ElTableColumn label="状态" min-width="140">
          <template #default="{ row }">
            <div class="status-cell">
              <ElTag :type="row.status === 1 ? 'success' : 'info'">
                {{ row.status === 1 ? '启用' : '禁用' }}
              </ElTag>
              <ElSwitch
                v-access:code="'system:user:update'"
                :disabled="row.username === 'admin'"
                :model-value="row.status === 1"
                @change="(value) => handleStatusChange(row, value)"
              />
            </div>
          </template>
        </ElTableColumn>
        <ElTableColumn label="创建时间" min-width="170">
          <template #default="{ row }">{{ formatTime(row.createdAt) }}</template>
        </ElTableColumn>
        <ElTableColumn fixed="right" label="操作" width="260">
          <template #default="{ row }">
            <div class="action-cell">
              <ElButton
                v-access:code="'system:user:update'"
                link
                type="primary"
                @click="openEdit(row)"
              >
                编辑
              </ElButton>
              <ElButton
                v-access:code="'system:user:reset-password'"
                link
                type="primary"
                @click="openReset(row)"
              >
                重置密码
              </ElButton>
              <ElButton
                v-access:code="'system:user:delete'"
                :disabled="row.username === 'admin'"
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
          @current-change="loadUsers"
          @size-change="handleSizeChange"
        />
      </div>
    </ElCard>

    <ElDialog
      v-model="dialogVisible"
      :title="isEdit ? '编辑用户' : '新增用户'"
      destroy-on-close
      width="560px"
      @closed="formRef?.clearValidate()"
    >
      <ElForm ref="formRef" :model="form" :rules="rules" label-width="88px">
        <ElFormItem v-if="!isEdit" label="用户名" prop="username">
          <ElInput v-model="form.username" maxlength="32" placeholder="3-32 位用户名" />
        </ElFormItem>
        <ElFormItem v-if="!isEdit" label="密码" prop="password">
          <ElInput
            v-model="form.password"
            maxlength="64"
            placeholder="6-64 位密码"
            show-password
            type="password"
          />
        </ElFormItem>
        <ElFormItem label="昵称" prop="nickname">
          <ElInput v-model="form.nickname" placeholder="请输入昵称" />
        </ElFormItem>
        <ElFormItem label="头像" prop="avatar">
          <ElInput v-model="form.avatar" placeholder="头像地址（可选）" />
        </ElFormItem>
        <ElFormItem label="邮箱" prop="email">
          <ElInput v-model="form.email" placeholder="请输入邮箱" />
        </ElFormItem>
        <ElFormItem label="手机号" prop="phone">
          <ElInput v-model="form.phone" placeholder="请输入手机号" />
        </ElFormItem>
        <ElFormItem label="角色" prop="roleIds">
          <ElSelect
            v-model="form.roleIds"
            collapse-tags
            multiple
            placeholder="请选择角色"
            style="width: 100%"
          >
            <ElOption
              v-for="role in roleOptions"
              :key="role.id"
              :label="role.name"
              :value="role.id"
            />
          </ElSelect>
        </ElFormItem>
        <ElFormItem label="状态" prop="status">
          <ElSwitch
            v-model="form.status"
            :active-value="1"
            :disabled="isEdit && editUsername === 'admin'"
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

    <ElDialog v-model="resetVisible" destroy-on-close title="重置密码" width="420px">
      <ElForm
        ref="resetFormRef"
        :model="resetForm"
        :rules="resetRules"
        label-width="80px"
      >
        <ElFormItem label="新密码" prop="password">
          <ElInput
            v-model="resetForm.password"
            maxlength="64"
            placeholder="6-64 位新密码"
            show-password
            type="password"
          />
        </ElFormItem>
      </ElForm>
      <template #footer>
        <ElButton @click="resetVisible = false">取消</ElButton>
        <ElButton :loading="resetSubmitting" type="primary" @click="submitReset">
          确定
        </ElButton>
      </template>
    </ElDialog>
  </div>
</template>

<style scoped>
.user-page {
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

.role-tag {
  margin-right: 4px;
}

.status-cell {
  display: flex;
  gap: 8px;
  align-items: center;
}

.action-cell {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}
</style>
