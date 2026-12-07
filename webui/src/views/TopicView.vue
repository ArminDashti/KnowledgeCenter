<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { RefreshCw, Search, X } from 'lucide-vue-next'
import { listEntries, type EntrySummary } from '@/api/client'
import EntryGrid from '@/components/EntryGrid.vue'
import EntryDrawer from '@/components/EntryDrawer.vue'
import { useTopics } from '@/composables/useTopics'
import { plural } from '@/lib/format'
import { topicMeta } from '@/lib/topics'

const route = useRoute()
const router = useRouter()
const { refresh } = useTopics()

const meta = computed(() => topicMeta(String(route.params.key)))
const q = ref('')
const items = ref<EntrySummary[]>([])
const total = ref(0)
const loading = ref(false)
const loadingMore = ref(false)
const error = ref('')
const selectedId = ref<string | null>(null)
const limit = 24

let token = 0
let debounce: number | undefined
let skipNextQuery = false

const hasMore = computed(() => items.value.length < total.value)

async function load(reset: boolean) {
  const topic = meta.value
  if (!topic) return
  const current = ++token
  if (reset) loading.value = true
  else loadingMore.value = true
  error.value = ''

  try {
    const result = await listEntries({
      category: topic.key,
      q: q.value,
      limit,
      offset: reset ? 0 : items.value.length,
    })
    if (current !== token) return
    items.value = reset ? result.items : [...items.value, ...result.items]
    total.value = result.total
  } catch (err) {
    if (current === token) {
      error.value = err instanceof Error ? err.message : 'Failed to load entries'
    }
  } finally {
    if (current === token) {
      loading.value = false
      loadingMore.value = false
    }
  }
}

watch(
  () => route.params.key,
  () => {
    if (!meta.value) {
      void router.replace('/')
      return
    }
    skipNextQuery = true
    q.value = ''
    void load(true)
  },
  { immediate: true },
)

watch(q, () => {
  if (skipNextQuery) {
    skipNextQuery = false
    return
  }
  window.clearTimeout(debounce)
  debounce = window.setTimeout(() => void load(true), 250)
})

onUnmounted(() => window.clearTimeout(debounce))

async function reload() {
  await Promise.all([load(true), refresh()])
}
</script>

<template>
  <div v-if="meta">
    <h1 class="sr-only">{{ meta.label }}</h1>

    <header class="flex flex-wrap items-start gap-4 border-b border-line pb-7">
      <span
        class="font-display text-[2.75rem] italic leading-none tnum"
        :style="{ color: meta.accent }"
      >
        {{ meta.index }}
      </span>
      <div class="min-w-0 flex-1">
        <p class="eyebrow">Section {{ meta.index }} · Library</p>
        <p class="display-2 mt-2">{{ meta.label }}</p>
        <p class="lede mt-2">{{ meta.description }}</p>
      </div>
      <span
        class="hidden size-11 shrink-0 place-items-center rounded-[4px] border border-line sm:grid"
        :style="{ color: meta.accent }"
      >
        <component :is="meta.icon" class="size-5" :stroke-width="1.6" />
      </span>
    </header>

    <div class="mt-6 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <label class="relative block w-full sm:max-w-sm">
        <Search
          class="pointer-events-none absolute left-3.5 top-1/2 size-4 -translate-y-1/2 text-ink-faint"
        />
        <input
          v-model="q"
          type="search"
          class="field appearance-none pl-10 pr-10"
          :placeholder="`Search ${meta.label.toLowerCase()}…`"
          :aria-label="`Search ${meta.label}`"
        />
        <button
          v-if="q"
          type="button"
          class="absolute right-1.5 top-1/2 grid size-8 -translate-y-1/2 place-items-center rounded-[3px] text-ink-faint hover:bg-surface-2 hover:text-ink"
          aria-label="Clear search"
          @click="q = ''"
        >
          <X class="size-4" />
        </button>
      </label>

      <div class="flex items-center gap-3">
        <span class="font-mono text-[10px] uppercase tracking-[0.12em] text-ink-faint tnum">
          {{ q ? plural(total, 'result') : plural(total, 'entry', 'entries') }}
        </span>
        <button type="button" class="btn btn-outline btn-sm" :disabled="loading" @click="reload">
          <RefreshCw class="size-3.5" :class="{ 'animate-spin': loading }" />
          Refresh
        </button>
      </div>
    </div>

    <p v-if="error" class="notice notice-danger mt-4" role="alert">
      {{ error }}
    </p>

    <div class="mt-6">
      <EntryGrid :entries="items" :loading="loading" @open="selectedId = $event.id">
        <template #empty>
          <p class="font-display text-xl">
            {{ q ? 'No matches' : `No ${meta.label.toLowerCase()} entries yet` }}
          </p>
          <p class="mx-auto mt-2 max-w-sm text-sm leading-6 text-ink-soft">
            {{
              q
                ? 'Try a different word, or clear the search to see everything in this section.'
                : 'Nothing has been added to this section yet.'
            }}
          </p>
        </template>
      </EntryGrid>
    </div>

    <div v-if="hasMore && !loading" class="mt-6 flex justify-center">
      <button type="button" class="btn btn-outline" :disabled="loadingMore" @click="load(false)">
        {{ loadingMore ? 'Loading…' : `Load more (${total - items.length})` }}
      </button>
    </div>

    <EntryDrawer :entry-id="selectedId" @close="selectedId = null" />
  </div>
</template>
