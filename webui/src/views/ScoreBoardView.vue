<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { BookOpen, Flag, MapPin, Trophy } from 'lucide-vue-next'
import { fetchScores, type ScoreBoardEntry } from '@/api/client'
import { aggregateScoresByUser, compareByWilsonRank, scorePercent, wrongCount } from '@/lib/scoring'

type RankedRow = {
  username: string
  rank: number
  answered: number
  correct: number
  wrong: number
  score: number
}

function toRankedRows(entries: ScoreBoardEntry[]): RankedRow[] {
  const aggregated = aggregateScoresByUser(entries)
  const sorted = [...aggregated].sort(compareByWilsonRank)
  return sorted.map((entry, index) => ({
    username: entry.username,
    rank: index + 1,
    answered: entry.total,
    correct: entry.correct,
    wrong: wrongCount(entry.correct, entry.total),
    score: scorePercent(entry.correct, entry.total),
  }))
}

const entries = ref<ScoreBoardEntry[]>([])
const loading = ref(true)
const errorMessage = ref<string | null>(null)

const tables = computed(() => {
  const cs = entries.value.filter((entry) => entry.kind === 'cs')
  const flag = entries.value.filter((entry) => entry.kind === 'geo_flag')
  const map = entries.value.filter((entry) => entry.kind === 'geo_map')
  return [
    {
      key: 'cs',
      title: 'CS quizzes',
      description: 'Aggregated computer science attempts per reader.',
      icon: BookOpen,
      accent: 'var(--quiz-cs)',
      rows: toRankedRows(cs),
      empty: 'No CS scores yet — play a quiz to start the table.',
    },
    {
      key: 'flag',
      title: 'Flag quiz',
      description: 'Aggregated flag quiz totals per reader.',
      icon: Flag,
      accent: 'var(--quiz-geo)',
      rows: toRankedRows(flag),
      empty: 'No flag quiz scores yet.',
    },
    {
      key: 'map',
      title: 'Map quiz',
      description: 'Aggregated map quiz totals per reader.',
      icon: MapPin,
      accent: 'var(--quiz-geo)',
      rows: toRankedRows(map),
      empty: 'No map quiz scores yet.',
    },
  ]
})

async function load() {
  loading.value = true
  errorMessage.value = null
  try {
    entries.value = await fetchScores(undefined, 100)
  } catch (err) {
    entries.value = []
    errorMessage.value = err instanceof Error ? err.message : 'Could not load scores'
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
        <p class="eyebrow">Scores</p>
        <h1 class="mt-3 font-display text-[2.1rem] leading-tight tracking-[-0.02em]">Score board</h1>
        <p class="mt-2 max-w-xl text-sm leading-6 text-ink-soft">
          One row per reader, ranked by a fair score that accounts for how many questions they answered.
        </p>
      </div>
      <RouterLink to="/quiz" class="btn btn-outline btn-sm">
        <BookOpen class="size-3.5" /> Play a quiz
      </RouterLink>
    </header>

    <p
      v-if="errorMessage"
      class="mt-5 rounded-[10px] border border-danger/30 bg-danger/5 px-4 py-3 text-sm text-danger"
    >
      {{ errorMessage }}
    </p>

    <div v-if="loading" class="mt-8 grid gap-4 xl:grid-cols-2">
      <div v-for="index in 2" :key="index" class="panel space-y-3 p-5">
        <div class="h-4 w-28 animate-pulse rounded bg-surface-2" />
        <div v-for="row in 4" :key="row" class="h-9 animate-pulse rounded bg-surface-2" />
      </div>
    </div>

    <div v-else class="mt-8 grid gap-4 xl:grid-cols-2">
      <section v-for="table in tables" :key="table.key" class="panel overflow-hidden">
        <header class="flex items-start gap-3 border-b border-line px-5 py-4">
          <span
            class="grid size-9 shrink-0 place-items-center rounded-[9px]"
            :style="{ color: table.accent, background: `color-mix(in oklab, ${table.accent} 10%, transparent)` }"
          >
            <component :is="table.icon" class="size-4" :stroke-width="1.7" />
          </span>
          <span class="min-w-0">
            <h2 class="font-display text-lg leading-tight tracking-[-0.01em]">{{ table.title }}</h2>
            <p class="mt-0.5 text-[11px] leading-4 text-ink-faint">{{ table.description }}</p>
          </span>
        </header>

        <div v-if="!table.rows.length" class="px-5 py-10 text-center">
          <Trophy class="mx-auto size-5 text-ink-faint" :stroke-width="1.5" />
          <p class="mt-2 text-sm text-ink-soft">{{ table.empty }}</p>
        </div>

        <template v-else>
          <div class="hidden sm:block">
            <table class="w-full border-collapse text-left text-sm">
              <thead>
                <tr class="table-head">
                  <th class="px-4 py-2.5 font-medium">Rank</th>
                  <th class="px-2 py-2.5 font-medium">Reader</th>
                  <th class="px-2 py-2.5 text-right font-medium">Q</th>
                  <th class="px-2 py-2.5 text-right font-medium">Right</th>
                  <th class="px-2 py-2.5 text-right font-medium">Wrong</th>
                  <th class="px-4 py-2.5 text-right font-medium">Score</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="row in table.rows" :key="row.username" class="table-row">
                  <td class="px-4 py-2.5">
                    <span
                      class="inline-grid min-w-6 place-items-center rounded-[6px] px-1.5 py-0.5 font-mono text-[11px] tnum"
                      :class="row.rank === 1 ? 'bg-brand/10 text-brand' : 'text-ink-faint'"
                    >
                      {{ row.rank }}
                    </span>
                  </td>
                  <td class="px-2 py-2.5">
                    <RouterLink class="font-medium hover:text-brand" :to="`/profile/${row.username}`">
                      {{ row.username }}
                    </RouterLink>
                  </td>
                  <td class="px-2 py-2.5 text-right tnum text-ink-soft">{{ row.answered }}</td>
                  <td class="px-2 py-2.5 text-right tnum">{{ row.correct }}</td>
                  <td class="px-2 py-2.5 text-right tnum text-ink-faint">{{ row.wrong }}</td>
                  <td class="px-4 py-2.5 text-right font-display text-base tnum">{{ row.score }}%</td>
                </tr>
              </tbody>
            </table>
          </div>

          <ul class="divide-y divide-line sm:hidden">
            <li v-for="row in table.rows" :key="row.username" class="flex items-center gap-3 px-4 py-3">
              <span class="w-5 text-center font-mono text-[11px] tnum text-ink-faint">{{ row.rank }}</span>
              <RouterLink class="min-w-0 flex-1 truncate text-sm font-medium" :to="`/profile/${row.username}`">
                {{ row.username }}
              </RouterLink>
              <span class="text-[11px] tnum text-ink-faint">{{ row.correct }}/{{ row.answered }}</span>
              <span class="font-display text-base tnum">{{ row.score }}%</span>
            </li>
          </ul>
        </template>
      </section>
    </div>
  </div>
</template>
