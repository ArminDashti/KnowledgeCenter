<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { ArrowRight, ArrowUpRight, Link2 } from 'lucide-vue-next'
import {
  createImport,
  listImports,
  type Category,
  type ImportItem,
  type ImportStatus,
} from '@/api/client'
import CategoryChip from '@/components/CategoryChip.vue'
import { useTopics } from '@/composables/useTopics'
import { formatDateTime } from '@/lib/format'
import { isCategory, TOPICS } from '@/lib/topics'

const route = useRoute()
const { refresh } = useTopics()

const queryCategory = route.query.category
const initial: Category =
  typeof queryCategory === 'string' && isCategory(queryCategory) ? queryCategory : 'tech'

const category = ref<Category>(initial)
const url = ref('')
const submitting = ref(false)
const error = ref('')
const created = ref<ImportItem | null>(null)
const imports = ref<ImportItem[]>([])
const loadingImports = ref(true)
const importsError = ref('')

let poll: number | undefined
let signature = ''

const statusMeta: Record<ImportStatus, { label: string; dot: string }> = {
  pending: { label: 'Queued', dot: 'bg-amber-500' },
  running: { label: 'Scraping', dot: 'bg-sky-500 animate-pulse' },
  success: { label: 'Ready', dot: 'bg-emerald-500' },
  failed: { label: 'Failed', dot: 'bg-red-500' },
}

const active = computed(() =>
  imports.value.filter((item) => item.status === 'pending' || item.status === 'running'),
)

async function loadImports() {
  try {
    imports.value = await listImports()
    importsError.value = ''

    const next = imports.value.map((item) => `${item.id}:${item.status}`).join('|')
    if (next !== signature) {
      signature = next
      void refresh().catch(() => {
        // Sidebar counts can lag a failed refresh; the import list still updates.
      })
    }
  } catch (err) {
    importsError.value = err instanceof Error ? err.message : 'Failed to load imports'
  } finally {
    loadingImports.value = false
    schedule()
  }
}

function schedule() {
  window.clearInterval(poll)
  if (active.value.length > 0) {
    poll = window.setInterval(loadImports, 4000)
  }
}

async function onSubmit() {
  error.value = ''
  created.value = null
  submitting.value = true
  try {
    created.value = await createImport(url.value.trim(), category.value)
    url.value = ''
    await loadImports()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Import failed'
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  void loadImports()
})

onUnmounted(() => window.clearInterval(poll))
</script>

