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

const columns = 'md:grid-cols-[2.5rem_minmax(0,1.1fr)_minmax(0,1.45fr)_7rem]'
</script>

<template>
  <div class="border-t border-line">
    <div
      class="hidden items-center gap-6 border-b border-line pb-2 pt-2 pl-4 md:grid"
      :class="columns"
    >
      <span class="eyebrow">No.</span>
      <span class="eyebrow">Entry</span>
      <span class="eyebrow">Excerpt</span>
      <span class="eyebrow text-right">Added</span>
    </div>

    <template v-if="loading">
      <div
        v-for="index in 5"
        :key="index"
        class="grid grid-cols-1 gap-3 border-b border-line py-4 md:items-center md:gap-6 md:pl-4"
        :class="columns"
      >
        <div class="h-3 w-6 animate-pulse rounded-[2px] bg-surface-2" />
        <div class="space-y-2">
          <div class="h-4 w-3/4 animate-pulse rounded-[2px] bg-surface-2" />
          <div class="h-2.5 w-24 animate-pulse rounded-[2px] bg-surface-2" />
        </div>
        <div class="space-y-2">
          <div class="h-3 w-full animate-pulse rounded-[2px] bg-surface-2" />
          <div class="h-3 w-5/6 animate-pulse rounded-[2px] bg-surface-2" />
        </div>
        <div class="h-3 w-16 animate-pulse rounded-[2px] bg-surface-2 md:ml-auto" />
      </div>
    </template>

    <template v-else-if="entries.length">
      <button
        v-for="(entry, index) in entries"
        :key="entry.id"
        type="button"
        class="group grid w-full grid-cols-1 gap-2 border-b border-line py-4 text-left transition-colors duration-150 hover:bg-surface-2/40 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-brand md:items-center md:gap-6 md:pl-4"
        :class="columns"
        @click="$emit('open', entry)"
      >
        <span class="hidden font-mono text-[11px] text-ink-faint tnum md:block">
          {{ String(index + 1).padStart(2, '0') }}
        </span>

        <div class="min-w-0">
          <p class="flex items-center gap-2 text-[15px] font-medium tracking-[-0.01em] text-ink">
            <span class="truncate">{{ entry.title || hostOf(entry.url) || 'Untitled' }}</span>
            <ArrowUpRight
              class="size-3.5 shrink-0 text-ink-faint opacity-0 transition-opacity duration-150 group-hover:opacity-100"
            />
          </p>
          <div class="mt-1.5 flex items-center gap-2.5">
            <CategoryChip v-if="showCategory" :category="entry.category" :label="entry.subcategory" />
            <span class="truncate font-mono text-[10px] text-ink-faint">{{ hostOf(entry.url) }}</span>
            <span class="ml-auto shrink-0 font-mono text-[10px] text-ink-faint md:hidden">
              {{ formatDate(entry.created_at) }}
            </span>
          </div>
        </div>

        <p class="line-clamp-2 text-[13px] leading-6 text-ink-soft">
          {{ entry.text || 'No text captured.' }}
        </p>

        <div class="hidden text-right md:block">
          <p class="font-mono text-[10px] text-ink-soft">{{ formatDate(entry.created_at) }}</p>
          <p class="mt-0.5 font-mono text-[10px] text-ink-faint">{{ formatTime(entry.created_at) }}</p>
        </div>
      </button>
    </template>

    <div v-else class="border-b border-line px-6 py-16 text-center">
      <slot name="empty">
        <p class="font-display text-xl text-ink">Nothing here yet</p>
        <p class="mx-auto mt-2 max-w-sm text-sm leading-6 text-ink-soft">
          Import a page and it will appear in this section.
        </p>
      </slot>
    </div>
  </div>
</template>
