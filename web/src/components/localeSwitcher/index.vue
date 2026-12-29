<template>
  <el-select
    v-if="variant === 'select'"
    :model-value="locale"
    :class="selectClass"
    @change="handleChange"
  >
    <el-option
      v-for="opt in LOCALE_OPTIONS"
      :key="opt.code"
      :label="opt.label"
      :value="opt.code"
    />
  </el-select>

  <el-tooltip
    v-else
    effect="dark"
    :content="$t('settings.language.label')"
    placement="bottom"
  >
    <div class="inline-block">
      <el-dropdown trigger="click" @command="handleChange">
        <span :class="triggerClass">
          <el-icon>
            <Icon icon="mdi:web" />
          </el-icon>
          <span v-if="showLabel" class="ml-1.5 text-xs font-medium">{{ currentLabel }}</span>
        </span>
        <template #dropdown>
          <el-dropdown-menu>
            <el-dropdown-item
              v-for="opt in LOCALE_OPTIONS"
              :key="opt.code"
              :command="opt.code"
            >
              <span class="flex items-center justify-between gap-6 min-w-[10rem]">
                <span>{{ opt.label }}</span>
                <el-icon v-if="locale === opt.code" class="text-[var(--el-color-primary)]">
                  <Check />
                </el-icon>
              </span>
            </el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
    </div>
  </el-tooltip>
</template>

<script setup>
  import { computed } from 'vue'
  import { useI18n } from 'vue-i18n'
  import { Check } from '@element-plus/icons-vue'
  import { Icon } from '@iconify/vue'
  import { LOCALE_OPTIONS, LOCALE_META, setLocale } from '@/locale'

  const props = defineProps({
    variant: {
      type: String,
      default: 'icon',
      validator: (v) => ['icon', 'select'].includes(v)
    },
    showLabel: {
      type: Boolean,
      default: false
    },
    selectClass: {
      type: String,
      default: 'w-full max-w-xs'
    },
    triggerClass: {
      type: String,
      default:
        'w-8 h-8 p-2 rounded-full flex items-center justify-center shadow border border-gray-200 dark:border-gray-600 cursor-pointer border-solid bg-white/90 dark:bg-slate-800/90 text-slate-700 dark:text-slate-200'
    }
  })

  const { locale } = useI18n()
  const currentLabel = computed(() => LOCALE_META[locale.value]?.label || locale.value)
  const handleChange = (code) => setLocale(code)

  defineOptions({
    name: 'LocaleSwitcher'
  })
</script>
