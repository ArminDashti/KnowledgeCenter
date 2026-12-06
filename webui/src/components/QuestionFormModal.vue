<script setup lang="ts">
import { ref, watch } from 'vue'
import { Dialog } from '@/components/ui/dialog'
import {
  adminCreateQuestion,
  adminFindSimilarQuestions,
  adminUpdateQuestion,
  type AdminQuestion,
  type QuestionPayload,
  type SimilarQuestion,
} from '@/api/client'

const props = defineProps<{
  open: boolean
  quizName: string
  question?: AdminQuestion | null
}>()

const emit = defineEmits<{
  'update:open': [value: boolean]
  saved: []
}>()

const dialogOpen = ref(props.open)
const prompt = ref('')
const optionA = ref('')
const optionB = ref('')
const optionC = ref('')
const optionD = ref('')
const correctIndex = ref(0)
const questionType = ref('multiple_choice')
const difficulty = ref<'easy' | 'medium' | 'hard'>('medium')
const errorMessage = ref<string | null>(null)
const submitting = ref(false)
const similarQuestions = ref<SimilarQuestion[]>([])
const duplicatesCheckedFor = ref('')

const isEdit = () => Boolean(props.question?.id)

function resetFromQuestion() {
  const q = props.question
  if (q) {
    prompt.value = q.prompt
    optionA.value = q.option_a
    optionB.value = q.option_b
    optionC.value = q.option_c
    optionD.value = q.option_d
    correctIndex.value = q.correct_index
    questionType.value = q.question_type || 'multiple_choice'
    difficulty.value = q.difficulty === 'easy' || q.difficulty === 'hard' ? q.difficulty : 'medium'
  } else {
    prompt.value = ''
    optionA.value = ''
    optionB.value = ''
    optionC.value = ''
    optionD.value = ''
    correctIndex.value = 0
    questionType.value = 'multiple_choice'
    difficulty.value = 'medium'
  }
  errorMessage.value = null
  similarQuestions.value = []
  duplicatesCheckedFor.value = ''
}

watch(
  () => props.open,
  (open) => {
    dialogOpen.value = open
    if (open) resetFromQuestion()
  },
)

watch(dialogOpen, (open) => {
  if (!open) emit('update:open', false)
})

function close() {
  dialogOpen.value = false
}

async function onSubmit() {
  errorMessage.value = null
  const trimmedPrompt = prompt.value.trim()
  if (trimmedPrompt.length < 3) {
    errorMessage.value = 'Enter a question prompt with at least 3 characters.'
    return
  }
  submitting.value = true
  const body: QuestionPayload = {
    prompt: trimmedPrompt,
    option_a: optionA.value.trim(),
    option_b: optionB.value.trim(),
    option_c: optionC.value.trim(),
    option_d: optionD.value.trim(),
    correct_index: correctIndex.value,
    question_type: questionType.value.trim() || 'multiple_choice',
    difficulty: difficulty.value,
  }
  try {
    if (duplicatesCheckedFor.value !== trimmedPrompt) {
      similarQuestions.value = await adminFindSimilarQuestions(props.quizName, trimmedPrompt)
      duplicatesCheckedFor.value = trimmedPrompt
      if (similarQuestions.value.some((question) => question.id !== props.question?.id)) {
        return
      }
    }
    if (isEdit() && props.question) {
      await adminUpdateQuestion(props.quizName, props.question.id, body)
    } else {
      await adminCreateQuestion(props.quizName, body)
    }
    emit('saved')
    close()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Save failed'
  } finally {
    submitting.value = false
  }
}

function continueDespiteMatches() {
  duplicatesCheckedFor.value = prompt.value.trim()
  similarQuestions.value = []
  void onSubmit()
}
</script>

<template>
  <Dialog v-model:open="dialogOpen">
    <template #title>{{ isEdit() ? 'Edit question' : 'Add question' }}</template>
    <template #description>Quiz: {{ quizName }}</template>
    <form class="space-y-4" @submit.prevent="onSubmit">
      <div>
        <label for="question-prompt" class="label">Prompt</label>
        <textarea id="question-prompt" v-model="prompt" required rows="3" class="field h-auto py-2.5" />
      </div>

      <div v-if="similarQuestions.length" class="rounded-[10px] border border-brand/40 bg-brand/5 p-3 text-sm">
        <p class="font-medium text-ink">Similar questions found</p>
        <p class="mt-1 text-[12px] text-ink-soft">
          Review these matches before deciding whether to save this question.
        </p>
        <ul class="mt-2 list-disc space-y-1 pl-5 text-[12px] text-ink-soft">
          <li v-for="match in similarQuestions" :key="match.id">
            {{ Math.round(match.similarity * 100) }}% · {{ match.prompt }}
          </li>
        </ul>
        <button type="button" class="btn btn-outline btn-sm mt-3" @click="continueDespiteMatches">
          Save anyway
        </button>
      </div>

      <div class="grid gap-3 sm:grid-cols-2">
        <div>
          <label for="question-a" class="label">Option A</label>
          <input id="question-a" v-model="optionA" required class="field" />
        </div>
        <div>
          <label for="question-b" class="label">Option B</label>
          <input id="question-b" v-model="optionB" required class="field" />
        </div>
        <div>
          <label for="question-c" class="label">Option C</label>
          <input id="question-c" v-model="optionC" required class="field" />
        </div>
        <div>
          <label for="question-d" class="label">Option D</label>
          <input id="question-d" v-model="optionD" required class="field" />
        </div>
      </div>

      <div class="grid gap-3 sm:grid-cols-3">
        <div>
          <label for="question-correct" class="label">Correct option</label>
          <select id="question-correct" v-model.number="correctIndex" class="field">
            <option :value="0">A</option>
            <option :value="1">B</option>
            <option :value="2">C</option>
            <option :value="3">D</option>
          </select>
        </div>
        <div>
          <label for="question-type" class="label">Type</label>
          <input id="question-type" v-model="questionType" class="field" />
        </div>
        <div>
          <label for="question-difficulty" class="label">Difficulty</label>
          <select id="question-difficulty" v-model="difficulty" class="field">
            <option value="easy">Easy</option>
            <option value="medium">Medium</option>
            <option value="hard">Hard</option>
          </select>
        </div>
      </div>

      <p
        v-if="errorMessage"
        class="rounded-[10px] border border-danger/30 bg-danger/5 px-3.5 py-2.5 text-sm text-danger"
        role="alert"
      >
        {{ errorMessage }}
      </p>

      <div class="flex justify-end gap-2 border-t border-line pt-4">
        <button type="button" class="btn btn-outline btn-sm" @click="close">Cancel</button>
        <button type="submit" class="btn btn-primary btn-sm" :disabled="submitting">
          {{ submitting ? 'Saving…' : isEdit() ? 'Save' : 'Add question' }}
        </button>
      </div>
    </form>
  </Dialog>
</template>