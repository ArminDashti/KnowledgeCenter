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
const activeKind = ref('cs')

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

const activeTable = computed(() => tables.value.find((table) => table.key === activeKind.value) ?? tables.value[0]!)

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
    <header class="flex flex-wrap items-end justify-between gap-4 border-b border-line pb-7">
      <div class="flex items-start gap-4">
        <span class="hidden font-display text-[2.75rem] italic leading-none text-brand sm:block">02</span>
        <div>
          <p class="eyebrow">Records · Leaderboard</p>
          <h1 class="display-1 mt-2">Score board</h1>
          <p class="lede mt-3">
            One row per reader, ranked by a fair score that accounts for how many questions they answered.
          </p>
        </div>
      </div>
      <RouterLink to="/quiz" class="btn btn-outline btn-sm">
        <BookOpen class="size-3.5" /> Play a quiz
      </RouterLink>
    </header>

    <p v-if="errorMessage" class="notice notice-danger mt-5" role="alert">
      {{ errorMessage }}
    </p>

    <div v-if="loading" class="panel mt-7 space-y-3 p-5">
      <div class="h-8 w-64 animate-pulse rounded-[2px] bg-surface-2" />
      <div v-for="row in 5" :key="row" class="h-11 animate-pulse rounded-[2px] bg-surface-2" />
    </div>

    <template v-else>
      <div class="mt-7 flex flex-wrap items-center justify-between gap-3">
        <div class="seg" role="tablist" aria-label="Score category">
          <button
            v-for="table in tables"
            :key="table.key"
            type="button"
            role="tab"
            class="seg-item"
            :class="{ 'is-active': activeKind === table.key }"
            :aria-selected="activeKind === table.key"
            @click="activeKind = table.key"
          >
            <component :is="table.icon" class="size-3.5" :stroke-width="1.7" />
            {{ table.title }}
            <span class="font-mono text-[10px] opacity-70 tnum">{{ table.rows.length }}</span>
          </button>
        </div>
        <p class="font-mono text-[10px] uppercase tracking-[0.1em] text-ink-faint">
          Fair rank · Wilson bound
        </p>
      </div>

      <section class="mt-4 border border-line bg-surface" role="tabpanel">
        <header class="flex flex-wrap items-start gap-3 border-b border-line px-5 py-4">
          <span
            class="grid size-9 shrink-0 place-items-center rounded-[3px] border border-line"
            :style="{ color: activeTable.accent }"
          >
            <component :is="activeTable.icon" class="size-4" :stroke-width="1.7" />
          </span>
          <span class="min-w-0">
            <h2 class="font-display text-lg leading-tight tracking-[-0.01em]">{{ activeTable.title }}</h2>
            <p class="mt-0.5 text-[11px] leading-4 text-ink-faint">{{ activeTable.description }}</p>
          </span>
          <span class="ml-auto font-mono text-[10px] uppercase tracking-[0.1em] text-ink-faint tnum">
            {{ activeTable.rows.length }} ranked
          </span>
        </header>

        <div v-if="!activeTable.rows.length" class="px-5 py-14 text-center">
          <Trophy class="mx-auto size-5 text-ink-faint" :stroke-width="1.5" />
          <p class="mt-2 text-sm text-ink-soft">{{ activeTable.empty }}</p>
          <RouterLink to="/quiz" class="btn btn-outline btn-sm mt-4">
            <BookOpen class="size-3.5" /> Play a quiz
          </RouterLink>
        </div>

        <template v-else>
          <div class="hidden sm:block">
            <table class="w-full border-collapse text-left text-sm">
              <thead>
                <tr class="table-head">
                  <th class="w-16 px-5 py-2.5 font-medium">Rank</th>
                  <th class="px-2 py-2.5 font-medium">Reader</th>
                  <th class="px-2 py-2.5 text-right font-medium">Q</th>
                  <th class="px-2 py-2.5 text-right font-medium">Right</th>
                  <th class="px-2 py-2.5 text-right font-medium">Wrong</th>
                  <th class="px-5 py-2.5 text-right font-medium">Accuracy</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="row in activeTable.rows"
                  :key="row.username"
                  class="table-row"
                  :class="row.rank === 1 ? 'bg-brand/[0.035]' : ''"
                >
                  <td class="px-5 py-3">
                    <span
                      class="font-display text-lg leading-none tnum"
                      :class="row.rank <= 3 ? 'text-ink' : 'text-ink-faint'"
                    >
                      {{ String(row.rank).padStart(2, '0') }}
                    </span>
                  </td>
                  <td class="px-2 py-3">
                    <RouterLink class="font-medium hover:text-brand" :to="`/profile/${row.username}`">
                      {{ row.username }}
                    </RouterLink>
                  </td>
                  <td class="px-2 py-3 text-right tnum text-ink-soft">{{ row.answered }}</td>
                  <td class="px-2 py-3 text-right tnum">{{ row.correct }}</td>
                  <td class="px-2 py-3 text-right tnum text-ink-faint">{{ row.wrong }}</td>
                  <td class="px-5 py-3">
                    <div class="flex items-center justify-end gap-3">
                      <div class="meter hidden w-24 md:block" aria-hidden="true">
                        <div class="meter-fill" :style="{ width: `${row.score}%` }" />
                      </div>
                      <span class="w-11 text-right font-display text-base tnum">{{ row.score }}%</span>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <ul class="divide-y divide-line sm:hidden">
            <li v-for="row in activeTable.rows" :key="row.username" class="flex items-center gap-3 px-4 py-3">
              <span
                class="w-6 font-display text-base tnum"
                :class="row.rank <= 3 ? 'text-ink' : 'text-ink-faint'"
              >
                {{ String(row.rank).padStart(2, '0') }}
              </span>
              <RouterLink class="min-w-0 flex-1 truncate text-sm font-medium" :to="`/profile/${row.username}`">
                {{ row.username }}
              </RouterLink>
              <span class="font-mono text-[11px] text-ink-faint tnum">{{ row.correct }}/{{ row.answered }}</span>
              <span class="font-display text-base tnum">{{ row.score }}%</span>
            </li>
          </ul>
        </template>
      </section>

      <p class="mt-4 max-w-2xl text-[11px] leading-5 text-ink-faint">
        A reader's score pools every attempt in this category. The ranking uses the lower bound of a
        95% confidence interval, so a single lucky run does not outrank a sustained record.
      </p>
    </template>
  </div>
</template>
