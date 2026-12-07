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
import { countFor, TOPICS } from '@/lib/topics'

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
    <header
      class="grid gap-8 border-b border-line pb-9 lg:grid-cols-[minmax(0,1.4fr)_minmax(0,0.6fr)] lg:items-end lg:gap-12 lg:pb-12"
    >
      <div>
        <p class="eyebrow">{{ today }}</p>
        <h1 class="display-1 mt-4">
          {{ greeting }}{{ isAuthenticated && user?.first_name ? `, ${user.first_name}` : '' }}.
        </h1>
        <p class="lede mt-5">
          Read the archive, then test what stuck.
          {{ plural(total, 'entry', 'entries') }} across four sections.
        </p>
        <div class="mt-7 flex flex-wrap gap-2">
          <RouterLink to="/quiz" class="btn btn-primary">
            <BookOpen class="size-4" /> Start a quiz
          </RouterLink>
          <RouterLink to="/geo/flag" class="btn btn-outline">
            <MapPin class="size-4" /> Geography
          </RouterLink>
        </div>
      </div>

      <dl class="grid grid-cols-3 border-y border-line py-4 lg:border-b-0 lg:py-5">
        <div class="pr-4">
          <dt class="eyebrow">Entries</dt>
          <dd class="mt-2 font-display text-3xl leading-none tnum">{{ total }}</dd>
        </div>
        <div class="border-l border-line px-4">
          <dt class="eyebrow">Quizzes</dt>
          <dd class="mt-2 font-display text-3xl leading-none tnum">{{ quizCount || '—' }}</dd>
        </div>
        <div class="border-l border-line pl-4">
          <dt class="eyebrow">Sections</dt>
          <dd class="mt-2 font-display text-3xl leading-none tnum">04</dd>
        </div>
      </dl>
    </header>

    <p v-if="error" class="notice notice-danger mt-6" role="alert">
      {{ error }}
    </p>

    <section class="mt-12" aria-labelledby="library-heading">
      <div class="flex items-baseline justify-between gap-4 border-b border-line pb-3">
        <h2 id="library-heading" class="display-2">Library</h2>
        <span class="eyebrow">{{ plural(total, 'entry', 'entries') }}</span>
      </div>

      <div
        class="mt-5 grid gap-px overflow-hidden rounded-[6px] border border-line bg-line sm:grid-cols-2 xl:grid-cols-4"
      >
        <RouterLink
          v-for="topic in TOPICS"
          :key="topic.key"
          :to="`/topic/${topic.key}`"
          class="group relative flex min-h-[12rem] flex-col bg-surface p-5 transition-colors duration-150 hover:bg-surface-2/40 sm:min-h-[15.5rem]"
          :style="{ '--accent': topic.accent }"
        >
          <span class="absolute inset-x-0 top-0 h-[3px]" :style="{ background: 'var(--accent)' }" />
          <div class="flex items-start justify-between">
            <span class="font-display text-3xl italic leading-none tnum" :style="{ color: 'var(--accent)' }">
              {{ topic.index }}
            </span>
            <ArrowUpRight
              class="size-4 text-ink-faint transition-colors duration-150 group-hover:text-ink"
            />
          </div>

          <div class="mt-auto pt-10">
            <h3 class="display-3">{{ topic.label }}</h3>
            <p class="mt-1.5 line-clamp-2 text-[13px] leading-5 text-ink-soft">{{ topic.description }}</p>
            <p class="mt-4 flex items-baseline gap-2 border-t border-line pt-3">
              <span class="font-display text-2xl leading-none tnum">{{ countFor(topics, topic.key) }}</span>
              <span class="text-[11px] text-ink-faint">
                {{ countFor(topics, topic.key) === 1 ? 'entry' : 'entries' }}
              </span>
            </p>
          </div>
        </RouterLink>
      </div>
    </section>

    <section class="mt-12" aria-labelledby="quizzes-heading">
      <div class="flex items-baseline justify-between gap-4 border-b border-line pb-3">
        <h2 id="quizzes-heading" class="display-2">Practice</h2>
        <RouterLink to="/quiz" class="text-xs text-ink-soft hover:text-brand">All quizzes →</RouterLink>
      </div>

      <div class="mt-5 grid gap-4 md:grid-cols-2">
        <RouterLink
          to="/quiz"
          class="group flex flex-col border border-line bg-surface p-6 transition-colors duration-150 hover:border-line-strong"
        >
          <div class="flex items-start justify-between">
            <span class="grid size-10 place-items-center rounded-[3px] border border-line text-quiz-cs">
              <BookOpen class="size-5" :stroke-width="1.6" />
            </span>
            <span class="index-num">01 / CS</span>
          </div>
          <h3 class="display-2 mt-7">Computer science</h3>
          <p class="mt-2 text-sm leading-6 text-ink-soft">
            {{ quizCount || 'Several' }} quiz topics · multiple choice
          </p>
          <div class="mt-7 flex items-center justify-between gap-3 border-t border-line pt-4">
            <span class="flex items-center gap-2 text-[11px] text-ink-faint">
              <Trophy class="size-3.5" />
              <template v-if="csBest">
                Best {{ csBest.correct }}/{{ csBest.total }} · {{ scorePercent(csBest.correct, csBest.total) }}%
              </template>
              <template v-else>No attempt yet</template>
            </span>
            <ArrowRight
              class="size-4 shrink-0 text-ink-faint transition-transform duration-150 group-hover:translate-x-0.5 group-hover:text-ink"
            />
          </div>
        </RouterLink>

        <RouterLink
          to="/geo/flag"
          class="group flex flex-col border border-line bg-surface p-6 transition-colors duration-150 hover:border-line-strong"
        >
          <div class="flex items-start justify-between">
            <span class="grid size-10 place-items-center rounded-[3px] border border-line text-quiz-geo">
              <MapPin class="size-5" :stroke-width="1.6" />
            </span>
            <span class="index-num">02 / GEO</span>
          </div>
          <h3 class="display-2 mt-7">Geography</h3>
          <p class="mt-2 text-sm leading-6 text-ink-soft">Flags and maps · 10 rounds per run</p>
          <div class="mt-7 flex items-center justify-between gap-3 border-t border-line pt-4">
            <span class="flex items-center gap-2 text-[11px] text-ink-faint">
              <Trophy class="size-3.5" />
              <template v-if="geoBest">
                Best {{ geoBest.correct }}/{{ geoBest.total }} · {{ scorePercent(geoBest.correct, geoBest.total) }}%
              </template>
              <template v-else>No attempt yet</template>
            </span>
            <ArrowRight
              class="size-4 shrink-0 text-ink-faint transition-transform duration-150 group-hover:translate-x-0.5 group-hover:text-ink"
            />
          </div>
        </RouterLink>
      </div>
    </section>

    <section class="mt-12" aria-labelledby="recent-heading">
      <div class="flex items-baseline justify-between gap-4 border-b border-line pb-3">
        <h2 id="recent-heading" class="display-2">Recent scores</h2>
        <RouterLink to="/scores" class="text-xs text-ink-soft hover:text-brand">Score board →</RouterLink>
      </div>

      <div class="mt-5 border border-line bg-surface">
        <div v-if="loading" class="divide-y divide-line">
          <div v-for="index in 4" :key="index" class="flex items-center gap-4 px-4 py-4 sm:px-5">
            <div class="h-3 w-12 animate-pulse rounded-[2px] bg-surface-2" />
            <div class="h-3.5 w-28 animate-pulse rounded-[2px] bg-surface-2" />
            <div class="ml-auto h-4 w-24 animate-pulse rounded-[2px] bg-surface-2" />
          </div>
        </div>

        <ol v-else-if="recent.length" class="divide-y divide-line">
          <li v-for="score in recent" :key="score.id">
            <div class="flex flex-wrap items-baseline gap-x-4 gap-y-1 px-4 py-3.5 sm:px-5">
              <span class="w-12 shrink-0 font-mono text-[10px] uppercase tracking-[0.08em] text-ink-faint">
                {{ formatDate(score.created_at) }}
              </span>
              <RouterLink
                :to="`/profile/${score.username}`"
                class="text-sm font-medium hover:text-brand"
              >
                {{ score.username }}
              </RouterLink>
              <span class="text-[13px] text-ink-soft">{{ scoreLabel(score) }}</span>
              <span class="ml-auto flex items-baseline gap-3">
                <span class="font-mono text-[11px] text-ink-faint tnum">
                  {{ score.correct }}/{{ score.total }}
                </span>
                <span class="font-display text-lg leading-none tnum">
                  {{ scorePercent(score.correct, score.total) }}%
                </span>
              </span>
            </div>
          </li>
        </ol>

        <div v-else class="px-6 py-14 text-center">
          <Trophy class="mx-auto size-6 text-ink-faint" :stroke-width="1.5" />
          <p class="mt-3 font-display text-xl">No scores yet</p>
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
