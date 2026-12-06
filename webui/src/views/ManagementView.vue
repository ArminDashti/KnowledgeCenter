<script setup lang="ts">
import { onMounted, ref } from 'vue'
import {
  Ban,
  Check,
  CircleCheck,
  Copy,
  ExternalLink,
  List,
  Pencil,
  Plus,
  Trash2,
} from 'lucide-vue-next'
import { AlertDialog } from '@/components/ui/alert-dialog'
import { Dialog } from '@/components/ui/dialog'
import {
  adminDeleteQuiz,
  adminListQuizzes,
  adminUpdateQuiz,
  fetchInviteCode,
  updateInviteCode,
  type Quiz,
} from '@/api/client'

const quizzes = ref<Quiz[]>([])
const inviteCode = ref('')
const message = ref<string | null>(null)
const errorMessage = ref<string | null>(null)
const loading = ref(true)

const editOpen = ref(false)
const editing = ref<Quiz | null>(null)
const editName = ref('')
const editCategory = ref('')
const editDescription = ref('')
const editAttachments = ref('')
const editSaving = ref(false)

const deleteOpen = ref(false)
const pendingDelete = ref<Quiz | null>(null)

function parseAttachments(raw: string): string[] {
  return raw.split(/\r?\n|,/).map((value) => value.trim()).filter(Boolean)
}

function formatAttachments(list: string[] | undefined): string {
  return (list ?? []).join('\n')
}

function clearNotices() {
  message.value = null
  errorMessage.value = null
}

async function load() {
  errorMessage.value = null
  loading.value = true
  try {
    quizzes.value = await adminListQuizzes()
    const invite = await fetchInviteCode()
    inviteCode.value = invite.invite_code
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Failed to load'
  } finally {
    loading.value = false
  }
}

onMounted(load)

async function saveInvite() {
  clearNotices()
  try {
    const result = await updateInviteCode(inviteCode.value.trim())
    inviteCode.value = result.invite_code
    message.value = 'Invite code updated.'
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Update failed'
  }
}

async function copyInvite() {
  try {
    await navigator.clipboard.writeText(inviteCode.value)
    message.value = 'Invite code copied.'
  } catch {
    errorMessage.value = 'Could not copy the invite code.'
  }
}

function openEdit(quiz: Quiz) {
  editing.value = quiz
  editName.value = quiz.name
  editCategory.value = quiz.category || ''
  editDescription.value = quiz.description
  editAttachments.value = formatAttachments(quiz.attachments)
  editOpen.value = true
}

async function saveEdit() {
  if (!editing.value) return
  editSaving.value = true
  clearNotices()
  try {
    await adminUpdateQuiz(editing.value.slug, {
      name: editName.value.trim(),
      category: editCategory.value.trim(),
      description: editDescription.value.trim(),
      attachments: parseAttachments(editAttachments.value),
    })
    editOpen.value = false
    await load()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Update failed'
  } finally {
    editSaving.value = false
  }
}

function askDelete(quiz: Quiz) {
  pendingDelete.value = quiz
  deleteOpen.value = true
}

async function removeQuiz() {
  if (!pendingDelete.value) return
  const slug = pendingDelete.value.slug
  deleteOpen.value = false
  clearNotices()
  try {
    await adminDeleteQuiz(slug)
    message.value = 'Quiz deleted.'
    await load()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Delete failed'
  } finally {
    pendingDelete.value = null
  }
}

async function toggleEnabled(quiz: Quiz) {
  clearNotices()
  try {
    await adminUpdateQuiz(quiz.slug, { enabled: !quiz.enabled })
    await load()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Update failed'
  }
}

function formatDate(iso: string): string {
  try {
    return new Intl.DateTimeFormat(undefined, { month: 'short', day: 'numeric', year: 'numeric' }).format(
      new Date(iso),
    )
  } catch {
    return iso
  }
}
</script>

