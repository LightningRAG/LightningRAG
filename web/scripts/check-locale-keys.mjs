/**
 * Validates all JSON locale bundles under web/src/locale/locales/:
 *  1. Every locale in SUPPORTED_LOCALES exists and is valid JSON.
 *  2. Exact key parity with en.json (no missing or extra keys).
 *  3. Exact interpolation placeholder parity (e.g. {date}, {n}, {name}).
 *  4. Prints per-locale translation coverage statistics.
 */
import fs from 'fs'
import path from 'path'
import { fileURLToPath } from 'url'
import { SUPPORTED_LOCALES, DEFAULT_LOCALE } from '../src/locale/constants.js'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const localesDir = path.join(__dirname, '../src/locale/locales')

function flatten(obj, prefix = '', out = {}) {
  if (obj === null || obj === undefined) return out
  if (typeof obj !== 'object' || Array.isArray(obj)) {
    out[prefix] = obj
    return out
  }
  for (const k of Object.keys(obj)) {
    const p = prefix ? `${prefix}.${k}` : k
    flatten(obj[k], p, out)
  }
  return out
}

const LITERAL_PLACEHOLDER_KEYS = new Set([
  'tools.skills.snippetInputToken',
  'rag.flowEditor.panel.phListUpstream',
  'rag.flowEditor.panel.refPanelTip'
])

function extractPlaceholders(str) {
  if (typeof str !== 'string') return []
  const matches = str.match(/\{[a-zA-Z_][a-zA-Z0-9_]*\}/g) || []
  return [...new Set(matches)].sort()
}

const enPath = path.join(localesDir, `${DEFAULT_LOCALE}.json`)
const en = JSON.parse(fs.readFileSync(enPath, 'utf8'))
const baseFlat = flatten(en)
const baseKeys = Object.keys(baseFlat)
const baseKeySet = new Set(baseKeys)

let failed = false

for (const code of SUPPORTED_LOCALES) {
  const filePath = path.join(localesDir, `${code}.json`)
  if (!fs.existsSync(filePath)) {
    console.error(`[locale:check] ${code}: missing file ${filePath}`)
    failed = true
    continue
  }
  let data
  try {
    data = JSON.parse(fs.readFileSync(filePath, 'utf8'))
  } catch (err) {
    console.error(`[locale:check] ${code}: invalid JSON: ${err.message}`)
    failed = true
    continue
  }
  if (code === DEFAULT_LOCALE) continue

  const flat = flatten(data)
  const keys = Object.keys(flat)
  const keySet = new Set(keys)

  const missing = baseKeys.filter((k) => !keySet.has(k))
  const extra = keys.filter((k) => !baseKeySet.has(k))
  const badPlaceholders = []
  let identicalCount = 0

  for (const k of baseKeys) {
    if (!keySet.has(k)) continue
    const bv = baseFlat[k]
    const lv = flat[k]
    if (lv === bv) identicalCount++
    if (!LITERAL_PLACEHOLDER_KEYS.has(k)) {
      const bp = extractPlaceholders(bv)
      const lp = extractPlaceholders(lv)
      if (bp.join(',') !== lp.join(',')) {
        badPlaceholders.push(`${k} (expected [${bp.join(', ')}], got [${lp.join(', ')}])`)
      }
    }
  }

  if (missing.length || extra.length || badPlaceholders.length) {
    failed = true
    console.error(
      `[locale:check] ${code}: missing=${missing.length}, extra=${extra.length}, placeholderMismatch=${badPlaceholders.length}`
    )
    if (missing.length) console.error('  missing (first 20):', missing.slice(0, 20).join(', '))
    if (extra.length) console.error('  extra (first 20):', extra.slice(0, 20).join(', '))
    if (badPlaceholders.length) {
      console.error('  placeholder mismatches (first 10):', badPlaceholders.slice(0, 10).join('; '))
    }
  } else {
    const pct = (((baseKeys.length - identicalCount) / baseKeys.length) * 100).toFixed(1)
    console.log(`[locale:check] ${code.padEnd(6)} OK — ${keys.length} keys (${pct}% localized)`)
  }
}

if (failed) {
  console.error('[locale:check] failed')
  process.exit(1)
}

console.log(`[locale:check] ALL OK — ${SUPPORTED_LOCALES.length} locales × ${baseKeys.length} keys.`)
