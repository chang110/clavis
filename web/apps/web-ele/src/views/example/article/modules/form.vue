<!-- 约定
职责：文章新增/编辑抽屉表单（VbenForm + useVbenDrawer）。
该改哪里：修改文章表单字段或校验时编辑本文件；接口在 src/api/example/article.ts。
禁止事项：不要在前端绕过后端校验；不要恢复 mock 数据；更新文章必须提交 0/1 状态。
相关文档：docs/frontend.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type { ArticleApi } from '#/api/example/article';

import { computed, nextTick, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { breakpointsTailwind, useBreakpoints } from '@vueuse/core';
import { ElMessage } from 'element-plus';

import { useVbenForm, z } from '#/adapter/form';
import {
  createArticleApi,
  updateArticleApi,
} from '#/api/example/article';

import { useFormSchema } from '../data';

defineOptions({ name: 'ExampleArticleForm' });

const emit = defineEmits<{ success: [] }>();

const isEdit = ref(false);
const articleId = ref(0);

const schema = useFormSchema().map((item) => {
  if (item.fieldName === 'title') {
    return {
      ...item,
      rules: z
        .string()
        .min(1, $t('page.example.article.titleRequired'))
        .max(200, $t('page.example.article.titleLength')),
    };
  }
  return item;
});

const breakpoints = useBreakpoints(breakpointsTailwind);
const isHorizontal = computed(() => breakpoints.greaterOrEqual('md').value);

const [Form, formApi] = useVbenForm({
  commonConfig: {
    colon: true,
    formItemClass: 'col-span-2 md:col-span-1',
  },
  schema,
  showDefaultActions: false,
  wrapperClass: 'grid-cols-2 gap-x-4',
});

const [Drawer, drawerApi] = useVbenDrawer({
  onConfirm: onSubmit,
  async onOpenChange(isOpen) {
    if (!isOpen) return;
    const data = drawerApi.getData<{
      article?: ArticleApi.ArticleItem;
      isEdit?: boolean;
    }>();
    isEdit.value = Boolean(data?.isEdit && data?.article);
    articleId.value = data?.article?.id ?? 0;
    formApi.resetForm();
    await nextTick();
    if (data?.article) {
      formApi.setValues({
        author: data.article.author ?? '',
        category: data.article.category ?? '',
        content: data.article.content ?? '',
        status: data.article.status,
        title: data.article.title ?? '',
      });
    }
  },
});

async function onSubmit() {
  const { valid } = await formApi.validate();
  if (!valid) return;
  const values = await formApi.getValues();
  const payload: ArticleApi.SaveParams = {
    author: String(values.author ?? '').trim(),
    category: String(values.category ?? ''),
    content: String(values.content ?? ''),
    status: Number(values.status ?? 1),
    title: String(values.title ?? '').trim(),
  };
  drawerApi.lock();
  try {
    if (isEdit.value && articleId.value) {
      await updateArticleApi(articleId.value, payload);
      ElMessage.success($t('page.common.updateSuccess'));
    } else {
      await createArticleApi(payload);
      ElMessage.success($t('page.common.createSuccess'));
    }
    drawerApi.close();
    emit('success');
  } catch {
    // 请求层已提示
  } finally {
    drawerApi.unlock();
  }
}

const getDrawerTitle = computed(() =>
  isEdit.value
    ? $t('page.example.article.editArticle')
    : $t('page.example.article.newArticleTitle'),
);
</script>

<template>
  <Drawer class="w-full max-w-200" :title="getDrawerTitle">
    <Form class="mx-4" :layout="isHorizontal ? 'horizontal' : 'vertical'" />
  </Drawer>
</template>
