<script setup lang="ts">
import { SUPPORT_LANGUAGES } from '@vben/constants';
import { Languages } from '@vben/icons';
import { $t } from '@vben/locales';
import { preferences } from '@vben/preferences';

import { VbenDropdownRadioMenu, VbenIconButton } from '@vben-core/shadcn-ui';

import { changeAppLocale } from './change-app-locale';

defineOptions({
  name: 'LanguageToggle',
});

async function handleUpdate(value: string | undefined) {
  await changeAppLocale(value);
}
</script>

<template>
  <div>
    <VbenDropdownRadioMenu
      :menus="SUPPORT_LANGUAGES"
      :model-value="preferences.app.locale"
      @reselect="changeAppLocale($event)"
      @update:model-value="handleUpdate"
    >
      <VbenIconButton
        :aria-label="$t('preferences.widget.languageToggle')"
        class="hover:animate-[shrink_0.3s_ease-in-out]"
      >
        <Languages class="size-4 text-foreground" />
      </VbenIconButton>
    </VbenDropdownRadioMenu>
  </div>
</template>
