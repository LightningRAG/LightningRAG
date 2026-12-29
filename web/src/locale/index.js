import { shallowRef } from 'vue'
import { createI18n } from 'vue-i18n'
import {
  DEFAULT_LOCALE,
  SUPPORTED_LOCALES,
  STORAGE_KEY,
  LOCALE_ACCEPT_LANGUAGE,
  LOCALE_META,
  LOCALE_OPTIONS
} from './constants.js'
import { getInitialLocale } from './resolve.js'
import { loadElementLocale, getLoadedElementLocale } from './element-locale.js'
import en from './locales/en.json'

/**
 * Vite code-split lazy loaders for each JSON locale bundle.
 * Only English is bundled synchronously as the guaranteed fallback;
 * all other locales are fetched on demand as separate async chunks.
 */
const localeLoaders = {
  en: () => Promise.resolve({ default: en }),
  'zh-CN': () => import('./locales/zh-CN.json'),
  'zh-TW': () => import('./locales/zh-TW.json'),
  ja: () => import('./locales/ja.json'),
  ko: () => import('./locales/ko.json'),
  fr: () => import('./locales/fr.json'),
  de: () => import('./locales/de.json'),
  es: () => import('./locales/es.json'),
  it: () => import('./locales/it.json'),
  'pt-BR': () => import('./locales/pt-BR.json'),
  ru: () => import('./locales/ru.json'),
  vi: () => import('./locales/vi.json'),
  th: () => import('./locales/th.json'),
  id: () => import('./locales/id.json')
}

const loadedLocales = new Set([DEFAULT_LOCALE])
const pendingLoads = new Map()
let latestSwitchToken = 0

const initialLocale = getInitialLocale()

export const i18n = createI18n({
  legacy: false,
  locale: DEFAULT_LOCALE,
  fallbackLocale: {
    'zh-TW': ['zh-CN', DEFAULT_LOCALE],
    default: [DEFAULT_LOCALE]
  },
  fallbackWarn: false,
  missingWarn: false,
  globalInjection: true,
  messages: {
    [DEFAULT_LOCALE]: en
  }
})

/** Reactive Element Plus locale ref bound in App.vue */
export const currentElementLocale = shallowRef(getLoadedElementLocale(DEFAULT_LOCALE))

async function ensureMessagesLoaded(code) {
  if (loadedLocales.has(code)) return
  if (pendingLoads.has(code)) {
    return pendingLoads.get(code)
  }
  const loader = localeLoaders[code]
  if (!loader) return

  const task = (async () => {
    try {
      const mod = await loader()
      const msgs = mod?.default || mod
      if (msgs && typeof msgs === 'object') {
        i18n.global.setLocaleMessage(code, msgs)
        loadedLocales.add(code)
      }
    } finally {
      pendingLoads.delete(code)
    }
  })()

  pendingLoads.set(code, task)
  return task
}

/**
 * Load a locale's JSON bundle and Element Plus locale chunk, then activate it.
 * Safe to call multiple times; deduplicates concurrent requests and guards against race conditions.
 */
export async function loadLocale(code) {
  const target = SUPPORTED_LOCALES.includes(code) ? code : DEFAULT_LOCALE
  const token = ++latestSwitchToken

  const tasks = [ensureMessagesLoaded(target), loadElementLocale(target)]
  if (target === 'zh-TW') {
    tasks.push(ensureMessagesLoaded('zh-CN'))
  }
  const [, elLocale] = await Promise.all(tasks)

  if (token !== latestSwitchToken) {
    return i18n.global.locale.value
  }

  i18n.global.locale.value = target
  currentElementLocale.value = elLocale
  if (typeof document !== 'undefined') {
    document.documentElement.lang = validatorHtmlLangFromLocale(target)
  }
  return target
}

/**
 * Switch the active UI locale (lazy-loads the locale chunk if needed) and persist choice.
 * @param {string} code
 * @param {boolean} persistUserChoice - false when only syncing document (e.g. tests)
 */
export async function setLocale(code, persistUserChoice = true) {
  if (!SUPPORTED_LOCALES.includes(code)) return i18n.global.locale.value
  if (persistUserChoice) {
    try {
      localStorage.setItem(STORAGE_KEY, code)
    } catch {
      /* ignore */
    }
  }
  return loadLocale(code)
}

/** Preload the initial resolved locale before mounting the Vue app. */
export function initI18n() {
  return loadLocale(initialLocale)
}

export function validatorHtmlLangFromLocale(code) {
  return LOCALE_META[code]?.htmlLang || DEFAULT_LOCALE
}

export { getInitialLocale, resolveBrowserLocale, normalizeLocale } from './resolve.js'
export {
  SUPPORTED_LOCALES,
  DEFAULT_LOCALE,
  STORAGE_KEY,
  LOCALE_ACCEPT_LANGUAGE,
  LOCALE_META,
  LOCALE_OPTIONS
} from './constants.js'
export {
  toBCP47,
  formatLocalizedDate,
  formatLocalizedDateTime,
  formatLocalizedNumber
} from './format.js'

/** Value for the Accept-Language HTTP header from the active UI locale */
export function getAcceptLanguageHeader() {
  try {
    const code = i18n.global.locale.value
    return LOCALE_ACCEPT_LANGUAGE[code] || LOCALE_ACCEPT_LANGUAGE.en
  } catch {
    return LOCALE_ACCEPT_LANGUAGE.en
  }
}

/** Same locale headers as axios interceptors — use on raw fetch() so API messages match UI language */
export function getLocaleHeaders() {
  try {
    return {
      'X-Locale': i18n.global.locale.value,
      'Accept-Language': getAcceptLanguageHeader()
    }
  } catch {
    return {
      'X-Locale': DEFAULT_LOCALE,
      'Accept-Language': LOCALE_ACCEPT_LANGUAGE.en
    }
  }
}
