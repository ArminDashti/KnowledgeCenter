<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { ArrowLeft, Check, RotateCcw, Trophy, X } from 'lucide-vue-next'
import MapQuizMap from '@/components/MapQuizMap.vue'
import {
  fetchCountries,
  fetchCountriesGeoJSON,
  fetchCountryNeighbors,
  submitScore,
  type Country,
  type CountryGeoJSON,
} from '@/api/client'
import { scorePercent } from '@/lib/scoring'

const TOTAL_ROUNDS = 10

const countries = ref<Country[]>([])
const geojson = ref<CountryGeoJSON | null>(null)
const loading = ref(true)
const errorMessage = ref<string | null>(null)
const round = ref(0)
const correctCount = ref(0)
const target = ref<Country | null>(null)
const neighborIds = ref<number[]>([])
const choices = ref<Country[]>([])
const answered = ref(false)
const selectedId = ref<number | null>(null)
const finished = ref(false)
const saving = ref(false)

const percent = computed(() => scorePercent(correctCount.value, TOTAL_ROUNDS))
const progress = computed(() => (Math.min(round.value, TOTAL_ROUNDS) / TOTAL_ROUNDS) * 100)
const isCorrect = computed(() => answered.value && selectedId.value === target.value?.id)

function shuffle<T>(items: T[]): T[] {
  const copy = [...items]
  for (let i = copy.length - 1; i > 0; i -= 1) {
    const j = Math.floor(Math.random() * (i + 1))
    ;[copy[i], copy[j]] = [copy[j] as T, copy[i] as T]
  }
  return copy
}

async function pickRound() {
  const pool = countries.value
  if (pool.length < 4) {
    errorMessage.value = 'Not enough countries for a quiz'
    return
  }

  let attempts = 0
  while (attempts < 40) {
    attempts += 1
    const candidate = pool[Math.floor(Math.random() * pool.length)] as Country
    try {
      const neighbors = await fetchCountryNeighbors(candidate.id)
      if (neighbors.length === 0) continue
      const distractorPool = pool.filter((country) => country.id !== candidate.id)
      const distractors = shuffle(distractorPool).slice(0, 3)
      if (distractors.length < 3) continue

      target.value = candidate
      neighborIds.value = neighbors.map((neighbor) => neighbor.id)
      choices.value = shuffle([candidate, ...distractors])
      answered.value = false
      selectedId.value = null
      return
    } catch {
      /* try another candidate */
    }
  }
  errorMessage.value = 'Could not start a map quiz round'
}

async function load() {
  loading.value = true
  errorMessage.value = null
  try {
    const [list, geo] = await Promise.all([fetchCountries(), fetchCountriesGeoJSON()])
    countries.value = list
    geojson.value = geo
    round.value = 1
    correctCount.value = 0
    finished.value = false
    await pickRound()
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Failed to load map quiz'
  } finally {
    loading.value = false
  }
}

async function finishQuiz() {
  finished.value = true
  saving.value = true
  try {
    await submitScore({ quiz_type: 'map', correct: correctCount.value, total: TOTAL_ROUNDS })
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Could not save score'
  } finally {
    saving.value = false
  }
}

function onChoose(country: Country) {
  if (answered.value || !target.value) return
  answered.value = true
  selectedId.value = country.id
  if (country.id === target.value.id) correctCount.value += 1
}

async function nextRound() {
  if (round.value >= TOTAL_ROUNDS) {
    await finishQuiz()
    return
  }
  round.value += 1
  await pickRound()
}

function onKey(event: KeyboardEvent) {
  if (loading.value || finished.value || !target.value) return
  const index = ['1', '2', '3', '4'].indexOf(event.key)
  if (index >= 0 && !answered.value) {
    const choice = choices.value[index]
    if (choice) {
      event.preventDefault()
      onChoose(choice)
    }
    return
  }
  if (event.key === 'Enter' && answered.value) {
    event.preventDefault()
    void nextRound()
  }
}

onMounted(() => {
  window.addEventListener('keydown', onKey)
  void load()
})
onUnmounted(() => window.removeEventListener('keydown', onKey))
</script>

