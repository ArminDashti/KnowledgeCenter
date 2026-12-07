<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from 'vue'
import { ArrowUpRight, X } from 'lucide-vue-next'
import { getEntry, type EntryDetail } from '@/api/client'
import CategoryChip from '@/components/CategoryChip.vue'
import { formatDateTime } from '@/lib/format'

const props = defineProps<{ entryId: string | null }>()
const emit = defineEmits<{ close: [] }>()

const entry = ref<EntryDetail | null>(null)
const loading = ref(false)
const error = ref('')
let token = 0

watch(
  () => props.entryId,
  async (id) => {
    entry.value = null
    error.value = ''
    if (!id) return
    const current = ++token
    loading.value = true
    try {
      const data = await getEntry(id)
      if (current === token) entry.value = data
    } catch (err) {
      if (current === token) error.value = err instanceof Error ? err.message : 'Failed to load entry'
    } finally {
      if (current === token) loading.value = false
    }
  },
  { immediate: true },
)

watch(
  () => props.entryId,
  (id) => {
    document.body.style.overflow = id ? 'hidden' : ''
  },
  { immediate: true },
)

function onKey(event: KeyboardEvent) {
  if (event.key === 'Escape' && props.entryId) emit('close')
}

onMounted(() => document.addEventListener('keydown', onKey))
onUnmounted(() => {
  document.removeEventListener('keydown', onKey)
  document.body.style.overflow = ''
})
</script>

<template>
  <Teleport to="body">
    <Transition name="drawer">
      <div v-if="entryId" class="fixed inset-0 z-50">
        <button
          type="button"
          class="absolute inset-0 bg-ink/35"
          aria-label="Close entry"
          @click="emit('close')"
        />

        <aside
          class="drawer-panel absolute inset-y-0 right-0 flex w-full max-w-2xl flex-col border-l border-line bg-surface shadow-[0_24px_60px_-30px_rgba(0,0,0,0.55)]"
          role="dialog"
          aria-modal="true"
          aria-label="Archive entry"
        >
          <header class="flex items-center justify-between border-b border-line px-5 py-3 sm:px-8">
            <div class="flex items-center gap-3">
              <span class="eyebrow">Archive entry</span>
              <span v-if="entry" class="font-mono text-[10px] text-ink-faint">
                {{ formatDateTime(entry.created_at) }}
              </span>
            </div>
            <button
              type="button"
              class="grid size-10 place-items-center rounded-[4px] text-ink-soft transition-colors hover:bg-surface-2 hover:text-ink"
              aria-label="Close"
              @click="emit('close')"
            >
              <X class="size-4" />
            </button>
          </header>

          <div class="flex-1 overflow-y-auto px-5 py-7 sm:px-9 sm:py-9">
            <div v-if="loading" class="space-y-4">
              <div class="h-5 w-24 animate-pulse rounded-[2px] bg-surface-2" />
              <div class="h-10 w-4/5 animate-pulse rounded-[2px] bg-surface-2" />
              <div class="h-4 w-40 animate-pulse rounded-[2px] bg-surface-2" />
              <div class="space-y-2 pt-6">
                <div v-for="index in 8" :key="index" class="h-3.5 animate-pulse rounded-[2px] bg-surface-2" />
              </div>
            </div>

            <p v-else-if="error" class="notice notice-danger">{{ error }}</p>

            <template v-else-if="entry">
              <div class="flex flex-wrap items-center gap-3">
                <CategoryChip :category="entry.category" :label="entry.subcategory" />
              </div>

              <h2 class="mt-5 font-display text-3xl leading-[1.08] tracking-[-0.02em] sm:text-[2.6rem]">
                {{ entry.title || 'Untitled entry' }}
              </h2>

              <a
                v-if="entry.url"
                :href="entry.url"
                target="_blank"
                rel="noreferrer"
                class="mt-4 inline-flex max-w-full items-center gap-1.5 font-mono text-[11px] text-brand hover:underline"
              >
                <span class="truncate">{{ entry.url }}</span>
                <ArrowUpRight class="size-3 shrink-0" />
              </a>

              <div class="mt-7 border-t border-line pt-7">
                <p class="whitespace-pre-wrap break-words text-[15px] leading-7 text-ink/85">
                  {{ entry.text || 'No text captured for this entry.' }}
                </p>
              </div>
            </template>
          </div>
        </aside>
      </div>
    </Transition>
  </Teleport>
</template>
