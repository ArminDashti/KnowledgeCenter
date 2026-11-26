<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink, RouterView, useRoute } from 'vue-router'
import { ArrowUpRight, SlidersHorizontal, Upload } from 'lucide-vue-next'
import { useTopics } from '@/composables/useTopics'
import { useTheme } from '@/composables/useTheme'
import { countFor, TOPICS } from '@/lib/topics'

const route = useRoute()
const { topics } = useTopics()
const { icon: themeIcon, label: themeLabel, cycle: cycleTheme } = useTheme()

const totalEntries = computed(() => topics.value.reduce((sum, topic) => sum + topic.count, 0))
const isOverview = computed(() => route.path === '/')
</script>

<template>
  <div class="min-h-dvh">
    <aside
      class="fixed inset-y-0 left-0 z-30 hidden w-[17rem] flex-col border-r border-line px-5 py-6 backdrop-blur lg:flex"
    >
      <RouterLink to="/" class="flex items-center gap-3">
        <span
          class="grid size-10 place-items-center rounded-xl bg-ink font-display text-lg italic text-canvas"
        >
          K
        </span>
        <span class="leading-tight">
          <span class="block font-display text-lg">Knowledge Center</span>
          <span class="eyebrow mt-0.5 block">local archive</span>
        </span>
      </RouterLink>

      <nav class="mt-10 space-y-1">
        <RouterLink to="/" class="nav-link" :class="{ 'is-active': isOverview }">
          <span class="grid size-4 place-items-center">
            <span class="size-1.5 rounded-full bg-current" />
          </span>
          Overview
          <span class="ml-auto font-mono text-[10px] text-ink-faint">{{ totalEntries }}</span>
        </RouterLink>

        <p class="eyebrow px-3 pb-2 pt-6">Sections</p>

        <RouterLink
          v-for="topic in TOPICS"
          :key="topic.key"
          :to="`/topic/${topic.key}`"
          class="nav-link"
          :class="{ 'is-active': route.path === `/topic/${topic.key}` }"
        >
          <component
            :is="topic.icon"
            class="size-4 shrink-0"
            :style="{ color: topic.accent }"
            :stroke-width="1.75"
          />
          {{ topic.label }}
          <span class="ml-auto font-mono text-[10px] text-ink-faint">
            {{ countFor(topics, topic.key) }}
          </span>
        </RouterLink>
      </nav>

      <div class="mt-auto space-y-1 border-t border-line pt-4">
        <RouterLink
          to="/import"
          class="nav-link"
          :class="{ 'is-active': route.path.startsWith('/import') }"
        >
          <Upload class="size-4" :stroke-width="1.75" />
          Import
        </RouterLink>
        <RouterLink
          to="/scraping"
          class="nav-link"
          :class="{ 'is-active': route.path === '/scraping' }"
        >
          <SlidersHorizontal class="size-4" :stroke-width="1.75" />
          Scrape profiles
        </RouterLink>
      </div>

      <div class="mt-4 flex items-center justify-between px-3">
        <span class="flex items-center gap-2">
          <span class="size-1.5 rounded-full bg-emerald-500" />
          <span class="eyebrow">SQLite · local</span>
        </span>
        <button
          type="button"
          class="grid size-7 place-items-center rounded-full text-ink-faint transition-colors hover:bg-surface-2 hover:text-ink"
          :title="`Theme: ${themeLabel} — click to change`"
          :aria-label="`Theme: ${themeLabel}. Change theme`"
          @click="cycleTheme"
        >
          <component :is="themeIcon" class="size-3.5" />
        </button>
      </div>
    </aside>

    <header class="sticky top-0 z-30 border-b border-line bg-canvas/85 backdrop-blur lg:hidden">
      <div class="flex items-center justify-between px-5 py-3">
        <RouterLink to="/" class="flex items-center gap-2.5">
          <span
            class="grid size-8 place-items-center rounded-lg bg-ink font-display text-base italic text-canvas"
          >
            K
          </span>
          <span class="font-display text-base">Knowledge Center</span>
        </RouterLink>
        <div class="flex items-center gap-1.5">
          <button
            type="button"
            class="grid size-8 place-items-center rounded-full text-ink-faint transition-colors hover:bg-surface-2 hover:text-ink"
            :title="`Theme: ${themeLabel} — click to change`"
            :aria-label="`Theme: ${themeLabel}. Change theme`"
            @click="cycleTheme"
          >
            <component :is="themeIcon" class="size-4" />
          </button>
          <RouterLink to="/import" class="btn btn-primary btn-sm">
            Import
            <ArrowUpRight class="size-3.5" />
          </RouterLink>
        </div>
      </div>
      <nav class="flex gap-1 overflow-x-auto px-3 pb-2.5">
        <RouterLink
          to="/"
          class="shrink-0 rounded-full px-3 py-1.5 text-xs transition-colors"
          :class="isOverview ? 'bg-ink text-canvas' : 'text-ink-soft hover:bg-surface-2'"
        >
          Overview
        </RouterLink>
        <RouterLink
          v-for="topic in TOPICS"
          :key="topic.key"
          :to="`/topic/${topic.key}`"
          class="shrink-0 rounded-full px-3 py-1.5 text-xs transition-colors"
          :class="
            route.path === `/topic/${topic.key}`
              ? 'bg-ink text-canvas'
              : 'text-ink-soft hover:bg-surface-2'
          "
        >
          {{ topic.label }}
        </RouterLink>
      </nav>
    </header>

    <div class="lg:pl-[17rem]">
      <main class="mx-auto w-full max-w-6xl px-5 pb-24 pt-8 sm:px-8 lg:px-12 lg:pt-14">
        <RouterView />
      </main>
    </div>
  </div>
</template>
