<template>
  <div class="flex items-center mx-4 gap-4">
    <el-tooltip class="" effect="dark" :content="$t('layout.tools.search')" placement="bottom">
        <span class="w-8 h-8 p-2 rounded-full flex items-center justify-center shadow border border-gray-200 dark:border-gray-600 cursor-pointer border-solid">
        <el-icon
            @click="handleCommand"
        >
        <Search />
      </el-icon>
        </span>

    </el-tooltip>

    <el-tooltip class="" effect="dark" :content="$t('layout.tools.systemSettings')" placement="bottom">
        <span class="w-8 h-8 p-2 rounded-full flex items-center justify-center shadow border border-gray-200 dark:border-gray-600 cursor-pointer border-solid">
         <el-icon
             @click="toggleSetting"
         >
        <Setting />
      </el-icon>
        </span>

    </el-tooltip>

    <el-tooltip class="" effect="dark" :content="$t('layout.tools.refresh')" placement="bottom">
      <span class="w-8 h-8 p-2 rounded-full flex items-center justify-center shadow border border-gray-200 dark:border-gray-600 cursor-pointer border-solid">
      <el-icon
          :class="showRefreshAnmite ? 'animate-spin' : ''"
          @click="toggleRefresh"
      >
        <Refresh />
      </el-icon>
      </span>

    </el-tooltip>

    <LocaleSwitcher />

    <el-tooltip
      class=""
      effect="dark"
      :content="$t('layout.tools.toggleTheme')"
      placement="bottom"
    >
      <span class="w-8 h-8 p-2 rounded-full flex items-center justify-center shadow border border-gray-200 dark:border-gray-600 cursor-pointer border-solid">
        <el-icon
            v-if="appStore.isDark"
            @click="appStore.toggleTheme(false)"
        >
        <Sunny />
      </el-icon>
      <el-icon
          v-else
          @click="appStore.toggleTheme(true)"
      >
        <Moon />
      </el-icon>
      </span>

    </el-tooltip>

    <lrag-setting v-model:drawer="showSettingDrawer"></lrag-setting>
    <command-menu ref="command" />
  </div>
</template>

<script setup>
  import { useAppStore } from '@/pinia'
  import LragSetting from '@/view/layout/setting/index.vue'
  import { ref, onBeforeUnmount } from 'vue'
  import { emitter } from '@/utils/bus.js'
  import CommandMenu from '@/components/commandMenu/index.vue'
  import LocaleSwitcher from '@/components/localeSwitcher/index.vue'

  const appStore = useAppStore()
  const showSettingDrawer = ref(false)
  const showRefreshAnmite = ref(false)
  const toggleRefresh = () => {
    showRefreshAnmite.value = true
    emitter.emit('reload')
    setTimeout(() => {
      showRefreshAnmite.value = false
    }, 1000)
  }

  const toggleSetting = () => {
    showSettingDrawer.value = true
  }

  const first = ref('')
  const command = ref()

  const handleCommand = () => {
    command.value.open()
  }
  const initPage = () => {
    // 判断当前用户的操作系统
    if (window.localStorage.getItem('osType') === 'WIN') {
      first.value = 'Ctrl'
    } else {
      first.value = '⌘'
    }
    window.addEventListener('keydown', handleKeyDown)
  }

  const handleKeyDown = (e) => {
    if (e.ctrlKey && e.key === 'k') {
      e.preventDefault()
      handleCommand()
    }
  }

  initPage()

  onBeforeUnmount(() => {
    window.removeEventListener('keydown', handleKeyDown)
  })
</script>

<style scoped lang="scss"></style>
