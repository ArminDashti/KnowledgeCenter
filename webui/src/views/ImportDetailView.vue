<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { ArrowLeft, ExternalLink, Trash2 } from 'lucide-vue-next'
import {
  deleteImport,
  getImport,
  type EntrySummary,
  type ImportDetail,
  type ImportStatus,
} from '@/api/client'
import CategoryChip from '@/components/CategoryChip.vue'
import EntryDrawer from '@/components/EntryDrawer.vue'
import EntryGrid from '@/components/EntryGrid.vue'
import { formatDateTime, plural } from '@/lib/format'

const route = useRoute()
const router = useRouter()

const detail = ref<ImportDetail | null>(null)
const loading = ref(true)
const error = ref('')
const deleting = ref(false)
const selectedId = ref<string | null>(null)

let poll: number | undefined

const importId = computed(() => String(route.params.id))

const statusMeta: Record<ImportStatus, { label: string; dot: string }> = {
  pending: { label: 'Queued', dot: 'bg-amber-500' },
  running: { label: 'Scraping', dot: 'bg-sky-500 animate-pulse' },
  success: { label: 'Ready', dot: 'bg-emerald-500' },
  failed: { label: 'Failed', dot: 'bg-red-500' },
}

async function load() {
  error.value = ''
  try {
    detail.value = await getImport(importId.value)
    schedule()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Failed to load import'
  } finally {
    loading.value = false
  }
}

function schedule() {
  window.clearInterval(poll)
  const status = detail.value?.status
  if (status === 'pending' || status === 'running') {
    poll = window.setInterval(load, 3000)
  }
}

async function onDelete() {
  if (!detail.value) return
  const confirmed = window.confirm('Delete this import and all of its entries? This cannot be undone.')
  if (!confirmed) return

  deleting.value = true
  try {
    await deleteImport(detail.value.id)
    void router.push('/import')
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Delete failed'
    deleting.value = false
  }
}

function openEntry(entry: EntrySummary) {
  selectedId.value = entry.id
}

watch(importId, () => {
  loading.value = true
  void load()
})

onMounted(() => {
  void load()
})

onUnmounted(() => window.clearInterval(poll))
</script>

<template>
  <div>
    <div class="flex items-center justify-between">
      <RouterLink
        to="/import"
        class="inline-flex items-center gap-1.5 text-xs text-ink-soft hover:text-ink"
      >
        <ArrowLeft class="size-3.5" />
        All imports
      </RouterLink>
      <button
        v-if="detail"
        type="button"
        class="inline-flex items-center gap-1.5 text-xs text-ink-faint transition-colors hover:text-red-600 disabled:opacity-50"
        :disabled="deleting"
        @click="onDelete"
      >
        <Trash2 class="size-3.5" />
        {{ deleting ? 'Deleting…' : 'Delete import' }}
      </button>
    </div>

    <p v-if="error" class="mt-4 text-sm text-red-600">{{ error }}</p>

    <div v-if="loading" class="mt-8 space-y-4">
      <div class="h-4 w-24 animate-pulse rounded bg-surface-2" />
      <div class="h-12 w-2/3 animate-pulse rounded bg-surface-2" />
      <div class="h-4 w-1/3 animate-pulse rounded bg-surface-2" />
    </div>

    <template v-else-if="detail">
      <header class="mt-6">
        <div class="flex flex-wrap items-center gap-2.5">
          <span class="inline-flex items-center gap-1.5 rounded-full border border-line px-2.5 py-1 font-mono text-[10px] uppercase tracking-[0.12em] text-ink-soft">
            <span class="size-1.5 rounded-full" :class="statusMeta[detail.status].dot" />
            {{ statusMeta[detail.status].label }}
          </span>
          <CategoryChip :category="detail.category" />
          <span class="font-mono text-[10px] text-ink-faint">
            {{ formatDateTime(detail.created_at) }}
          </span>
        </div>

        <h1 class="mt-5 break-words font-display text-4xl leading-tight tracking-[-0.02em] sm:text-5xl">
          {{ detail.host }}
        </h1>

        <a
          :href="detail.url"
          target="_blank"
          rel="noreferrer"
          class="mt-3 inline-flex max-w-full items-center gap-1.5 text-sm text-brand hover:underline"
        >
          <span class="truncate">{{ detail.url }}</span>
          <ExternalLink class="size-3.5 shrink-0" />
        </a>

        <p v-if="detail.error_message" class="mt-4 rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">
          {{ detail.error_message }}
        </p>
      </header>

      <section class="mt-10">
        <div class="mb-4 flex items-end justify-between">
          <h2 class="font-display text-2xl tracking-tight">Entries</h2>
          <span class="eyebrow">{{ plural(detail.entries.length, 'entry', 'entries') }}</span>
        </div>

        <EntryGrid :entries="detail.entries" @open="openEntry">
          <template #empty>
            <p class="font-display text-xl">
              {{ detail.status === 'failed' ? 'Nothing was captured' : 'Still working' }}
            </p>
            <p class="mx-auto mt-2 max-w-sm text-sm leading-6 text-ink-soft">
              {{
                detail.status === 'failed'
                  ? 'The scraper could not read this page. Check the URL or the host selectors.'
                  : 'This import is queued or running. Entries appear here as soon as the scrape finishes.'
              }}
            </p>
            <RouterLink to="/scraping" class="btn btn-outline mt-6">Open scrape profiles</RouterLink>
          </template>
        </EntryGrid>
      </section>
    </template>

    <EntryDrawer :entry-id="selectedId" @close="selectedId = null" />
  </div>
</template>
