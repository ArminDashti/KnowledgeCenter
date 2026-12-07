<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ArrowRight, BookOpen, Play, Settings, Trophy } from 'lucide-vue-next'
import { fetchQuizzes, fetchScores, type Quiz, type ScoreBoardEntry } from '@/api/client'
import { useAuth } from '@/composables/useAuth'
import { scorePercent } from '@/lib/scoring'

const router = useRouter()
const { isAuthenticated, isAdmin } = useAuth()
const quizzes = ref<Quiz[]>([])
const scores = ref<ScoreBoardEntry[]>([])
const errorMessage = ref<string | null>(null)
const loading = ref(true)

const bestBySlug = computed(() => {
  const map = new Map<string, ScoreBoardEntry>()
  for (const score of scores.value) {
    if (score.kind !== 'cs' || !score.quiz_slug) continue
    const current = map.get(score.quiz_slug)
    if (!current || scorePercent(score.correct, score.total) > scorePercent(current.correct, current.total)) {
      map.set(score.quiz_slug, score)
    }
  }
  return map
})

onMounted(async () => {
  try {
    const [list, rows] = await Promise.all([fetchQuizzes(), fetchScores(undefined, 200)])
    quizzes.value = list
    scores.value = rows
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Failed to load quizzes'
  } finally {
    loading.value = false
  }
})

function start(quiz: Quiz) {
  if (!isAuthenticated.value) {
    void router.push({ name: 'login', query: { redirect: `/quiz/${quiz.slug}` } })
    return
  }
  void router.push(`/quiz/${quiz.slug}`)
}
</script>

