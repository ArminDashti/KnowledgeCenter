<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ArrowRight, ArrowUpRight, BookOpen, MapPin, Plus, Trophy } from 'lucide-vue-next'
import {
  fetchQuizzes,
  fetchScores,
  type ScoreBoardEntry,
} from '@/api/client'
import { useTopics } from '@/composables/useTopics'
import { useAuth } from '@/composables/useAuth'
import { plural } from '@/lib/format'
import { scorePercent } from '@/lib/scoring'
import { TOPICS } from '@/lib/topics'

const { topics, refresh } = useTopics()
const { user, isAuthenticated } = useAuth()

const scores = ref<ScoreBoardEntry[]>([])
const quizCount = ref(0)
const loading = ref(true)
const error = ref('')

const total = computed(() => topics.value.reduce((sum, topic) => sum + topic.count, 0))

const greeting = computed(() => {
  const hour = new Date().getHours()
  if (hour < 12) return 'Good morning'
  if (hour < 18) return 'Good afternoon'
  return 'Good evening'
})

const today = computed(() =>
  new Intl.DateTimeFormat(undefined, {
    weekday: 'long',
    day: 'numeric',
    month: 'long',
  }).format(new Date()),
)

const myScores = computed(() =>
  user.value?.username ? scores.value.filter((score) => score.username === user.value?.username) : [],
)

function bestOf(kinds: string[]): ScoreBoardEntry | null {
  const pool = myScores.value.filter((score) => kinds.includes(score.kind))
  if (!pool.length) return null
  return pool.reduce(
    (best, score) =>
      scorePercent(score.correct, score.total) > scorePercent(best.correct, best.total) ? score : best,
    pool[0] as ScoreBoardEntry,
  )
}

const csBest = computed(() => bestOf(['cs']))
const geoBest = computed(() => bestOf(['geo_flag', 'geo_map']))

const recent = computed(() =>
  [...scores.value]
    .sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime())
    .slice(0, 8),
)

function scoreLabel(score: ScoreBoardEntry): string {
  if (score.kind === 'geo_flag') return 'Flag quiz'
  if (score.kind === 'geo_map') return 'Map quiz'
  return score.quiz_slug ? `CS · ${score.quiz_slug}` : 'CS quiz'
}

