<!-- 约定
职责：示例文章管理页面，支持按标题/分类/状态筛选、分页、文章增删改。
该改哪里：修改页面交互或表单字段时编辑本文件；接口在 src/api/example/article.ts，分类选项来自字典 article_category。
禁止事项：不要在前端绕过后端校验；不要恢复 mock 数据；更新文章必须提交 0/1 状态；权限码须与 docs/permissions.md 一致。
相关文档：docs/frontend.md、docs/permissions.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type { FormInstance, FormRules } from 'element-plus';

import type { DictApi } from '#/api/system/dict';
import type { ArticleApi } from '#/api/example/article';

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
  ElSwitch,
  ElTable,
  ElTableColumn,
  ElTag,
} from 'element-plus';

import { getDictByTypeApi } from '#/api/system/dict';
import {
  createArticleApi,
  deleteArticleApi,
  getArticleApi,
  getArticleListApi,
  updateArticleApi,
} from '#/api/example/article';

interface ArticleForm {
  author: string;
  category: string;
  content: string;
  status: number;
  title: string;
}

defineOptions({ name: 'ExampleArticle' });

const loading = ref(false);
const articles = ref<ArticleApi.ArticleItem[]>([]);
const total = ref(0);
const categories = ref<DictApi.DictDataItem[]>([]);

const query = reactive<{
  category: string | undefined;
  keyword: string;
  page: number;
  pageSize: number;
  status: number | undefined;
}>({
  category: undefined,
  keyword: '',
  page: 1,
  pageSize: 20,
  status: undefined,
});

function emptyForm(): ArticleForm {
  return { author: '', category: '', content: '', status: 1, title: '' };
}

const dialogVisible = ref(false);
const isEdit = ref(false);
const editId = ref(0);
const submitting = ref(false);
const formRef = ref<FormInstance>();
const form = reactive<ArticleForm>(emptyForm());

const rules: FormRules = {
  title: [
    { message: '请输入文章标题', required: true, trigger: 'blur' },
    { max: 200, message: '文章标题不能超过200个字符', trigger: 'blur' },
  ],
};

function normalizeQuery() {
  return {
    category: query.category || undefined,
    keyword: query.keyword.trim() || undefined,
    page: query.page,
    pageSize: query.pageSize,
    status: typeof query.status === 'number' ? query.status : undefined,
  };
}

async function loadArticles() {
  loading.value = true;
  try {
    const result = await getArticleListApi(normalizeQuery());
    articles.value = result.list;
    total.value = result.total;
  } catch {
    articles.value = [];
    total.value = 0;
  } finally {
    loading.value = false;
  }
}

async function loadCategories() {
  try {
    categories.value = await getDictByTypeApi('article_category');
  } catch {
    categories.value = [];
  }
}

function handleSearch() {
  query.page = 1;
  loadArticles();
}

function handleReset() {
  query.keyword = '';
  query.category = undefined;
  query.status = undefined;
  query.page = 1;
  loadArticles();
}

function handleSizeChange() {
  query.page = 1;
  loadArticles();
}

function formatTime(value: null | string) {
  return value ? value.replace('T', ' ').slice(0, 19) : '-';
}

function categoryLabel(value: string) {
  if (!value) return '-';
  return categories.value.find((item) => item.value === value)?.label ?? value;
}

function openCreate() {
  isEdit.value = false;
  editId.value = 0;
  Object.assign(form, emptyForm());
  dialogVisible.value = true;
}

