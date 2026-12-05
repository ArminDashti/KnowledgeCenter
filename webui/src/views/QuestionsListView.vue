<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { Pencil, Plus, Trash2 } from 'lucide-vue-next'
import QuestionFormModal from '@/components/QuestionFormModal.vue'
import { Button } from '@/components/ui/button'
import { adminDeleteQuestion, adminListQuestions, type AdminQuestion } from '@/api/client'

const route = useRoute()
const slug = computed(() => String(route.params.slug ?? ''))
const questions = ref<AdminQuestion[]>([])
const errorMessage = ref<string | null>(null)
const selected = ref<Set<string>>(new Set())
const modalOpen = ref(false)
const editing = ref<AdminQuestion | null>(null)

const labels = ['A', 'B', 'C', 'D'] as const
const allSelected = computed(() => questions.value.length > 0 && selected.value.size === questions.value.length)

async function load() {
  errorMessage.value = null
  selected.value = new Set()
  try {
    questions.value = await adminListQuestions(slug.value)
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Failed to load'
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

function openEdit(q: AdminQuestion) {
  editing.value = q
  modalOpen.value = true
}

function typeLabel(t: string): string {
  if (!t || t === 'multiple_choice') return 'Multiple choice'
  return t
}

function difficultyLabel(d: string): string {
  if (d === 'easy') return 'Easy'
  if (d === 'hard') return 'Hard'
  return 'Medium'
}

async function removeSelected() {
  if (selected.value.size === 0) return
  if (!confirm(`Delete ${selected.value.size} question(s)?`)) return
  try {
    for (const id of selected.value) await adminDeleteQuestion(slug.value, id)
    await load()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Delete failed'
  }
}
</script>

<template>
  <div class="mx-auto max-w-6xl space-y-4 px-4 py-10">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <h1 class="font-display text-2xl tracking-tight">Questions — {{ slug }}</h1>
      <div class="flex flex-wrap gap-2">
        <Button variant="outline" size="sm" class="gap-1.5 text-red-600" :disabled="selected.size === 0" @click="removeSelected">
          <Trash2 :size="14" /> Delete selected
        </Button>
        <Button size="sm" class="gap-1.5" @click="openCreate"><Plus :size="14" /> Add question</Button>
      </div>
    </div>

    <p v-if="errorMessage" class="text-sm text-red-600">{{ errorMessage }}</p>

    <div class="overflow-x-auto rounded-md border border-border">
      <table class="w-full min-w-[800px] border-collapse text-sm">
        <thead class="bg-muted/50 text-left">
          <tr>
            <th class="px-3 py-2 font-medium">
              <input type="checkbox" :checked="allSelected" aria-label="Select all" @change="toggleAll" />
            </th>
            <th class="px-3 py-2 font-medium">Number</th>
            <th class="px-3 py-2 font-medium">Question</th>
            <th class="px-3 py-2 font-medium">Type</th>
            <th class="px-3 py-2 font-medium">Option</th>
            <th class="px-3 py-2 font-medium">Difficulty</th>
            <th class="px-3 py-2 font-medium">Edit</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(q, index) in questions" :key="q.id" class="border-t border-border">
            <td class="px-3 py-2 align-middle">
              <input type="checkbox" :checked="selected.has(q.id)" :aria-label="`Select question ${index + 1}`" @change="toggleOne(q.id)" />
            </td>
            <td class="px-3 py-2 align-middle">{{ index + 1 }}</td>
            <td class="max-w-md px-3 py-2 align-middle">{{ q.prompt }}</td>
            <td class="whitespace-nowrap px-3 py-2 align-middle">{{ typeLabel(q.question_type) }}</td>
            <td class="px-3 py-2 align-middle">{{ labels[q.correct_index] ?? '—' }}</td>
            <td class="px-3 py-2 align-middle">{{ difficultyLabel(q.difficulty) }}</td>
            <td class="px-3 py-2 align-middle">
              <Button size="sm" variant="outline" class="gap-1.5" @click="openEdit(q)"><Pencil :size="14" /> Edit</Button>
            </td>
          </tr>
          <tr v-if="questions.length === 0">
            <td colspan="7" class="px-3 py-6 text-center text-muted-foreground">No questions yet.</td>
          </tr>
        </tbody>
      </table>
    </div>

    <QuestionFormModal v-model:open="modalOpen" :quiz-name="slug" :question="editing" @saved="load" />
  </div>
</template>
