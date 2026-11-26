<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ArrowRight, ArrowUpRight } from 'lucide-vue-next'
import { listEntries, type EntrySummary } from '@/api/client'
import EntryGrid from '@/components/EntryGrid.vue'
import EntryDrawer from '@/components/EntryDrawer.vue'
import { useTopics } from '@/composables/useTopics'
import { plural } from '@/lib/format'
import { TOPICS } from '@/lib/topics'

const { topics, refresh } = useTopics()
const latest = ref<EntrySummary[]>([])
const loading = ref(true)
const error = ref('')
const selectedId = ref<string | null>(null)

const total = computed(() => topics.value.reduce((sum, topic) => sum + topic.count, 0))
const maxCount = computed(() => Math.max(1, ...topics.value.map((topic) => topic.count)))
const year = new Date().getFullYear()

async function load() {
  loading.value = true
  error.value = ''
  try {
    const result = await listEntries({ limit: 7 })
    latest.value = result.items
    await refresh()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Failed to load the archive'
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div>
    <section class="grid items-end gap-10 lg:grid-cols-[1.15fr_0.85fr]">
      <div>
        <p class="eyebrow">Vol. 01 — local archive · {{ year }}</p>
        <h1
          class="mt-5 text-balance font-display text-[3.25rem] leading-[0.95] tracking-[-0.02em] sm:text-6xl lg:text-[4.25rem]"
        >
          Everything worth<br />
          <em class="italic text-ink-faint">remembering.</em>
        </h1>
        <p class="mt-6 max-w-md text-[15px] leading-7 text-ink-soft">
          Collect pages from the web, sort them into four sections, and keep the useful parts
          close at hand.
        </p>
        <div class="mt-8 flex flex-wrap items-center gap-3">
          <RouterLink to="/import" class="btn btn-primary">
            Import a source
            <ArrowUpRight class="size-4" />
          </RouterLink>
          <a href="#sections" class="btn btn-outline">
            Browse sections
            <ArrowRight class="size-4" />
          </a>
        </div>
      </div>

      <div class="panel p-6 sm:p-7">
        <div class="flex items-baseline justify-between">
          <span class="eyebrow">Total entries</span>
          <span class="font-mono text-[10px] text-ink-faint">SQLite</span>
        </div>
        <p class="mt-2 font-display text-6xl leading-none tracking-tight">{{ total }}</p>

        <div class="mt-7 space-y-3.5">
          <div v-for="topic in topics" :key="topic.key" class="flex items-center gap-3">
            <span class="w-[5.5rem] shrink-0 text-xs text-ink-soft">{{ topic.label }}</span>
            <div class="h-1.5 flex-1 overflow-hidden rounded-full bg-surface-2">
              <div
                class="h-full rounded-full transition-[width] duration-500"
                :style="{
                  width: `${Math.round((topic.count / maxCount) * 100)}%`,
                  background: TOPICS.find((item) => item.key === topic.key)?.accent,
                }"
              />
            </div>
            <span class="w-7 text-right font-mono text-[10px] text-ink-faint">
              {{ topic.count }}
            </span>
          </div>
        </div>
      </div>
    </section>

    <section id="sections" class="mt-16 scroll-mt-24">
      <div class="flex items-end justify-between gap-4">
        <h2 class="font-display text-2xl tracking-tight">Sections</h2>
        <span class="eyebrow">{{ plural(total, 'entry', 'entries') }}</span>
      </div>

      <div class="mt-5 grid gap-4 sm:grid-cols-2">
        <RouterLink
          v-for="topic in TOPICS"
          :key="topic.key"
          :to="`/topic/${topic.key}`"
          class="panel group relative overflow-hidden p-6 transition-transform duration-300 hover:-translate-y-0.5 hover:shadow-[0_18px_40px_-24px_rgba(0,0,0,0.35)]"
          :style="{ '--accent': topic.accent }"
        >
          <span class="absolute inset-x-0 top-0 h-px" :style="{ background: 'var(--accent)' }" />

          <div class="flex items-start justify-between">
            <component
              :is="topic.icon"
              class="size-5"
              :style="{ color: 'var(--accent)' }"
              :stroke-width="1.5"
            />
            <span class="font-mono text-[10px] text-ink-faint">{{ topic.index }}</span>
          </div>

          <h3 class="mt-9 font-display text-2xl tracking-tight">{{ topic.label }}</h3>
          <p class="mt-1 text-sm leading-6 text-ink-soft">{{ topic.description }}</p>

          <div class="mt-6 flex items-center justify-between border-t border-line pt-4">
            <span class="font-mono text-[10px] uppercase tracking-[0.12em] text-ink-faint">
              {{ plural(topics.find((item) => item.key === topic.key)?.count ?? 0, 'entry', 'entries') }}
            </span>
            <ArrowUpRight
              class="size-4 text-ink-faint transition-all duration-300 group-hover:-translate-y-0.5 group-hover:translate-x-0.5 group-hover:text-ink"
            />
          </div>

          <span
            class="pointer-events-none absolute -right-12 -top-12 size-36 rounded-full opacity-[0.08] blur-2xl transition-opacity group-hover:opacity-[0.16]"
            :style="{ background: 'var(--accent)' }"
          />
        </RouterLink>
      </div>
    </section>

    <section class="mt-16">
      <div class="flex items-end justify-between gap-4">
        <h2 class="font-display text-2xl tracking-tight">Latest additions</h2>
        <RouterLink
          to="/import"
          class="group inline-flex items-center gap-1.5 text-xs text-ink-soft hover:text-ink"
        >
          Add more
          <ArrowRight class="size-3.5 transition-transform group-hover:translate-x-0.5" />
        </RouterLink>
      </div>

      <p v-if="error" class="mt-4 text-sm text-red-600">{{ error }}</p>

      <div class="mt-5">
        <EntryGrid :entries="latest" :loading="loading" @open="selectedId = $event.id">
          <template #empty>
            <p class="font-display text-xl">The archive is empty</p>
            <p class="mx-auto mt-2 max-w-sm text-sm leading-6 text-ink-soft">
              Import your first page — choose a section and the scraped text lands here.
            </p>
            <RouterLink to="/import" class="btn btn-primary mt-6">Import a source</RouterLink>
          </template>
        </EntryGrid>
      </div>
    </section>

    <EntryDrawer :entry-id="selectedId" @close="selectedId = null" />
  </div>
</template>