async function openEdit(row: ArticleApi.ArticleItem) {
  try {
    const detail = await getArticleApi(row.id);
    isEdit.value = true;
    editId.value = detail.id;
    Object.assign(form, {
      author: detail.author,
      category: detail.category,
      content: detail.content,
      status: detail.status,
      title: detail.title,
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
    const payload: ArticleApi.SaveParams = {
      author: form.author.trim(),
      category: form.category,
      content: form.content,
      status: form.status,
      title: form.title.trim(),
    };
    if (isEdit.value) {
      await updateArticleApi(editId.value, payload);
      ElMessage.success('更新成功');
    } else {
      await createArticleApi(payload);
      ElMessage.success('创建成功');
    }
    dialogVisible.value = false;
    await loadArticles();
  } catch {
    // 请求层已提示
  } finally {
    submitting.value = false;
  }
}

async function handleDelete(row: ArticleApi.ArticleItem) {
  try {
    await ElMessageBox.confirm(
      '确认删除文章「' + row.title + '」吗？',
      '提示',
      { cancelButtonText: '取消', confirmButtonText: '删除', type: 'warning' },
    );
  } catch {
    return;
  }
  try {
    await deleteArticleApi(row.id);
    ElMessage.success('删除成功');
    if (articles.value.length === 1 && query.page > 1) query.page -= 1;
    await loadArticles();
  } catch {
    // 请求层已提示
  }
}

onMounted(async () => {
  await Promise.all([loadCategories(), loadArticles()]);
});
</script>

<template>
  <div class="article-page">
    <ElCard shadow="never" class="search-card">
      <div class="search-row">
        <ElInput
          v-model="query.keyword"
          class="search-item"
          clearable
          placeholder="搜索文章标题"
          @keyup.enter="handleSearch"
        />
        <ElSelect
          v-model="query.category"
          class="search-item narrow"
          clearable
          placeholder="全部分类"
        >
          <ElOption
            v-for="item in categories"
            :key="item.value"
            :label="item.label"
            :value="item.value"
          />
        </ElSelect>
        <ElSelect v-model="query.status" class="search-item narrow" clearable placeholder="全部状态">
          <ElOption label="启用" :value="1" />
          <ElOption label="禁用" :value="0" />
        </ElSelect>
        <ElButton type="primary" @click="handleSearch">查询</ElButton>
        <ElButton @click="handleReset">重置</ElButton>
        <div class="search-spacer"></div>
        <ElButton v-access:code="'example:article:create'" type="primary" @click="openCreate">
          新增文章
        </ElButton>
      </div>
    </ElCard>

    <ElCard v-access:code="'example:article:list'" shadow="never" class="table-card">
      <ElTable v-loading="loading" :data="articles" border stripe>
        <ElTableColumn label="标题" min-width="220" prop="title" show-overflow-tooltip />
        <ElTableColumn label="分类" min-width="110">
          <template #default="{ row }">{{ categoryLabel(row.category) }}</template>
        </ElTableColumn>
        <ElTableColumn label="作者" min-width="110" prop="author" />
        <ElTableColumn label="状态" min-width="80">
          <template #default="{ row }">
            <ElTag :type="row.status === 1 ? 'success' : 'info'">
              {{ row.status === 1 ? '启用' : '禁用' }}
            </ElTag>
          </template>
        </ElTableColumn>
        <ElTableColumn label="创建时间" min-width="170">
          <template #default="{ row }">{{ formatTime(row.createdAt) }}</template>
        </ElTableColumn>
        <ElTableColumn fixed="right" label="操作" width="140">
          <template #default="{ row }">
            <div class="action-cell">
              <ElButton
                v-access:code="'example:article:update'"
                link
                type="primary"
                @click="openEdit(row)"
              >
                编辑
              </ElButton>
              <ElButton
                v-access:code="'example:article:delete'"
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
          @current-change="loadArticles"
          @size-change="handleSizeChange"
        />
      </div>
    </ElCard>

    <ElDialog
      v-model="dialogVisible"
      :title="isEdit ? '编辑文章' : '新增文章'"
      destroy-on-close
      width="620px"
      @closed="formRef?.clearValidate()"
    >
      <ElForm ref="formRef" :model="form" :rules="rules" label-width="88px">
        <ElFormItem label="标题" prop="title">
          <ElInput v-model="form.title" maxlength="200" placeholder="请输入文章标题" />
        </ElFormItem>
        <ElFormItem label="分类" prop="category">
          <ElSelect
            v-model="form.category"
            clearable
            placeholder="请选择分类"
            style="width: 100%"
          >
            <ElOption
              v-for="item in categories"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </ElSelect>
        </ElFormItem>
        <ElFormItem label="作者" prop="author">
          <ElInput v-model="form.author" maxlength="50" placeholder="请输入作者" />
        </ElFormItem>
        <ElFormItem label="状态" prop="status">
          <ElSwitch
            v-model="form.status"
            :active-value="1"
            :inactive-value="0"
            active-text="启用"
            inactive-text="禁用"
          />
        </ElFormItem>
        <ElFormItem label="正文" prop="content">
          <ElInput
            v-model="form.content"
            :rows="6"
            placeholder="请输入文章正文"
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
.article-page {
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
  width: 140px;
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