<template>
  <div class="mx-auto max-w-5xl">
    <header class="flex flex-wrap items-end justify-between gap-4 border-b border-line pb-7">
      <div class="flex items-start gap-4">
        <span class="hidden font-display text-[2.75rem] italic leading-none text-quiz-cs sm:block">01</span>
        <div>
          <p class="eyebrow">Practice · Computer science</p>
          <h1 class="display-1 mt-2">Quiz topics</h1>
          <p class="lede mt-3">
            Pick a topic, answer at your own pace, and submit for a scored attempt.
          </p>
        </div>
      </div>
      <RouterLink v-if="isAdmin" to="/admin" class="btn btn-outline btn-sm">
        <Settings class="size-3.5" /> Manage
      </RouterLink>
    </header>

    <p v-if="errorMessage" class="notice notice-danger mt-6" role="alert">
      {{ errorMessage }}
    </p>

    <div v-if="loading" class="mt-8 grid gap-4 sm:grid-cols-2">
      <div v-for="index in 4" :key="index" class="panel space-y-4 p-6">
        <div class="h-4 w-24 animate-pulse rounded-[2px] bg-surface-2" />
        <div class="h-7 w-40 animate-pulse rounded-[2px] bg-surface-2" />
        <div class="h-3 w-full animate-pulse rounded-[2px] bg-surface-2" />
        <div class="h-10 w-28 animate-pulse rounded-[2px] bg-surface-2" />
      </div>
    </div>

    <div v-else-if="quizzes.length" class="mt-8 grid gap-4 sm:grid-cols-2">
      <article
        v-for="(quiz, index) in quizzes"
        :key="quiz.id"
        class="group flex flex-col border border-line bg-surface p-5 transition-colors duration-150 hover:border-line-strong sm:p-6"
      >
        <div class="flex items-start justify-between gap-3">
          <span class="index-num">{{ String(index + 1).padStart(2, '0') }}</span>
          <span class="chip !border-quiz-cs/30 !bg-quiz-cs/10 !text-quiz-cs">
            {{ quiz.category || 'CS' }}
          </span>
        </div>

        <h2 class="display-3 mt-6">{{ quiz.name }}</h2>
        <p class="mt-1.5 line-clamp-2 min-h-[2.5rem] text-[13px] leading-5 text-ink-soft">
          {{ quiz.description || 'No description yet.' }}
        </p>

        <div v-if="quiz.attachments?.length" class="mt-3 flex flex-wrap gap-x-3 gap-y-1 text-xs">
          <a
            v-for="(url, i) in quiz.attachments"
            :key="`${quiz.id}-att-${i}`"
            :href="url"
            target="_blank"
            rel="noreferrer"
            class="text-brand hover:underline"
          >
            Attachment {{ i + 1 }}
          </a>
        </div>

        <div class="mt-auto pt-6">
          <div class="border-t border-line pt-4">
            <div class="flex items-center justify-between gap-3">
              <span class="flex items-center gap-1.5 text-[11px] text-ink-faint">
                <Trophy class="size-3.5" />
                <template v-if="bestBySlug.get(quiz.slug)">
                  Best
                  {{ bestBySlug.get(quiz.slug)?.correct }}/{{ bestBySlug.get(quiz.slug)?.total }}
                  · {{ scorePercent(bestBySlug.get(quiz.slug)?.correct ?? 0, bestBySlug.get(quiz.slug)?.total ?? 0) }}%
                </template>
                <template v-else>Not attempted</template>
              </span>
              <button type="button" class="btn btn-primary btn-sm" @click="start(quiz)">
                <Play class="size-3.5" />
                {{ isAuthenticated ? 'Start' : 'Log in' }}
              </button>
            </div>
            <div
              v-if="bestBySlug.get(quiz.slug)"
              class="meter mt-3"
              aria-hidden="true"
            >
              <div
                class="meter-fill"
                :style="{
                  width: `${scorePercent(bestBySlug.get(quiz.slug)?.correct ?? 0, bestBySlug.get(quiz.slug)?.total ?? 1)}%`,
                }"
              />
            </div>
          </div>
        </div>
      </article>
    </div>

    <div v-else class="panel mt-8 px-6 py-16 text-center">
      <BookOpen class="mx-auto size-6 text-ink-faint" :stroke-width="1.5" />
      <p class="mt-3 font-display text-xl">No quizzes yet</p>
      <p class="mx-auto mt-1 max-w-sm text-sm leading-6 text-ink-soft">
        Quizzes added by an admin will appear here.
      </p>
      <RouterLink v-if="isAdmin" to="/admin/add-quiz" class="btn btn-outline btn-sm mt-4">
        <ArrowRight class="size-3.5" /> Add the first quiz
      </RouterLink>
    </div>

    <section class="mt-12" aria-labelledby="geo-heading">
      <div class="flex items-baseline justify-between gap-4 border-b border-line pb-3">
        <h2 id="geo-heading" class="display-2">Geography</h2>
        <span class="eyebrow">10 rounds each</span>
      </div>

      <div class="mt-5 grid gap-3 sm:grid-cols-2">
        <RouterLink
          to="/geo/flag"
          class="group flex items-center gap-4 border border-line bg-surface p-5 transition-colors hover:border-line-strong"
        >
          <span class="grid size-11 shrink-0 place-items-center rounded-[3px] border border-line text-quiz-geo">
            <Trophy class="size-5" :stroke-width="1.6" />
          </span>
          <span class="flex-1">
            <span class="block font-display text-lg">Flag quiz</span>
            <span class="block text-xs text-ink-soft">Identify the country from its flag</span>
          </span>
          <ArrowRight class="size-4 text-ink-faint transition-transform group-hover:translate-x-0.5 group-hover:text-ink" />
        </RouterLink>
        <RouterLink
          to="/geo/map"
          class="group flex items-center gap-4 border border-line bg-surface p-5 transition-colors hover:border-line-strong"
        >
          <span class="grid size-11 shrink-0 place-items-center rounded-[3px] border border-line text-quiz-geo">
            <BookOpen class="size-5" :stroke-width="1.6" />
          </span>
          <span class="flex-1">
            <span class="block font-display text-lg">Map quiz</span>
            <span class="block text-xs text-ink-soft">Find the highlighted country</span>
          </span>
          <ArrowRight class="size-4 text-ink-faint transition-transform group-hover:translate-x-0.5 group-hover:text-ink" />
        </RouterLink>
      </div>
    </section>
  </div>
</template>
