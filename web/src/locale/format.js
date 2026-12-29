import { LOCALE_META, DEFAULT_LOCALE } from './constants.js'

/** Convert an app locale code (e.g. 'ja') to its BCP-47 tag (e.g. 'ja-JP'). */
export function toBCP47(code) {
  return LOCALE_META[code]?.bcp47 || LOCALE_META[DEFAULT_LOCALE].bcp47
}

export function formatLocalizedDate(value, localeCode, options) {
  const date = value instanceof Date ? value : new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  try {
    return new Intl.DateTimeFormat(
      toBCP47(localeCode),
      options || { year: 'numeric', month: '2-digit', day: '2-digit' }
    ).format(date)
  } catch {
    return date.toISOString().slice(0, 10)
  }
}

export function formatLocalizedDateTime(value, localeCode, options) {
  const date = value instanceof Date ? value : new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  try {
    return new Intl.DateTimeFormat(
      toBCP47(localeCode),
      options || {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit'
      }
    ).format(date)
  } catch {
    return date.toISOString()
  }
}

export function formatLocalizedNumber(value, localeCode, options) {
  const num = Number(value)
  if (Number.isNaN(num)) return String(value ?? '')
  try {
    return new Intl.NumberFormat(toBCP47(localeCode), options).format(num)
  } catch {
    return String(num)
  }
}
