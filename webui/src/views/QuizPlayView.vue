<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ArrowLeft,
  Check,
  ChevronLeft,
  RotateCcw,
  Trophy,
} from 'lucide-vue-next'
import { playQuiz, submitQuiz, type PlayQuestion, type Quiz } from '@/api/client'
import { scorePercent } from '@/lib/scoring'

const route = useRoute()
const router = useRouter()
const slug = computed(() => String(route.params.slug ?? ''))

const quiz = ref<Quiz | null>(null)
const questions = ref<PlayQuestion[]>([])
const answers = ref<Record<string, number>>({})
const currentIndex = ref(0)
const result = ref<{ correct: number; total: number } | null>(null)
const errorMessage = ref<string | null>(null)
const loading = ref(true)
const submitting = ref(false)

const letters = ['A', 'B', 'C', 'D'] as const
const current = computed(() => questions.value[currentIndex.value] ?? null)
const optionList = computed(() =>
  current.value
    ? [current.value.option_a, current.value.option_b, current.value.option_c, current.value.option_d]
    : [],
)
const selected = computed(() =>
  current.value ? answers.value[current.value.id] : undefined,
)
const answeredCount = computed(
  () => questions.value.filter((question) => answers.value[question.id] !== undefined).length,
)
const allAnswered = computed(
  () => questions.value.length > 0 && answeredCount.value === questions.value.length,
)
const isLast = computed(() => currentIndex.value >= questions.value.length - 1)
const progress = computed(() =>
  questions.value.length ? ((currentIndex.value + 1) / questions.value.length) * 100 : 0,
)
const resultPercent = computed(() =>
  result.value ? scorePercent(result.value.correct, result.value.total) : 0,
)