function formatDate(value: string): string {
  try {
    return new Intl.DateTimeFormat(undefined, { month: 'short', day: 'numeric' }).format(new Date(value))
  } catch {
    return value
  }
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [scoreRows, quizzes] = await Promise.all([
      fetchScores(undefined, 200),
      fetchQuizzes(),
      refresh(),
    ])
    scores.value = scoreRows
    quizCount.value = quizzes.length
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Could not load the hub'
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="mx-auto max-w-6xl">
    <header class="flex flex-wrap items-end justify-between gap-4">
      <div>
        <p class="eyebrow">{{ today }}</p>
        <h1 class="mt-3 font-display text-[2.1rem] leading-tight tracking-[-0.02em] sm:text-[2.6rem]">
          {{ greeting }}{{ isAuthenticated && user?.first_name ? `, ${user.first_name}` : '' }}.
        </h1>
        <p class="mt-2 max-w-xl text-sm leading-6 text-ink-soft">
          Read the archive, then test what stuck. {{ plural(total, 'entry', 'entries') }} across four sections.
        </p>
      </div>
      <div class="flex flex-wrap gap-2">
        <RouterLink to="/quiz" class="btn btn-primary">
          <BookOpen class="size-4" /> Start a quiz
        </RouterLink>
        <RouterLink to="/geo/flag" class="btn btn-outline">
          <MapPin class="size-4" /> Geography
        </RouterLink>
      </div>
    </header>

    <p v-if="error" class="mt-5 rounded-[10px] border border-danger/30 bg-danger/5 px-4 py-3 text-sm text-danger">
      {{ error }}
    </p>

    <section class="mt-10" aria-labelledby="library-heading">
      <div class="flex items-end justify-between gap-4">
        <h2 id="library-heading" class="section-title">Library</h2>
        <span class="eyebrow">{{ plural(total, 'entry', 'entries') }}</span>
      </div>

      <div class="mt-4 grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
        <RouterLink
          v-for="topic in TOPICS"
          :key="topic.key"
          :to="`/topic/${topic.key}`"
          class="panel group relative flex flex-col p-5 transition-colors duration-150 hover:border-line-strong"
          :style="{ '--accent': topic.accent }"
        >
          <span class="absolute inset-x-5 top-0 h-px" :style="{ background: 'var(--accent)' }" />
          <div class="flex items-center justify-between">
            <component
              :is="topic.icon"
              class="size-5"
              :style="{ color: 'var(--accent)' }"
              :stroke-width="1.6"
            />
            <ArrowUpRight class="size-4 text-ink-faint transition-colors group-hover:text-ink" />
          </div>
          <h3 class="mt-7 font-display text-xl tracking-[-0.01em]">{{ topic.label }}</h3>
          <p class="mt-1 line-clamp-2 text-[13px] leading-5 text-ink-soft">{{ topic.description }}</p>
          <p class="mt-5 flex items-baseline gap-1.5 border-t border-line pt-3">
            <span class="font-display text-2xl tnum">
              {{ topics.find((item) => item.key === topic.key)?.count ?? 0 }}
            </span>
            <span class="text-[11px] text-ink-faint">
              {{ (topics.find((item) => item.key === topic.key)?.count ?? 0) === 1 ? 'entry' : 'entries' }}
            </span>
          </p>
        </RouterLink>
      </div>
    </section>

    <section class="mt-10" aria-labelledby="quizzes-heading">
      <div class="flex items-end justify-between gap-4">
        <h2 id="quizzes-heading" class="section-title">Quizzes</h2>
        <RouterLink to="/quiz" class="text-xs text-ink-soft hover:text-ink">All quizzes →</RouterLink>
      </div>

      <div class="mt-4 grid gap-3 md:grid-cols-2">
        <RouterLink
          to="/quiz"
          class="panel group flex items-center gap-5 p-5 transition-colors duration-150 hover:border-line-strong sm:p-6"
        >
          <span class="grid size-12 shrink-0 place-items-center rounded-[10px] bg-quiz-cs/10 text-quiz-cs">
            <BookOpen class="size-6" :stroke-width="1.6" />
          </span>
          <span class="min-w-0 flex-1">
            <span class="block font-display text-xl tracking-[-0.01em]">Computer science</span>
            <span class="mt-1 block text-[13px] text-ink-soft">
              {{ quizCount || 'Several' }} quiz topics · multiple choice
            </span>
            <span class="mt-3 flex items-center gap-2 text-[11px] text-ink-faint">
              <Trophy class="size-3.5" />
              <template v-if="csBest">
                Best {{ csBest.correct }}/{{ csBest.total }} · {{ scorePercent(csBest.correct, csBest.total) }}%
              </template>
              <template v-else>No attempt yet</template>
            </span>
          </span>
          <ArrowRight class="size-4 shrink-0 text-ink-faint transition-transform duration-150 group-hover:translate-x-0.5 group-hover:text-ink" />
        </RouterLink>

        <RouterLink
          to="/geo/flag"
          class="panel group flex items-center gap-5 p-5 transition-colors duration-150 hover:border-line-strong sm:p-6"
        >
          <span class="grid size-12 shrink-0 place-items-center rounded-[10px] bg-quiz-geo/10 text-quiz-geo">
            <MapPin class="size-6" :stroke-width="1.6" />
          </span>
          <span class="min-w-0 flex-1">
            <span class="block font-display text-xl tracking-[-0.01em]">Geography</span>
            <span class="mt-1 block text-[13px] text-ink-soft">
              Flags and maps · 10 rounds per run
            </span>
            <span class="mt-3 flex items-center gap-2 text-[11px] text-ink-faint">
              <Trophy class="size-3.5" />
              <template v-if="geoBest">
                Best {{ geoBest.correct }}/{{ geoBest.total }} · {{ scorePercent(geoBest.correct, geoBest.total) }}%
              </template>
              <template v-else>No attempt yet</template>
            </span>
          </span>
          <ArrowRight class="size-4 shrink-0 text-ink-faint transition-transform duration-150 group-hover:translate-x-0.5 group-hover:text-ink" />
        </RouterLink>
      </div>
    </section>

    <section class="mt-10" aria-labelledby="recent-heading">
      <div class="flex items-end justify-between gap-4">
        <h2 id="recent-heading" class="section-title">Recent scores</h2>
        <RouterLink to="/scores" class="text-xs text-ink-soft hover:text-ink">Score board →</RouterLink>
      </div>

      <div class="panel mt-4 overflow-hidden">
        <div v-if="loading" class="divide-y divide-line">
          <div v-for="index in 4" :key="index" class="flex items-center gap-4 px-5 py-4">
            <div class="h-3.5 w-28 animate-pulse rounded bg-surface-2" />
            <div class="h-3.5 w-40 animate-pulse rounded bg-surface-2" />
          </div>
        </div>

        <ul v-else-if="recent.length" class="divide-y divide-line">
          <li v-for="score in recent" :key="score.id">
            <div class="flex flex-wrap items-center gap-x-4 gap-y-1 px-5 py-3.5">
              <RouterLink
                :to="`/profile/${score.username}`"
                class="min-w-[7rem] text-sm font-medium hover:text-brand"
              >
                {{ score.username }}
              </RouterLink>
              <span class="text-[13px] text-ink-soft">{{ scoreLabel(score) }}</span>
              <span class="ml-auto flex items-baseline gap-2">
                <span class="text-sm tnum">{{ score.correct }}/{{ score.total }}</span>
                <span class="font-display text-lg tnum text-ink">
                  {{ scorePercent(score.correct, score.total) }}%
                </span>
                <span class="w-14 text-right font-mono text-[10px] text-ink-faint">
                  {{ formatDate(score.created_at) }}
                </span>
              </span>
            </div>
          </li>
        </ul>

        <div v-else class="px-6 py-12 text-center">
          <Trophy class="mx-auto size-6 text-ink-faint" :stroke-width="1.5" />
          <p class="mt-3 font-display text-lg">No scores yet</p>
          <p class="mx-auto mt-1 max-w-sm text-[13px] leading-5 text-ink-soft">
            Play a quiz to put the first result on the board.
          </p>
          <RouterLink to="/quiz" class="btn btn-outline btn-sm mt-4">
            <Plus class="size-3.5" /> Play a quiz
          </RouterLink>
        </div>
      </div>
    </section>
  </div>
</template>
