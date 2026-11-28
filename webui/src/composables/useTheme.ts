import { computed, ref } from 'vue'
import { Monitor, Moon, Sun } from 'lucide-vue-next'
import type { Component } from 'vue'

export type ThemeMode = 'system' | 'light' | 'dark'

const STORAGE_KEY = 'kc-theme'

function readStored(): ThemeMode {
  try {
    const value = localStorage.getItem(STORAGE_KEY)
    if (value === 'light' || value === 'dark') return value
  } catch {
    // Storage can be unavailable; the system theme still works.
  }
  return 'system'
}

const mode = ref<ThemeMode>(readStored())

function apply() {
  const root = document.documentElement
  if (mode.value === 'system') {
    delete root.dataset.theme
  } else {
    root.dataset.theme = mode.value
  }
  try {
    localStorage.setItem(STORAGE_KEY, mode.value)
  } catch {
    // Ignore storage failures.
  }
}

export function useTheme() {
  const label = computed(
    () => ({ system: 'System', light: 'Light', dark: 'Dark' })[mode.value],
  )
  const icon = computed<Component>(
    () => ({ system: Monitor, light: Sun, dark: Moon })[mode.value],
  )

  function cycle() {
    mode.value = mode.value === 'system' ? 'light' : mode.value === 'light' ? 'dark' : 'system'
    apply()
  }

  return { mode, label, icon, cycle }
}
