<script setup lang="ts">
import { ArrowUpRight } from 'lucide-vue-next'
import type { EntrySummary } from '@/api/client'
import CategoryChip from '@/components/CategoryChip.vue'
import { formatDate, formatTime, hostOf } from '@/lib/format'

withDefaults(
  defineProps<{
    entries: EntrySummary[]
    loading?: boolean
    showCategory?: boolean
  }>(),
  { loading: false, showCategory: true },
)

defineEmits<{ open: [entry: EntrySummary] }>()

const columns = 'md:grid-cols-[10rem_minmax(0,1.05fr)_minmax(0,1.5fr)_9rem]'
</script>

<template>
  <div class="panel w-full overflow-hidden">
    <div
      class="hidden items-center gap-6 border-b border-line bg-surface-2/50 px-5 py-2.5 md:grid"
      :class="columns"
    >
      <span class="eyebrow">Category</span>
      <span class="eyebrow">Title</span>
      <span class="eyebrow">Text</span>
      <span class="eyebrow">Created</span>
    </div>

    <template v-if="loading">
      <div
        v-for="index in 5"
        :key="index"
        class="grid grid-cols-1 gap-3 border-t border-line px-5 py-4 first:border-t-0 md:items-center md:gap-6"
        :class="columns"
      >
        <div class="h-6 w-24 animate-pulse rounded-full bg-surface-2" />
        <div class="space-y-2">
          <div class="h-4 w-3/4 animate-pulse rounded bg-surface-2" />
          <div class="h-2.5 w-24 animate-pulse rounded bg-surface-2" />
        </div>
        <div class="space-y-2">
          <div class="h-3 w-full animate-pulse rounded bg-surface-2" />
          <div class="h-3 w-5/6 animate-pulse rounded bg-surface-2" />
        </div>
        <div class="h-3 w-20 animate-pulse rounded bg-surface-2" />
      </div>
    </template>

    <template v-else-if="entries.length">
      <button
        v-for="entry in entries"
        :key="entry.id"
        type="button"
        class="group grid w-full grid-cols-1 gap-2 border-t border-line px-5 py-4 text-left transition-colors duration-150 first:border-t-0 hover:bg-surface-2/60 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-brand md:items-center md:gap-6"
        :class="columns"
        @click="$emit('open', entry)"
      >
        <div class="flex items-center justify-between gap-3 md:block">
          <CategoryChip v-if="showCategory" :category="entry.category" :label="entry.subcategory" />
          <span class="font-mono text-[10px] text-ink-faint md:hidden">
            {{ formatDate(entry.created_at) }}
          </span>
        </div>

        <div class="min-w-0">
          <p class="flex items-center gap-2 truncate text-[15px] font-medium tracking-[-0.01em] text-ink">
            <span class="truncate">{{ entry.title || hostOf(entry.url) || 'Untitled' }}</span>
            <ArrowUpRight
              class="size-3.5 shrink-0 text-ink-faint opacity-0 transition-opacity duration-150 group-hover:opacity-100"
            />
          </p>
          <p class="mt-1 truncate font-mono text-[10px] text-ink-faint">{{ hostOf(entry.url) }}</p>
        </div>

        <p class="line-clamp-2 text-[13px] leading-6 text-ink-soft">
          {{ entry.text || 'No text captured.' }}
        </p>

        <div class="hidden md:block">
          <p class="font-mono text-[10px] text-ink-soft">{{ formatDate(entry.created_at) }}</p>
          <p class="mt-0.5 font-mono text-[10px] text-ink-faint">{{ formatTime(entry.created_at) }}</p>
        </div>
      </button>
    </template>

    <div v-else class="px-6 py-16 text-center">
      <slot name="empty">
        <p class="font-display text-xl text-ink">Nothing here yet</p>
        <p class="mx-auto mt-2 max-w-sm text-sm leading-6 text-ink-soft">
          Import a page and it will appear in this section.
        </p>
      </slot>
    </div>
  </div>
</template>