async function load() {
  loading.value = true
  errorMessage.value = null
  result.value = null
  answers.value = {}
  currentIndex.value = 0
  try {
    const data = await playQuiz(slug.value)
    quiz.value = data.quiz
    questions.value = data.questions
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Failed to load quiz'
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(slug, load)

function select(index: number) {
  if (!current.value) return
  answers.value = { ...answers.value, [current.value.id]: index }
}

function goBack() {
  if (currentIndex.value > 0) currentIndex.value -= 1
}

function goForward() {
  if (!current.value || selected.value === undefined) return
  if (!isLast.value) {
    currentIndex.value += 1
    return
  }
  if (allAnswered.value) void onSubmit()
}

async function onSubmit() {
  if (!allAnswered.value) return
  errorMessage.value = null
  submitting.value = true
  try {
    const payload = questions.value.map((question) => ({
      question_id: question.id,
      selected_index: answers.value[question.id] ?? -1,
    }))
    const res = await submitQuiz(slug.value, payload)
    result.value = { correct: res.correct, total: res.total }
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Submit failed'
  } finally {
    submitting.value = false
  }
}

function onKey(event: KeyboardEvent) {
  if (loading.value || result.value || !current.value) return
  const key = event.key.toLowerCase()
  const numeric = ['1', '2', '3', '4'].indexOf(key)
  const alpha = ['a', 'b', 'c', 'd'].indexOf(key)
  const index = numeric >= 0 ? numeric : alpha
  if (index >= 0) {
    event.preventDefault()
    select(index)
    return
  }
  if (key === 'enter') {
    event.preventDefault()
    goForward()
  }
}

onMounted(() => window.addEventListener('keydown', onKey))
onUnmounted(() => window.removeEventListener('keydown', onKey))

function backToList() {
  void router.push('/quiz')
}
</script>

<template>
  <div class="mx-auto max-w-3xl">
    <div class="flex items-center justify-between gap-3 border-b border-line pb-4">
      <button type="button" class="btn btn-ghost btn-sm" @click="backToList">
        <ArrowLeft class="size-3.5" /> All quizzes
      </button>
      <span v-if="quiz" class="eyebrow">{{ quiz.name }}</span>
    </div>

    <div v-if="loading" class="mt-6 space-y-5">
      <div class="h-3 w-32 animate-pulse rounded-[2px] bg-surface-2" />
      <div class="panel space-y-5 p-6 sm:p-8">
        <div class="h-7 w-3/4 animate-pulse rounded-[2px] bg-surface-2" />
        <div class="space-y-2 pt-2">
          <div v-for="index in 4" :key="index" class="h-12 animate-pulse rounded-[4px] bg-surface-2" />
        </div>
      </div>
    </div>

    <p v-else-if="errorMessage && !result" class="notice notice-danger mt-6" role="alert">
      {{ errorMessage }}
    </p>

    <template v-else-if="quiz && result">
      <section class="panel mt-6 overflow-hidden">
        <div class="grid gap-6 border-b border-line px-6 py-8 sm:grid-cols-[auto_minmax(0,1fr)] sm:items-end sm:px-10 sm:py-10">
          <div>
            <p class="eyebrow">Result</p>
            <p class="mt-3 font-display text-[5rem] leading-[0.8] tnum tracking-[-0.03em]">
              {{ resultPercent }}<span class="text-2xl text-ink-faint">%</span>
            </p>
          </div>
          <div class="sm:pb-1">
            <p class="font-display text-2xl tracking-[-0.01em]">
              {{ result.correct }} of {{ result.total }} correct
            </p>
            <p class="mt-2 max-w-md text-sm leading-6 text-ink-soft">
              {{
                resultPercent >= 80
                  ? 'Strong run. This one is yours — try the next topic.'
                  : resultPercent >= 50
                    ? 'Solid. A second pass should sharpen the weak spots.'
                    : 'Rough round. Review the archive, then take another run.'
              }}
            </p>
          </div>
        </div>

        <div class="px-6 py-5 sm:px-10">
          <div class="meter">
            <div class="meter-fill" :style="{ width: `${resultPercent}%` }" />
          </div>
          <div class="mt-5 flex flex-wrap items-center gap-2">
            <button type="button" class="btn btn-primary" @click="load">
              <RotateCcw class="size-4" /> Try again
            </button>
            <RouterLink to="/scores" class="btn btn-outline">
              <Trophy class="size-4" /> Score board
            </RouterLink>
            <button type="button" class="btn btn-ghost" @click="backToList">All quizzes</button>
          </div>
        </div>
      </section>
    </template>

    <template v-else-if="current">
      <div class="mt-6">
        <div class="flex items-center justify-between gap-3">
          <span class="font-mono text-[10px] uppercase tracking-[0.12em] text-ink-faint">
            Question {{ String(currentIndex + 1).padStart(2, '0') }} / {{ String(questions.length).padStart(2, '0') }}
          </span>
          <span class="font-mono text-[10px] text-ink-faint tnum">
            {{ answeredCount }}/{{ questions.length }} answered
          </span>
        </div>
        <div
          class="meter mt-2"
          role="progressbar"
          :aria-valuenow="currentIndex + 1"
          aria-valuemin="1"
          :aria-valuemax="questions.length"
        >
          <div class="meter-fill" :style="{ width: `${progress}%` }" />
        </div>
      </div>

      <section class="panel mt-5 p-5 sm:p-8">
        <div class="flex items-center justify-between gap-3">
          <span class="eyebrow">Multiple choice</span>
          <span class="font-mono text-[10px] uppercase tracking-[0.1em] text-ink-faint">
            {{ quiz?.name }}
          </span>
        </div>

        <h1 class="display-2 mt-4 leading-[1.2]">
          {{ current.prompt }}
        </h1>

        <div class="mt-7 space-y-2" role="group" :aria-label="`Question ${currentIndex + 1}`">
          <button
            v-for="(option, index) in optionList"
            :key="index"
            type="button"
            class="option"
            :class="{ 'is-selected': selected === index }"
            :aria-pressed="selected === index"
            @click="select(index)"
          >
            <span class="option-key">
              <Check v-if="selected === index" class="size-3.5" />
              <template v-else>{{ letters[index] }}</template>
            </span>
            <span class="text-sm leading-6">{{ option }}</span>
          </button>
        </div>

        <div class="mt-8 flex flex-wrap items-center justify-between gap-3 border-t border-line pt-4">
          <button
            type="button"
            class="btn btn-ghost btn-sm"
            :disabled="currentIndex === 0"
            @click="goBack"
          >
            <ChevronLeft class="size-3.5" /> Back
          </button>

          <span class="hidden items-center gap-1.5 text-[11px] text-ink-faint sm:flex">
            <span class="kbd">1</span>–<span class="kbd">4</span> or
            <span class="kbd">A</span>–<span class="kbd">D</span> · <span class="kbd">Enter</span> to continue
          </span>

          <button
            v-if="!isLast"
            type="button"
            class="btn btn-primary btn-sm"
            :disabled="selected === undefined"
            @click="goForward"
          >
            Next
          </button>
          <button
            v-else
            type="button"
            class="btn btn-primary btn-sm"
            :disabled="!allAnswered || submitting"
            :title="!allAnswered ? `${questions.length - answeredCount} unanswered` : undefined"
            @click="onSubmit"
          >
            {{ submitting ? 'Submitting…' : 'Submit answers' }}
          </button>
        </div>
      </section>

      <p class="mt-3 text-center text-[11px] text-ink-faint">
        Answers are graded together when you submit.
      </p>
    </template>
  </div>
</template>
