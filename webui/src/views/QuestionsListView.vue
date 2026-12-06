<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ArrowLeft, ListChecks, Pencil, Plus, Trash2 } from 'lucide-vue-next'
import QuestionFormModal from '@/components/QuestionFormModal.vue'
import { AlertDialog } from '@/components/ui/alert-dialog'
import { adminDeleteQuestion, adminListQuestions, type AdminQuestion } from '@/api/client'

const route = useRoute()
const slug = computed(() => String(route.params.slug ?? ''))
const questions = ref<AdminQuestion[]>([])
const errorMessage = ref<string | null>(null)
const loading = ref(true)
const selected = ref<Set<string>>(new Set())
const modalOpen = ref(false)
const editing = ref<AdminQuestion | null>(null)
const deleteOpen = ref(false)

const labels = ['A', 'B', 'C', 'D'] as const
const allSelected = computed(
  () => questions.value.length > 0 && selected.value.size === questions.value.length,
)

async function load() {
  errorMessage.value = null
  loading.value = true
  selected.value = new Set()
  try {
    questions.value = await adminListQuestions(slug.value)
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Failed to load'
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(slug, load)

function toggleAll() {
  selected.value = allSelected.value ? new Set() : new Set(questions.value.map((q) => q.id))
}

function toggleOne(id: string) {
  const next = new Set(selected.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  selected.value = next
}

function openCreate() {
  editing.value = null
  modalOpen.value = true
}

function openEdit(question: AdminQuestion) {
  editing.value = question
  modalOpen.value = true
}

function typeLabel(value: string): string {
  if (!value || value === 'multiple_choice') return 'Multiple choice'
  return value
}

function difficultyLabel(value: string): string {
  if (value === 'easy') return 'Easy'
  if (value === 'hard') return 'Hard'
  return 'Medium'
}

function difficultyClass(value: string): string {
  if (value === 'easy') return 'text-success border-success/30 bg-success/10'
  if (value === 'hard') return 'text-danger border-danger/30 bg-danger/10'
  return 'text-ink-soft border-line-strong bg-surface-2'
}

async function removeSelected() {
  if (selected.value.size === 0) return
  deleteOpen.value = false
  try {
    for (const id of selected.value) await adminDeleteQuestion(slug.value, id)
    await load()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Delete failed'
  }
}
</script>

<template>
  <div class="mx-auto max-w-6xl">
    <RouterLink to="/admin" class="text-xs text-ink-soft hover:text-ink">
      <span class="flex items-center gap-1"><ArrowLeft class="size-3.5" /> Management</span>
    </RouterLink>

    <header class="mt-4 flex flex-wrap items-end justify-between gap-3">
      <div>
        <p class="eyebrow">Questions</p>
        <h1 class="mt-2 font-display text-[2rem] leading-tight tracking-[-0.02em]">{{ slug }}</h1>
        <p class="mt-1 text-sm text-ink-soft">
          {{ questions.length }} question{{ questions.length === 1 ? '' : 's' }} in this quiz.
        </p>
      </div>
      <div class="flex flex-wrap gap-2">
        <button
          type="button"
          class="btn btn-danger btn-sm"
          :disabled="selected.size === 0"
          @click="deleteOpen = true"
        >
          <Trash2 class="size-3.5" /> Delete selected{{ selected.size ? ` (${selected.size})` : '' }}
        </button>
        <button type="button" class="btn btn-primary btn-sm" @click="openCreate">
          <Plus class="size-3.5" /> Add question
        </button>
      </div>
    </header>

    <p
      v-if="errorMessage"
      class="mt-5 rounded-[10px] border border-danger/30 bg-danger/5 px-4 py-3 text-sm text-danger"
      role="alert"
    >
      {{ errorMessage }}
    </p>

    <div v-if="loading" class="panel mt-6 space-y-2 p-4">
      <div v-for="row in 5" :key="row" class="h-10 animate-pulse rounded bg-surface-2" />
    </div>

    <div v-else-if="questions.length" class="panel mt-6 overflow-hidden">
      <div class="hidden md:block">
        <table class="w-full border-collapse text-left text-sm">
          <thead>
            <tr class="table-head">
              <th class="w-12 px-4 py-2.5">
                <input
                  type="checkbox"
                  :checked="allSelected"
                  aria-label="Select all questions"
                  class="size-4 accent-[var(--brand)]"
                  @change="toggleAll"
                />
              </th>
              <th class="w-14 px-2 py-2.5 font-medium">#</th>
              <th class="px-3 py-2.5 font-medium">Question</th>
              <th class="px-3 py-2.5 font-medium">Type</th>
              <th class="px-3 py-2.5 font-medium">Answer</th>
              <th class="px-3 py-2.5 font-medium">Difficulty</th>
              <th class="px-4 py-2.5 text-right font-medium">Edit</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(question, index) in questions" :key="question.id" class="table-row">
              <td class="px-4 py-3">
                <input
                  type="checkbox"
                  :checked="selected.has(question.id)"
                  :aria-label="`Select question ${index + 1}`"
                  class="size-4 accent-[var(--brand)]"
                  @change="toggleOne(question.id)"
                />
              </td>
              <td class="px-2 py-3 font-mono text-[11px] tnum text-ink-faint">{{ index + 1 }}</td>
              <td class="max-w-md px-3 py-3">
                <p class="line-clamp-2">{{ question.prompt }}</p>
              </td>
              <td class="whitespace-nowrap px-3 py-3 text-[13px] text-ink-soft">
                {{ typeLabel(question.question_type) }}
              </td>
              <td class="px-3 py-3">
                <span class="chip !text-quiz-cs !border-quiz-cs/30 !bg-quiz-cs/10">
                  {{ labels[question.correct_index] ?? '—' }}
                </span>
              </td>
              <td class="px-3 py-3">
                <span class="chip" :class="difficultyClass(question.difficulty)">
                  {{ difficultyLabel(question.difficulty) }}
                </span>
              </td>
              <td class="px-4 py-3 text-right">
                <button type="button" class="btn btn-outline btn-sm" @click="openEdit(question)">
                  <Pencil class="size-3.5" /> Edit
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <ul class="divide-y divide-line md:hidden">
        <li v-for="(question, index) in questions" :key="question.id" class="p-4">
          <div class="flex items-start gap-3">
            <input
              type="checkbox"
              :checked="selected.has(question.id)"
              :aria-label="`Select question ${index + 1}`"
              class="mt-1 size-4 accent-[var(--brand)]"
              @change="toggleOne(question.id)"
            />
            <div class="min-w-0 flex-1">
              <p class="text-[13px] leading-5">{{ question.prompt }}</p>
              <div class="mt-2 flex flex-wrap items-center gap-1.5">
                <span class="chip">#{{ index + 1 }}</span>
                <span class="chip !text-quiz-cs !border-quiz-cs/30 !bg-quiz-cs/10">
                  Answer {{ labels[question.correct_index] ?? '—' }}
                </span>
                <span class="chip" :class="difficultyClass(question.difficulty)">
                  {{ difficultyLabel(question.difficulty) }}
                </span>
              </div>
            </div>
            <button type="button" class="btn btn-outline btn-sm shrink-0" @click="openEdit(question)">
              <Pencil class="size-3.5" />
            </button>
          </div>
        </li>
      </ul>
    </div>

    <div v-else class="panel mt-6 px-6 py-14 text-center">
      <ListChecks class="mx-auto size-6 text-ink-faint" :stroke-width="1.5" />
      <p class="mt-3 font-display text-xl">No questions yet</p>
      <p class="mt-1 text-sm text-ink-soft">Add the first question to make this quiz playable.</p>
      <button type="button" class="btn btn-primary btn-sm mt-4" @click="openCreate">
        <Plus class="size-3.5" /> Add question
      </button>
    </div>

    <QuestionFormModal v-model:open="modalOpen" :quiz-name="slug" :question="editing" @saved="load" />

    <AlertDialog v-model:open="deleteOpen" @confirm="removeSelected">
      <template #title>Delete selected questions?</template>
      <template #description>
        {{ selected.size }} question{{ selected.size === 1 ? '' : 's' }} will be permanently removed from this quiz.
      </template>
    </AlertDialog>
  </div>
</template>