<template>
  <div class="mx-auto max-w-6xl">
    <div class="flex items-center justify-between gap-3 border-b border-line pb-4">
      <RouterLink to="/quiz" class="btn btn-ghost btn-sm">
        <ArrowLeft class="size-3.5" /> Quizzes
      </RouterLink>
      <span class="eyebrow">Geography · Map</span>
    </div>

    <p v-if="errorMessage" class="notice notice-danger mt-5" role="alert">
      {{ errorMessage }}
    </p>

    <div v-if="loading" class="panel mt-5 p-6">
      <div class="h-3 w-32 animate-pulse rounded-[2px] bg-surface-2" />
      <div class="mt-4 h-[42vh] min-h-[300px] animate-pulse rounded-[4px] bg-surface-2" />
    </div>

    <template v-else-if="finished">
      <section class="panel mx-auto mt-5 max-w-2xl overflow-hidden">
        <div class="grid gap-6 border-b border-line px-6 py-8 sm:grid-cols-[auto_minmax(0,1fr)] sm:items-end sm:px-10 sm:py-10">
          <div>
            <p class="eyebrow">Map quiz complete</p>
            <p class="mt-3 font-display text-[5rem] leading-[0.8] tnum tracking-[-0.03em]">
              {{ percent }}<span class="text-2xl text-ink-faint">%</span>
            </p>
          </div>
          <div class="sm:pb-1">
            <p class="font-display text-2xl tracking-[-0.01em]">
              {{ correctCount }} of {{ TOTAL_ROUNDS }} correct
            </p>
            <p class="mt-2 text-sm text-ink-soft">
              {{ saving ? 'Saving your score…' : 'Your score has been added to the board.' }}
            </p>
          </div>
        </div>
        <div class="px-6 py-5 sm:px-10">
          <div class="meter">
            <div class="meter-fill" :style="{ width: `${percent}%` }" />
          </div>
          <div class="mt-5 flex flex-wrap items-center gap-2">
            <button type="button" class="btn btn-primary" @click="load">
              <RotateCcw class="size-4" /> Play again
            </button>
            <RouterLink to="/scores" class="btn btn-outline">
              <Trophy class="size-4" /> Score board
            </RouterLink>
            <RouterLink to="/geo/flag" class="btn btn-ghost">Try the flag quiz</RouterLink>
          </div>
        </div>
      </section>
    </template>

    <template v-else-if="target">
      <div class="mt-5">
        <div class="flex items-center justify-between gap-3">
          <span class="font-mono text-[10px] uppercase tracking-[0.12em] text-ink-faint">
            Round {{ String(Math.min(round, TOTAL_ROUNDS)).padStart(2, '0') }} / {{ TOTAL_ROUNDS }}
          </span>
          <span class="font-mono text-[10px] uppercase tracking-[0.12em] text-ink-faint tnum">
            Score {{ correctCount }}
          </span>
        </div>
        <div
          class="meter mt-2"
          role="progressbar"
          :aria-valuenow="round"
          aria-valuemin="1"
          :aria-valuemax="TOTAL_ROUNDS"
        >
          <div class="meter-fill" :style="{ width: `${progress}%` }" />
        </div>
      </div>

      <div class="mt-5 grid gap-4 lg:grid-cols-[minmax(0,1fr)_350px]">
        <div class="h-[46vh] min-h-[320px] overflow-hidden rounded-[6px] border border-line lg:h-[62vh]">
          <MapQuizMap
            :geojson="geojson"
            :target-id="target.id"
            :neighbor-ids="neighborIds"
            :answered="answered"
            @error="(message) => (errorMessage = message)"
          />
        </div>

        <aside class="panel h-fit p-5 lg:sticky lg:top-6">
          <div class="flex items-start justify-between gap-3">
            <span class="eyebrow">Round {{ Math.min(round, TOTAL_ROUNDS) }}</span>
            <span class="font-mono text-[10px] uppercase tracking-[0.1em] text-ink-faint">
              {{ correctCount }} correct
            </span>
          </div>
          <h1 class="display-2 mt-3 !text-[1.5rem] leading-snug">Which country is highlighted?</h1>
          <p class="mt-1 text-[13px] text-ink-soft">Neighbours are labelled on the map.</p>

          <div class="mt-4 space-y-2" role="group" aria-label="Choose a country">
            <button
              v-for="(choice, index) in choices"
              :key="choice.id"
              type="button"
              class="option min-h-11 items-center !px-3.5 !py-2.5"
              :class="[
                answered && choice.id === target.id ? 'is-correct' : '',
                answered && choice.id === selectedId && choice.id !== target.id ? 'is-wrong' : '',
                answered && choice.id !== target.id && choice.id !== selectedId ? 'is-muted' : '',
              ]"
              :disabled="answered"
              @click="onChoose(choice)"
            >
              <span class="option-key">
                <Check v-if="answered && choice.id === target.id" class="size-3.5" />
                <X v-else-if="answered && choice.id === selectedId" class="size-3.5" />
                <template v-else>{{ index + 1 }}</template>
              </span>
              <span class="flex-1">{{ choice.name }}</span>
            </button>
          </div>

          <div
            v-if="answered"
            class="mt-4 rounded-[4px] border px-3.5 py-3"
            :class="isCorrect ? 'border-success/40 bg-success/5' : 'border-danger/40 bg-danger/5'"
          >
            <p class="flex items-center gap-2 text-sm" :class="isCorrect ? 'text-success' : 'text-danger'">
              <component :is="isCorrect ? Check : X" class="size-4 shrink-0" />
              <span>{{ isCorrect ? 'Correct.' : `It was ${target.name}.` }}</span>
            </p>
            <button type="button" class="btn btn-primary btn-sm btn-block mt-3" @click="nextRound">
              {{ round >= TOTAL_ROUNDS ? 'See result' : 'Next round' }}
            </button>
          </div>
          <p v-else class="mt-4 flex items-center justify-center gap-1.5 text-[11px] text-ink-faint">
            <span class="kbd">1</span>–<span class="kbd">4</span> ·
            <span class="kbd">Enter</span> for the next round
          </p>
        </aside>
      </div>
    </template>
  </div>
</template>
