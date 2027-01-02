import type { SupportedLanguagesType } from '@vben/locales';

import { loadLocaleMessages } from '@vben/locales';
import { updatePreferences } from '@vben/preferences';

export async function changeAppLocale(value?: string, onApplied?: () => void) {
  if (!value) return false;

  try {
    const locale = value as SupportedLanguagesType;
    updatePreferences({ app: { locale } });
    await loadLocaleMessages(locale);
    onApplied?.();
    return true;
  } catch (error) {
    console.error(error);
    return false;
  }
}
