import { i18n, DEFAULT_LOCALE } from '@/locale'
import { fmtTitle } from '@/utils/fmtRouterTitle'

/**
 * 侧栏 / Tab / 面包屑等展示用：若 meta.titleKey 存在且在当前或默认语言包中已定义，则用 vue-i18n；
 * 否则回退到数据库中的 meta.title，确保已有数据库中的自定义菜单不会显示原始 i18n key。
 * 与后端一致：英文缺省标题见 server/model/system/menu_default_title_en.go（DefaultMenuTitleEnglish）与 en.json → menu.names。
 * @param {Record<string, unknown>|undefined|null} meta
 * @param {{ params?: object, query?: object }} routeLike
 */
export function resolveMenuTitle(meta, routeLike) {
  if (!meta) return ''
  const key = meta.titleKey
  let base = String(meta.title ?? '')
  if (typeof key === 'string' && key.length > 0) {
    const active = i18n.global.locale.value
    if (i18n.global.te(key, active) || i18n.global.te(key, DEFAULT_LOCALE)) {
      base = i18n.global.t(key)
    } else if (!base) {
      base = key
    }
  }
  return fmtTitle(base, routeLike || {})
}
