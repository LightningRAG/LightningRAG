export const DEFAULT_LOCALE = 'en'
export const STORAGE_KEY = 'lightningrag-locale'

/**
 * Single source of truth for all supported UI & API locales.
 * Order matches the language selector dropdown across the app.
 */
export const LOCALE_OPTIONS = [
  {
    code: 'en',
    label: 'English',
    bcp47: 'en-US',
    htmlLang: 'en',
    acceptLanguage: 'en-US,en;q=0.9'
  },
  {
    code: 'zh-CN',
    label: '简体中文',
    bcp47: 'zh-CN',
    htmlLang: 'zh-CN',
    acceptLanguage: 'zh-CN,zh;q=0.9,en;q=0.8'
  },
  {
    code: 'zh-TW',
    label: '繁體中文',
    bcp47: 'zh-TW',
    htmlLang: 'zh-TW',
    acceptLanguage: 'zh-TW,zh-Hant;q=0.9,en;q=0.8'
  },
  {
    code: 'ja',
    label: '日本語',
    bcp47: 'ja-JP',
    htmlLang: 'ja',
    acceptLanguage: 'ja,en;q=0.8'
  },
  {
    code: 'ko',
    label: '한국어',
    bcp47: 'ko-KR',
    htmlLang: 'ko',
    acceptLanguage: 'ko,en;q=0.8'
  },
  {
    code: 'fr',
    label: 'Français',
    bcp47: 'fr-FR',
    htmlLang: 'fr',
    acceptLanguage: 'fr,en;q=0.8'
  },
  {
    code: 'de',
    label: 'Deutsch',
    bcp47: 'de-DE',
    htmlLang: 'de',
    acceptLanguage: 'de,en;q=0.8'
  },
  {
    code: 'es',
    label: 'Español',
    bcp47: 'es-ES',
    htmlLang: 'es',
    acceptLanguage: 'es,en;q=0.8'
  },
  {
    code: 'it',
    label: 'Italiano',
    bcp47: 'it-IT',
    htmlLang: 'it',
    acceptLanguage: 'it,en;q=0.8'
  },
  {
    code: 'pt-BR',
    label: 'Português (Brasil)',
    bcp47: 'pt-BR',
    htmlLang: 'pt-BR',
    acceptLanguage: 'pt-BR,pt;q=0.9,en;q=0.8'
  },
  {
    code: 'ru',
    label: 'Русский',
    bcp47: 'ru-RU',
    htmlLang: 'ru',
    acceptLanguage: 'ru,en;q=0.8'
  },
  {
    code: 'vi',
    label: 'Tiếng Việt',
    bcp47: 'vi-VN',
    htmlLang: 'vi',
    acceptLanguage: 'vi,en;q=0.8'
  },
  {
    code: 'th',
    label: 'ไทย',
    bcp47: 'th-TH',
    htmlLang: 'th',
    acceptLanguage: 'th,en;q=0.8'
  },
  {
    code: 'id',
    label: 'Bahasa Indonesia',
    bcp47: 'id-ID',
    htmlLang: 'id',
    acceptLanguage: 'id,en;q=0.8'
  }
]

export const SUPPORTED_LOCALES = LOCALE_OPTIONS.map((o) => o.code)

export const LOCALE_META = Object.fromEntries(
  LOCALE_OPTIONS.map((o) => [o.code, o])
)

/** Primary Accept-Language values per app locale (sent to Go API i18n middleware) */
export const LOCALE_ACCEPT_LANGUAGE = Object.fromEntries(
  LOCALE_OPTIONS.map((o) => [o.code, o.acceptLanguage])
)
