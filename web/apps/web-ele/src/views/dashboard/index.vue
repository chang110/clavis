<!-- 约定
职责：Clavis 首页（Vben 风格）：欢迎卡片 + 系统统计卡片（数据来自 GET /system/stats）。
该改哪里：修改统计项或样式时编辑本文件；统计数据来自 src/api/system/stats.ts 的 getStatsApi。
禁止事项：不要引入其他开源管理框架命名；不要写死统计数字；业务路由由后端菜单下发。
相关文档：docs/frontend.md、docs/extension.md、AGENTS.md
-->
<script lang="ts" setup>
import type { StatsApi } from '#/api/system/stats';

import { computed, onMounted, ref } from 'vue';

import { IconifyIcon } from '@vben/icons';
import { i18n } from '@vben/locales';
import { useUserStore } from '@vben/stores';

import { getStatsApi } from '#/api/system/stats';
import { $t } from '#/locales';

defineOptions({ name: 'Dashboard' });

const userStore = useUserStore();
const loading = ref(false);
const stats = ref<null | StatsApi.Stats>(null);

const displayName = computed(
  () =>
    userStore.userInfo?.realName ||
    userStore.userInfo?.username ||
    $t('page.dashboard.defaultName'),
);
const avatar = computed(
  () => userStore.userInfo?.avatar || '/clavis-avatar.svg',
);

const dateParts = computed(() => {
  const locale = i18n.global.locale.value || 'zh-CN';
  const now = new Date();
  return {
    date: new Intl.DateTimeFormat(locale, {
      day: 'numeric',
      month: 'long',
    }).format(now),
    weekday: new Intl.DateTimeFormat(locale, { weekday: 'long' }).format(now),
  };
});

const cards = computed(() => [
  {
    icon: 'lucide:users',
    key: 'userCount',
    label: $t('page.dashboard.userCount'),
    value: stats.value?.userCount ?? 0,
  },
  {
    icon: 'lucide:shield',
    key: 'roleCount',
    label: $t('page.dashboard.roleCount'),
    value: stats.value?.roleCount ?? 0,
  },
  {
    icon: 'lucide:menu',
    key: 'menuCount',
    label: $t('page.dashboard.menuCount'),
    value: stats.value?.menuCount ?? 0,
  },
  {
    icon: 'lucide:plug',
    key: 'apiCount',
    label: $t('page.dashboard.apiCount'),
    value: stats.value?.apiCount ?? 0,
  },
  {
    icon: 'lucide:file-text',
    key: 'articleCount',
    label: $t('page.dashboard.articleCount'),
    value: stats.value?.articleCount ?? 0,
  },
]);

onMounted(async () => {
  loading.value = true;
  try {
    stats.value = await getStatsApi();
  } catch {
    stats.value = null;
  } finally {
    loading.value = false;
  }
});
</script>

<template>
  <div class="p-5">
    <div class="card-box p-4 py-6 lg:flex">
      <img
        :alt="$t('page.dashboard.avatarAlt')"
        class="size-20 shrink-0 rounded-full object-cover"
        :src="avatar"
      />
      <div class="flex flex-col justify-center md:mt-0 md:ml-6">
        <h1 class="text-md font-semibold md:text-xl">
          {{ $t('page.dashboard.welcome', { name: displayName }) }}
        </h1>
        <span class="mt-1 text-foreground/80">
          {{ $t('page.dashboard.subtitle') }}
        </span>
      </div>
      <div class="mt-4 flex flex-1 justify-end md:mt-0">
        <div class="flex flex-col justify-center text-right">
          <span class="text-foreground/80">{{ dateParts.weekday }}</span>
          <span class="text-2xl">{{ dateParts.date }}</span>
        </div>
      </div>
    </div>

    <div
      v-loading="loading"
      class="mt-5 grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-5"
    >
      <div
        v-for="item in cards"
        :key="item.key"
        class="card-box flex flex-col justify-between p-4"
      >
        <div class="flex items-center justify-between">
          <span class="text-base font-medium">{{ item.label }}</span>
          <IconifyIcon
            aria-hidden="true"
            class="size-8 shrink-0 text-primary"
            :icon="item.icon"
          />
        </div>
        <div class="mt-4 text-2xl font-semibold tabular-nums">
          {{ item.value }}
        </div>
      </div>
    </div>
  </div>
</template>
