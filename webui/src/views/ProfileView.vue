<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { BookOpen, Trophy } from 'lucide-vue-next'
import { fetchProfile, resolveAssetUrl, type PublicProfile, type Score } from '@/api/client'
import { scorePercent } from '@/lib/scoring'

const route = useRoute()
const profile = ref<PublicProfile | null>(null)
const errorMessage = ref<string | null>(null)
const loading = ref(true)

const username = computed(() => {
  const param = route.params.username
  return typeof param === 'string' ? param : ''
})
const avatarUrl = computed(() => resolveAssetUrl(profile.value?.avatar_url))
const initial = computed(() => (profile.value?.username || '?').charAt(0).toUpperCase())
const fullName = computed(() => {
  const first = profile.value?.first_name ?? ''
  const last = profile.value?.last_name ?? ''
  return `${first} ${last}`.trim()
})

const scoreRows = computed(() => {
  const scores = profile.value?.scores ?? []
  return [...scores].sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime())
})

const totalCorrect = computed(() => scoreRows.value.reduce((sum, score) => sum + score.correct, 0))
const totalAnswered = computed(() => scoreRows.value.reduce((sum, score) => sum + score.total, 0))
const overallPercent = computed(() => scorePercent(totalCorrect.value, totalAnswered.value))

function scoreLabel(score: Score): string {
  if (score.kind === 'geo_flag') return 'Flag quiz'
  if (score.kind === 'geo_map') return 'Map quiz'
  return score.quiz_slug ? `CS · ${score.quiz_slug}` : 'CS quiz'
}

function kindStyle(score: Score): string {
  if (score.kind === 'geo_flag' || score.kind === 'geo_map') {
    return 'text-quiz-geo border-quiz-geo/30 bg-quiz-geo/10'
  }
  return 'text-quiz-cs border-quiz-cs/30 bg-quiz-cs/10'
}

function formatDateTime(value: string): string {
  try {
    return new Intl.DateTimeFormat(undefined, {
      month: 'short',
      day: 'numeric',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    }).format(new Date(value))
  } catch {
    return value
  }
}

async function load() {
  errorMessage.value = null
  loading.value = true
  profile.value = null
  if (!username.value) {
    errorMessage.value = 'No username in this profile URL.'
    loading.value = false
    return
  }
  try {
    profile.value = await fetchProfile(username.value)
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Failed to load profile'
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(() => route.fullPath, load)
</script>

<template>
  <div class="mx-auto max-w-4xl">
    <RouterLink to="/scores" class="text-xs text-ink-soft hover:text-ink">← Score board</RouterLink>

    <div v-if="loading" class="panel mt-4 flex items-center gap-4 p-6">
      <div class="size-16 animate-pulse rounded-full bg-surface-2" />
      <div class="space-y-2">
        <div class="h-6 w-40 animate-pulse rounded bg-surface-2" />
        <div class="h-3 w-24 animate-pulse rounded bg-surface-2" />
      </div>
    </div>

    <p
      v-else-if="errorMessage"
      class="mt-4 rounded-[10px] border border-danger/30 bg-danger/5 px-4 py-3 text-sm text-danger"
    >
      {{ errorMessage }}
    </p>

    <template v-else-if="profile">
      <header class="panel mt-4 flex flex-wrap items-center gap-5 p-5 sm:p-6">
        <img
          v-if="avatarUrl"
          :src="avatarUrl"
          alt=""
          class="size-16 rounded-full border border-line object-cover"
        />
        <span v-else class="grid size-16 place-items-center rounded-full bg-surface-2 font-display text-2xl">
          {{ initial }}
        </span>
        <div class="min-w-0 flex-1">
          <p class="eyebrow">Reader</p>
          <h1 class="mt-1 font-display text-2xl leading-tight tracking-[-0.01em]">@{{ profile.username }}</h1>
          <p v-if="fullName" class="text-[13px] text-ink-soft">{{ fullName }}</p>
        </div>
        <div class="flex gap-6 border-l-0 border-line sm:border-l sm:pl-6">
          <div>
            <p class="eyebrow">Attempts</p>
            <p class="mt-1 font-display text-2xl tnum">{{ scoreRows.length }}</p>
          </div>
          <div>
            <p class="eyebrow">Accuracy</p>
            <p class="mt-1 font-display text-2xl tnum">{{ overallPercent }}%</p>
          </div>
        </div>
      </header>

      <section class="panel mt-4 overflow-hidden">
        <header class="flex items-center justify-between gap-3 border-b border-line px-5 py-3.5">
          <h2 class="font-display text-lg tracking-[-0.01em]">Recent scores</h2>
          <span class="eyebrow">{{ scoreRows.length }} total</span>
        </header>

        <div v-if="!scoreRows.length" class="px-6 py-12 text-center">
          <Trophy class="mx-auto size-5 text-ink-faint" :stroke-width="1.5" />
          <p class="mt-2 text-sm text-ink-soft">No scores yet.</p>
          <RouterLink to="/quiz" class="btn btn-outline btn-sm mt-4">
            <BookOpen class="size-3.5" /> Play a quiz
          </RouterLink>
        </div>

        <template v-else>
          <div class="hidden sm:block">
            <table class="w-full border-collapse text-left text-sm">
              <thead>
                <tr class="table-head">
                  <th class="px-5 py-2.5 font-medium">Quiz</th>
                  <th class="px-3 py-2.5 font-medium">Result</th>
                  <th class="px-3 py-2.5 text-right font-medium">Score</th>
                  <th class="px-5 py-2.5 text-right font-medium">Date</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="score in scoreRows" :key="score.id" class="table-row">
                  <td class="px-5 py-3">
                    <span class="chip" :class="kindStyle(score)">{{ scoreLabel(score) }}</span>
                  </td>
                  <td class="px-3 py-3 text-ink-soft tnum">{{ score.correct }} / {{ score.total }}</td>
                  <td class="px-3 py-3 text-right font-display text-base tnum">
                    {{ scorePercent(score.correct, score.total) }}%
                  </td>
                  <td class="whitespace-nowrap px-5 py-3 text-right text-[11px] text-ink-faint">
                    {{ formatDateTime(score.created_at) }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <ul class="divide-y divide-line sm:hidden">
            <li v-for="score in scoreRows" :key="score.id" class="px-4 py-3">
              <div class="flex items-center justify-between gap-3">
                <span class="chip" :class="kindStyle(score)">{{ scoreLabel(score) }}</span>
                <span class="font-display text-lg tnum">{{ scorePercent(score.correct, score.total) }}%</span>
              </div>
              <div class="mt-1 flex items-center justify-between text-[11px] text-ink-faint">
                <span class="tnum">{{ score.correct }} / {{ score.total }}</span>
                <span>{{ formatDateTime(score.created_at) }}</span>
              </div>
            </li>
          </ul>
        </template>
      </section>
    </template>
  </div>
</template>
