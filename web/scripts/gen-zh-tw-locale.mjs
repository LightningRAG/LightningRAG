/**
 * Regenerate zh-TW.json locale from zh-CN.json using OpenCC (cn → tw).
 * Run from web/: npm run locale:zh-tw
 */
import * as OpenCC from 'opencc-js'
import { readFileSync, writeFileSync } from 'fs'
import { fileURLToPath } from 'url'
import { dirname, join } from 'path'

const __dirname = dirname(fileURLToPath(import.meta.url))
const root = join(__dirname, '..')

const zhCNPath = join(root, 'src/locale/locales/zh-CN.json')
const zhCN = JSON.parse(readFileSync(zhCNPath, 'utf8'))
const converter = OpenCC.Converter({ from: 'cn', to: 'tw' })

function convertDeep(value) {
  if (value === null || value === undefined) return value
  if (typeof value === 'string') return converter(value)
  if (Array.isArray(value)) return value.map(convertDeep)
  if (typeof value === 'object') {
    const out = {}
    for (const key of Object.keys(value)) {
      out[key] = convertDeep(value[key])
    }
    return out
  }
  return value
}

const zhTW = convertDeep(zhCN)
const outPath = join(root, 'src/locale/locales/zh-TW.json')
writeFileSync(outPath, `${JSON.stringify(zhTW, null, 2)}\n`, 'utf8')
console.log('Wrote', outPath)