<template>
  <div>
    <header>
      <p class="eyebrow">New import</p>
      <h1 class="mt-4 font-display text-5xl tracking-[-0.02em] sm:text-6xl">Bring a page in.</h1>
      <p class="mt-4 max-w-xl text-[15px] leading-7 text-ink-soft">
        Paste a URL, choose where it belongs, and the API scrapes the readable text into that
        section.
      </p>
    </header>

    <div class="mt-10 grid gap-6 lg:grid-cols-[1.05fr_0.95fr]">
      <form class="panel p-6 sm:p-7" @submit.prevent="onSubmit">
        <div class="space-y-6">
          <div>
            <span class="label">Section</span>
            <div class="grid grid-cols-2 gap-2 sm:grid-cols-4">
              <button
                v-for="topic in TOPICS"
                :key="topic.key"
                type="button"
                class="rounded-xl border p-3 text-left transition-all"
                :class="
                  category === topic.key
                    ? 'border-ink bg-surface-2'
                    : 'border-line hover:border-line-strong'
                "
                @click="category = topic.key"
              >
                <component
                  :is="topic.icon"
                  class="size-4"
                  :style="{ color: topic.accent }"
                  :stroke-width="1.75"
                />
                <span class="mt-2.5 block text-sm font-medium">{{ topic.label }}</span>
              </button>
            </div>
          </div>

          <div>
            <label for="url" class="label">Website URL</label>
            <div class="relative">
              <Link2
                class="pointer-events-none absolute left-3.5 top-1/2 size-4 -translate-y-1/2 text-ink-faint"
              />
              <input
                id="url"
                v-model="url"
                type="text"
                inputmode="url"
                autocomplete="url"
                class="field h-12 pl-10 text-[15px]"
                placeholder="https://example.com/article"
                :disabled="submitting"
              />
            </div>
            <p class="mt-2 text-xs leading-5 text-ink-faint">
              Without a protocol, https:// is assumed. Existing scrape profiles apply per host.
            </p>
          </div>

          <div class="flex flex-wrap items-center gap-3">
            <button
              type="submit"
              class="btn btn-primary"
              :disabled="submitting || !url.trim()"
            >
              {{ submitting ? 'Queueing…' : 'Start import' }}
              <ArrowUpRight v-if="!submitting" class="size-4" />
            </button>
            <RouterLink to="/scraping" class="text-xs text-ink-soft underline decoration-line-strong underline-offset-4 hover:text-ink">
              Configure selectors
            </RouterLink>
          </div>

          <p v-if="error" class="text-sm text-red-600">{{ error }}</p>

          <Transition name="fade">
            <div v-if="created" class="rounded-xl border border-line bg-surface-2/60 p-4">
              <div class="flex items-center justify-between gap-3">
                <div class="min-w-0">
                  <p class="text-sm font-medium">Import queued</p>
                  <p class="mt-0.5 truncate font-mono text-[10px] text-ink-faint">{{ created.url }}</p>
                </div>
                <RouterLink
                  :to="`/imports/${created.id}`"
                  class="btn btn-outline btn-sm shrink-0"
                >
                  Open
                  <ArrowRight class="size-3.5" />
                </RouterLink>
              </div>
            </div>
          </Transition>
        </div>
      </form>

      <section class="panel flex flex-col overflow-hidden">
        <div class="flex items-center justify-between border-b border-line px-5 py-4">
          <h2 class="text-sm font-medium">Recent imports</h2>
          <span class="eyebrow">{{ imports.length }}</span>
        </div>

        <p v-if="importsError" class="px-5 py-4 text-sm text-red-600">{{ importsError }}</p>

        <div v-if="loadingImports" class="space-y-3 p-5">
          <div v-for="index in 4" :key="index" class="h-12 animate-pulse rounded-lg bg-surface-2" />
        </div>

        <div v-else-if="imports.length" class="divide-y divide-line">
          <RouterLink
            v-for="item in imports.slice(0, 8)"
            :key="item.id"
            :to="`/imports/${item.id}`"
            class="group flex items-center gap-3 px-5 py-3.5 transition-colors hover:bg-surface-2/55"
          >
            <span class="size-1.5 shrink-0 rounded-full" :class="statusMeta[item.status].dot" />
            <div class="min-w-0 flex-1">
              <p class="truncate text-sm text-ink">{{ item.host }}</p>
              <p class="mt-0.5 truncate font-mono text-[10px] text-ink-faint">{{ item.url }}</p>
            </div>
            <div class="hidden shrink-0 text-right sm:block">
              <p class="font-mono text-[10px] text-ink-soft">{{ statusMeta[item.status].label }}</p>
              <p class="mt-0.5 font-mono text-[10px] text-ink-faint">
                {{ formatDateTime(item.created_at) }}
              </p>
            </div>
            <ArrowUpRight
              class="size-3.5 shrink-0 text-ink-faint opacity-0 transition-opacity group-hover:opacity-100"
            />
          </RouterLink>
        </div>

        <div v-else class="px-6 py-14 text-center">
          <p class="font-display text-lg">No imports yet</p>
          <p class="mt-1 text-sm text-ink-soft">Your first import will be listed here.</p>
        </div>

        <div v-if="active.length" class="mt-auto border-t border-line px-5 py-3">
          <p class="flex items-center gap-2 font-mono text-[10px] uppercase tracking-[0.12em] text-ink-faint">
            <span class="size-1.5 animate-pulse rounded-full bg-sky-500" />
            {{ active.length }} in progress
          </p>
        </div>
      </section>
    </div>

    <div class="mt-6 flex items-center gap-2">
      <CategoryChip :category="category" />
      <span class="text-xs text-ink-faint">Selected section for the next import</span>
    </div>
  </div>
</template>
