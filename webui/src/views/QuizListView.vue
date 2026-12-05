<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Play, Settings } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { fetchQuizzes, type Quiz } from '@/api/client'
import { useAuth } from '@/composables/useAuth'

const router = useRouter()
const { isAuthenticated, isAdmin } = useAuth()
const quizzes = ref<Quiz[]>([])
const errorMessage = ref<string | null>(null)
const loading = ref(true)

onMounted(async () => {
  try {
    quizzes.value = await fetchQuizzes()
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
  <div class="mx-auto max-w-4xl space-y-6 px-4 py-8">
    <div class="flex flex-wrap items-end justify-between gap-3">
      <div>
        <p class="eyebrow">Computer science</p>
        <h1 class="mt-2 font-display text-3xl tracking-tight">CS quizzes</h1>
        <p class="mt-1 text-sm text-ink-soft">Pick a topic and submit answers for a scored attempt.</p>
      </div>
      <RouterLink v-if="isAdmin" to="/admin">
        <Button variant="outline" class="gap-1.5"><Settings :size="14" /> Management</Button>
      </RouterLink>
    </div>

    <p v-if="loading" class="text-sm text-ink-soft">Loading…</p>
    <p v-else-if="errorMessage" class="text-sm text-red-600">{{ errorMessage }}</p>

    <div v-else class="grid gap-4 sm:grid-cols-2">
      <Card v-for="quiz in quizzes" :key="quiz.id">
        <CardHeader>
          <CardTitle>{{ quiz.name }}</CardTitle>
          <CardDescription>
            <span v-if="quiz.category" class="mb-1 block text-xs font-medium uppercase tracking-wide text-brand">
              {{ quiz.category }}
            </span>
            {{ quiz.description }}
          </CardDescription>
        </CardHeader>
        <CardContent class="space-y-3">
          <div v-if="quiz.attachments?.length" class="flex flex-wrap gap-2 text-sm">
            <a v-for="(url, i) in quiz.attachments" :key="`${quiz.id}-att-${i}`" :href="url" target="_blank" rel="noreferrer" class="text-brand underline">
              Attachment {{ i + 1 }}
            </a>
          </div>
          <Button class="gap-1.5" @click="start(quiz)">
            <Play :size="14" aria-hidden="true" />
            {{ isAuthenticated ? 'Start quiz' : 'Log in to play' }}
          </Button>
        </CardContent>
      </Card>
    </div>
    <p v-if="!loading && !errorMessage && quizzes.length === 0" class="text-sm text-ink-soft">No quizzes yet.</p>
  </div>
</template>
