import en from 'element-plus/dist/locale/en.mjs'

/**
 * Lazy loaders for Element Plus locale modules so only the active language is downloaded.
 * English is kept synchronously loaded as the guaranteed fallback.
 */
const elementLocaleLoaders = {
  en: () => Promise.resolve({ default: en }),
  'zh-CN': () => import('element-plus/dist/locale/zh-cn.mjs'),
  'zh-TW': () => import('element-plus/dist/locale/zh-tw.mjs'),
  ja: () => import('element-plus/dist/locale/ja.mjs'),
  ko: () => import('element-plus/dist/locale/ko.mjs'),
  fr: () => import('element-plus/dist/locale/fr.mjs'),
  de: () => import('element-plus/dist/locale/de.mjs'),
  es: () => import('element-plus/dist/locale/es.mjs'),
  it: () => import('element-plus/dist/locale/it.mjs'),
  'pt-BR': () => import('element-plus/dist/locale/pt-br.mjs'),
  ru: () => import('element-plus/dist/locale/ru.mjs'),
  vi: () => import('element-plus/dist/locale/vi.mjs'),
  th: () => import('element-plus/dist/locale/th.mjs'),
  id: () => import('element-plus/dist/locale/id.mjs')
}

const elementLocaleCache = {
  en
}

export async function loadElementLocale(code) {
  if (elementLocaleCache[code]) {
    return elementLocaleCache[code]
  }
  const loader = elementLocaleLoaders[code]
  if (!loader) {
    return en
  }
  try {
    const mod = await loader()
    const loc = mod?.default || mod || en
    elementLocaleCache[code] = loc
    return loc
  } catch {
    return en
  }
}

export function getLoadedElementLocale(code) {
  return elementLocaleCache[code] || en
}

/** Backward-compatible map reference (populated dynamically as locales load, always includes en). */
export const elementLocaleMap = elementLocaleCache
