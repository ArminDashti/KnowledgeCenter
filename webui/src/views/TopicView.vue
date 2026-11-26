<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowUpRight, RefreshCw, Search, X } from 'lucide-vue-next'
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
    <header>
      <p class="eyebrow">Section {{ meta.index }} — {{ meta.label }}</p>
      <h1 class="mt-4 font-display text-5xl tracking-[-0.02em] sm:text-6xl">{{ meta.label }}</h1>
      <p class="mt-4 max-w-xl text-[15px] leading-7 text-ink-soft">{{ meta.description }}</p>
    </header>

    <div class="mt-9 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <label class="relative block w-full sm:max-w-xs">
        <Search
          class="pointer-events-none absolute left-3.5 top-1/2 size-4 -translate-y-1/2 text-ink-faint"
        />
        <input
          v-model="q"
          type="search"
          class="field appearance-none pl-10 pr-10"
          :placeholder="`Search ${meta.label.toLowerCase()}…`"
          aria-label="Search this section"
        />
        <button
          v-if="q"
          type="button"
          class="absolute right-2.5 top-1/2 grid size-6 -translate-y-1/2 place-items-center rounded-full text-ink-faint hover:bg-surface-2 hover:text-ink"
          aria-label="Clear search"
          @click="q = ''"
        >
          <X class="size-3.5" />
        </button>
      </label>

      <div class="flex items-center gap-2">
        <span class="mr-1 font-mono text-[10px] uppercase tracking-[0.12em] text-ink-faint">
          {{ q ? `${plural(total, 'result')}` : plural(total, 'entry', 'entries') }}
        </span>
        <button
          type="button"
          class="btn btn-outline btn-sm"
          :disabled="loading"
          @click="reload"
        >
          <RefreshCw class="size-3.5" :class="{ 'animate-spin': loading }" />
          Refresh
        </button>
        <RouterLink
          :to="`/import?category=${meta.key}`"
          class="btn btn-primary btn-sm"
        >
          Import
          <ArrowUpRight class="size-3.5" />
        </RouterLink>
      </div>
    </div>

    <p v-if="error" class="mt-4 text-sm text-red-600">{{ error }}</p>

    <div class="mt-5">
      <EntryGrid :entries="items" :loading="loading" @open="selectedId = $event.id">
        <template #empty>
          <p class="font-display text-xl">
            {{ q ? 'No matches' : `No ${meta.label.toLowerCase()} entries yet` }}
          </p>
          <p class="mx-auto mt-2 max-w-sm text-sm leading-6 text-ink-soft">
            {{
              q
                ? 'Try a different word, or clear the search to see everything in this section.'
                : 'Import a page into this section and its text will show up in the grid.'
            }}
          </p>
          <RouterLink v-if="!q" :to="`/import?category=${meta.key}`" class="btn btn-primary mt-6">
            Import into {{ meta.label }}
          </RouterLink>
        </template>
      </EntryGrid>
    </div>

    <div v-if="hasMore && !loading" class="mt-6 flex justify-center">
      <button
        type="button"
        class="btn btn-outline"
        :disabled="loadingMore"
        @click="load(false)"
      >
        {{ loadingMore ? 'Loading…' : `Load more (${total - items.length})` }}
      </button>
    </div>

    <EntryDrawer :entry-id="selectedId" @close="selectedId = null" />
  </div>
</template>
