<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Pencil, Plus, Trash2 } from 'lucide-vue-next'
import {
  createProfile,
  deleteProfile,
  listProfiles,
  updateProfile,
  type ProfileInput,
  type ScrapeProfile,
} from '@/api/client'

const profiles = ref<ScrapeProfile[]>([])
const loading = ref(false)
const error = ref('')
const saving = ref(false)
const editingId = ref<string | null>(null)

const form = reactive<ProfileInput>({
  host: '',
  title_selector: 'h1',
  content_selector: 'article, main, body',
  link_selector: '',
  exclude_selector: '',
})

function resetForm() {
  editingId.value = null
  form.host = ''
  form.title_selector = 'h1'
  form.content_selector = 'article, main, body'
  form.link_selector = ''
  form.exclude_selector = ''
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    profiles.value = await listProfiles()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Failed to load profiles'
  } finally {
    loading.value = false
  }
}

function startEdit(profile: ScrapeProfile) {
  editingId.value = profile.id
  form.host = profile.host
  form.title_selector = profile.title_selector
  form.content_selector = profile.content_selector
  form.link_selector = profile.link_selector
  form.exclude_selector = profile.exclude_selector
}

async function onSubmit() {
  error.value = ''
  saving.value = true
  try {
    if (editingId.value) {
      await updateProfile(editingId.value, { ...form })
    } else {
      await createProfile({ ...form })
    }
    resetForm()
    await load()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Save failed'
  } finally {
    saving.value = false
  }
}

async function onDelete(id: string, host: string) {
  if (!window.confirm(`Delete the scrape profile for ${host}?`)) return
  error.value = ''
  try {
    await deleteProfile(id)
    if (editingId.value === id) resetForm()
    await load()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Delete failed'
  }
}

onMounted(() => {
  void load()
})
</script>

<template>
  <div>
    <header>
      <p class="eyebrow">Sources</p>
      <h1 class="mt-4 font-display text-5xl tracking-[-0.02em] sm:text-6xl">Scrape profiles.</h1>
      <p class="mt-4 max-w-xl text-[15px] leading-7 text-ink-soft">
        Per-host CSS selectors decide what the scraper keeps. Anything without a profile falls
        back to the default <code class="font-mono text-[13px] text-ink">h1</code> title and
        <code class="font-mono text-[13px] text-ink">article, main, body</code> content.
      </p>
    </header>

    <div class="mt-10 grid items-start gap-6 lg:grid-cols-[0.9fr_1.1fr]">
      <form class="panel p-6 sm:p-7" @submit.prevent="onSubmit">
        <div class="flex items-center justify-between">
          <h2 class="font-display text-xl">
            {{ editingId ? 'Edit profile' : 'New profile' }}
          </h2>
          <button
            v-if="editingId"
            type="button"
            class="text-xs text-ink-soft underline decoration-line-strong underline-offset-4 hover:text-ink"
            @click="resetForm"
          >
            Cancel edit
          </button>
        </div>

        <div class="mt-6 space-y-5">
          <div>
            <label for="host" class="label">Host</label>
            <input id="host" v-model="form.host" class="field" placeholder="example.com" required />
          </div>

          <div class="grid gap-4 sm:grid-cols-2">
            <div>
              <label for="title" class="label">Title selector</label>
              <input id="title" v-model="form.title_selector" class="field font-mono text-xs" placeholder="h1" />
            </div>
            <div>
              <label for="exclude" class="label">Exclude selector</label>
              <input id="exclude" v-model="form.exclude_selector" class="field font-mono text-xs" placeholder="nav, footer, .ads" />
            </div>
          </div>

          <div>
            <label for="content" class="label">Content selector</label>
            <input id="content" v-model="form.content_selector" class="field font-mono text-xs" placeholder="article, main, body" />
          </div>

          <div>
            <label for="links" class="label">Follow links (optional)</label>
            <input id="links" v-model="form.link_selector" class="field font-mono text-xs" placeholder="a.related" />
            <p class="mt-2 text-xs leading-5 text-ink-faint">
              Same-host links matching this selector are crawled too, up to 20 pages.
            </p>
          </div>

          <div class="flex items-center gap-3 pt-1">
            <button type="submit" class="btn btn-primary" :disabled="saving || !form.host.trim()">
              <Plus v-if="!editingId" class="size-4" />
              {{ saving ? 'Saving…' : editingId ? 'Update profile' : 'Create profile' }}
            </button>
          </div>

          <p v-if="error" class="text-sm text-red-600">{{ error }}</p>
        </div>
      </form>

      <section class="panel overflow-hidden">
        <div class="flex items-center justify-between border-b border-line px-5 py-4">
          <h2 class="text-sm font-medium">Profiles</h2>
          <span class="eyebrow">{{ profiles.length }}</span>
        </div>

        <div v-if="loading" class="space-y-3 p-5">
          <div v-for="index in 3" :key="index" class="h-14 animate-pulse rounded-lg bg-surface-2" />
        </div>

        <div v-else-if="profiles.length" class="divide-y divide-line">
          <div
            v-for="profile in profiles"
            :key="profile.id"
            class="group flex items-start gap-3 px-5 py-4 transition-colors hover:bg-surface-2/55"
          >
            <div class="min-w-0 flex-1">
              <p class="truncate text-sm font-medium">{{ profile.host }}</p>
              <div class="mt-1.5 flex flex-wrap gap-x-4 gap-y-1 font-mono text-[10px] text-ink-faint">
                <span>title: {{ profile.title_selector }}</span>
                <span class="truncate">content: {{ profile.content_selector }}</span>
                <span v-if="profile.link_selector">links: {{ profile.link_selector }}</span>
              </div>
            </div>

            <div class="flex shrink-0 items-center gap-1">
              <button
                type="button"
                class="grid size-8 place-items-center rounded-full text-ink-faint transition-colors hover:bg-surface-2 hover:text-ink"
                :aria-label="`Edit ${profile.host}`"
                @click="startEdit(profile)"
              >
                <Pencil class="size-3.5" />
              </button>
              <button
                type="button"
                class="grid size-8 place-items-center rounded-full text-ink-faint transition-colors hover:bg-red-50 hover:text-red-600"
                :aria-label="`Delete ${profile.host}`"
                @click="onDelete(profile.id, profile.host)"
              >
                <Trash2 class="size-3.5" />
              </button>
            </div>
          </div>
        </div>

        <div v-else class="px-6 py-14 text-center">
          <p class="font-display text-lg">No profiles yet</p>
          <p class="mx-auto mt-1 max-w-xs text-sm leading-6 text-ink-soft">
            Imports use the built-in fallback selectors until you add a host here.
          </p>
        </div>
      </section>
    </div>
  </div>
</template>