<template>
  <div class="mx-auto max-w-6xl">
    <header class="flex flex-wrap items-end justify-between gap-4">
      <div>
        <p class="eyebrow">Admin</p>
        <h1 class="mt-3 font-display text-[2.1rem] leading-tight tracking-[-0.02em]">Management</h1>
        <p class="mt-2 text-sm leading-6 text-ink-soft">Quizzes, questions, and the invite code.</p>
      </div>
      <RouterLink to="/admin/add-quiz" class="btn btn-primary btn-sm">
        <Plus class="size-3.5" /> Add quiz
      </RouterLink>
    </header>

    <transition name="fade">
      <div v-if="message || errorMessage" class="mt-5 space-y-2">
        <p
          v-if="message"
          class="flex items-center gap-2 rounded-[10px] border border-success/30 bg-success/5 px-4 py-2.5 text-sm text-success"
          role="status"
        >
          <Check class="size-4" /> {{ message }}
        </p>
        <p
          v-if="errorMessage"
          class="rounded-[10px] border border-danger/30 bg-danger/5 px-4 py-2.5 text-sm text-danger"
          role="alert"
        >
          {{ errorMessage }}
        </p>
      </div>
    </transition>

    <section class="panel mt-6 p-5 sm:p-6">
      <div class="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h2 class="font-display text-lg tracking-[-0.01em]">Invite code</h2>
          <p class="mt-0.5 text-[12px] text-ink-soft">Required for every new signup.</p>
        </div>
      </div>
      <div class="mt-3 flex max-w-lg flex-wrap gap-2">
        <input
          v-model="inviteCode"
          class="field min-w-[12rem] flex-1 font-mono text-[13px]"
          aria-label="Invite code"
        />
        <button type="button" class="btn btn-outline btn-sm" @click="copyInvite">
          <Copy class="size-3.5" /> Copy
        </button>
        <button type="button" class="btn btn-primary btn-sm" @click="saveInvite">Save</button>
      </div>
    </section>

    <section class="mt-6">
      <div class="flex items-end justify-between gap-3">
        <h2 class="font-display text-lg tracking-[-0.01em]">Quizzes</h2>
        <span class="eyebrow">{{ quizzes.length }} total</span>
      </div>

      <div v-if="loading" class="panel mt-3 space-y-2 p-4">
        <div v-for="row in 4" :key="row" class="h-10 animate-pulse rounded bg-surface-2" />
      </div>

      <div v-else-if="quizzes.length" class="panel mt-3 overflow-hidden">
        <div class="hidden md:block">
          <table class="w-full border-collapse text-left text-sm">
            <thead>
              <tr class="table-head">
                <th class="px-5 py-2.5 font-medium">Quiz</th>
                <th class="px-3 py-2.5 font-medium">Description</th>
                <th class="px-3 py-2.5 font-medium">Links</th>
                <th class="px-3 py-2.5 font-medium">Created</th>
                <th class="px-5 py-2.5 text-right font-medium">Actions</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="quiz in quizzes" :key="quiz.id" class="table-row">
                <td class="px-5 py-3">
                  <div class="flex items-center gap-2">
                    <p class="font-medium">{{ quiz.name }}</p>
                    <span v-if="!quiz.enabled" class="chip !text-ink-faint">Disabled</span>
                  </div>
                  <p class="mt-0.5 font-mono text-[10px] text-ink-faint">
                    {{ quiz.slug }}<span v-if="quiz.category"> · {{ quiz.category }}</span>
                  </p>
                </td>
                <td class="max-w-[18rem] px-3 py-3">
                  <p class="truncate text-[13px] text-ink-soft">{{ quiz.description || '—' }}</p>
                </td>
                <td class="px-3 py-3">
                  <div v-if="quiz.attachments?.length" class="flex gap-2">
                    <a
                      v-for="(url, i) in quiz.attachments"
                      :key="`${quiz.id}-${i}`"
                      :href="url"
                      target="_blank"
                      rel="noreferrer"
                      class="text-brand hover:underline"
                      :aria-label="`Attachment ${i + 1}`"
                    >
                      <ExternalLink class="size-3.5" />
                    </a>
                  </div>
                  <span v-else class="text-ink-faint">—</span>
                </td>
                <td class="whitespace-nowrap px-3 py-3 text-[11px] text-ink-faint">
                  {{ formatDate(quiz.created_at) }}
                </td>
                <td class="px-5 py-3">
                  <div class="flex flex-wrap justify-end gap-1.5">
                    <button type="button" class="btn btn-outline btn-sm" @click="openEdit(quiz)">
                      <Pencil class="size-3.5" /> Edit
                    </button>
                    <RouterLink :to="`/admin/quiz/${quiz.slug}/questions`" class="btn btn-outline btn-sm">
                      <List class="size-3.5" /> Questions
                    </RouterLink>
                    <button type="button" class="btn btn-outline btn-sm" @click="toggleEnabled(quiz)">
                      <Ban v-if="quiz.enabled" class="size-3.5" />
                      <CircleCheck v-else class="size-3.5" />
                      {{ quiz.enabled ? 'Disable' : 'Enable' }}
                    </button>
                    <button type="button" class="btn btn-danger btn-sm" @click="askDelete(quiz)">
                      <Trash2 class="size-3.5" />
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <ul class="divide-y divide-line md:hidden">
          <li v-for="quiz in quizzes" :key="quiz.id" class="p-4">
            <div class="flex items-start justify-between gap-3">
              <div class="min-w-0">
                <p class="truncate font-medium">{{ quiz.name }}</p>
                <p class="mt-0.5 font-mono text-[10px] text-ink-faint">{{ quiz.slug }}</p>
              </div>
              <span v-if="!quiz.enabled" class="chip shrink-0 !text-ink-faint">Disabled</span>
            </div>
            <p class="mt-2 line-clamp-2 text-[13px] text-ink-soft">{{ quiz.description || 'No description.' }}</p>
            <div class="mt-3 flex flex-wrap gap-1.5">
              <button type="button" class="btn btn-outline btn-sm" @click="openEdit(quiz)">
                <Pencil class="size-3.5" /> Edit
              </button>
              <RouterLink :to="`/admin/quiz/${quiz.slug}/questions`" class="btn btn-outline btn-sm">
                <List class="size-3.5" /> Questions
              </RouterLink>
              <button type="button" class="btn btn-outline btn-sm" @click="toggleEnabled(quiz)">
                {{ quiz.enabled ? 'Disable' : 'Enable' }}
              </button>
              <button type="button" class="btn btn-danger btn-sm" @click="askDelete(quiz)">
                <Trash2 class="size-3.5" /> Delete
              </button>
            </div>
          </li>
        </ul>
      </div>

      <div v-else class="panel mt-3 px-6 py-14 text-center">
        <List class="mx-auto size-6 text-ink-faint" :stroke-width="1.5" />
        <p class="mt-3 font-display text-xl">No quizzes yet</p>
        <p class="mt-1 text-sm text-ink-soft">Create a topic, then add its questions.</p>
        <RouterLink to="/admin/add-quiz" class="btn btn-primary btn-sm mt-4">
          <Plus class="size-3.5" /> Add quiz
        </RouterLink>
      </div>
    </section>

    <Dialog v-model:open="editOpen">
      <template #title>Edit quiz</template>
      <template #description>{{ editing ? `Slug: ${editing.slug}` : '' }}</template>
      <form class="space-y-4" @submit.prevent="saveEdit">
        <div class="grid gap-4 sm:grid-cols-[1.4fr_1fr]">
          <div>
            <label for="edit-name" class="label">Title</label>
            <input id="edit-name" v-model="editName" required class="field" />
          </div>
          <div>
            <label for="edit-category" class="label">Category</label>
            <input id="edit-category" v-model="editCategory" class="field" />
          </div>
        </div>
        <div>
          <label for="edit-description" class="label">Description</label>
          <textarea id="edit-description" v-model="editDescription" rows="3" class="field h-auto py-2.5" />
        </div>
        <div>
          <label for="edit-attachments" class="label">Attachments <span class="text-ink-faint">(one URL per line)</span></label>
          <textarea
            id="edit-attachments"
            v-model="editAttachments"
            rows="3"
            class="field h-auto py-2.5 font-mono text-[12px]"
            placeholder="https://example.com/file.pdf"
          />
        </div>
        <div class="flex justify-end gap-2 pt-1">
          <button type="button" class="btn btn-outline btn-sm" @click="editOpen = false">Cancel</button>
          <button type="submit" class="btn btn-primary btn-sm" :disabled="editSaving">
            {{ editSaving ? 'Saving…' : 'Save changes' }}
          </button>
        </div>
      </form>
    </Dialog>

    <AlertDialog v-model:open="deleteOpen" @confirm="removeQuiz">
      <template #title>Delete this quiz?</template>
      <template #description>
        “{{ pendingDelete?.name }}” and all of its questions will be removed. Scores tied to this quiz are removed too.
      </template>
    </AlertDialog>
  </div>
</template>
