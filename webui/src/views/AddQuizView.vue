<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { ArrowLeft, Plus } from 'lucide-vue-next'
import { adminCreateQuiz } from '@/api/client'

const router = useRouter()
const name = ref('')
const slug = ref('')
const category = ref('')
const description = ref('')
const attachments = ref('')
const errorMessage = ref<string | null>(null)
const submitting = ref(false)

function parseAttachments(raw: string): string[] {
  return raw.split(/\r?\n|,/).map((value) => value.trim()).filter(Boolean)
}

async function onSubmit() {
  errorMessage.value = null
  submitting.value = true
  try {
    const quiz = await adminCreateQuiz({
      name: name.value.trim(),
      slug: slug.value.trim() || undefined,
      category: category.value.trim(),
      description: description.value.trim(),
      attachments: parseAttachments(attachments.value),
    })
    await router.push(`/admin/quiz/${quiz.slug}/questions`)
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Create failed'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="mx-auto max-w-3xl">
    <RouterLink to="/admin" class="text-xs text-ink-soft hover:text-brand">
      <span class="flex items-center gap-1"><ArrowLeft class="size-3.5" /> Management</span>
    </RouterLink>

    <header class="mt-4 border-b border-line pb-7">
      <p class="eyebrow">Admin · New quiz</p>
      <h1 class="display-1 mt-2">Add quiz</h1>
      <p class="lede mt-3">Create a quiz topic. You can add questions on the next screen.</p>
    </header>

    <form class="mt-6" @submit.prevent="onSubmit">
      <section class="panel p-5 sm:p-6">
        <div class="flex items-center gap-3 border-b border-line pb-3">
          <span class="index-num">01</span>
          <h2 class="display-3 !text-[1.15rem]">Identity</h2>
        </div>
        <div class="mt-4 grid gap-4 sm:grid-cols-[1.4fr_1fr]">
          <div>
            <label for="quiz-name" class="label">Title</label>
            <input id="quiz-name" v-model="name" required class="field" placeholder="e.g. C#" />
          </div>
          <div>
            <label for="quiz-category" class="label">Category</label>
            <input id="quiz-category" v-model="category" class="field" placeholder="Language" />
          </div>
        </div>
        <div class="mt-4">
          <label for="quiz-slug" class="label">
            Slug <span class="font-normal text-ink-faint">(optional)</span>
          </label>
          <input id="quiz-slug" v-model="slug" class="field font-mono text-[13px]" placeholder="auto from title" />
        </div>
      </section>

      <section class="panel mt-4 p-5 sm:p-6">
        <div class="flex items-center gap-3 border-b border-line pb-3">
          <span class="index-num">02</span>
          <h2 class="display-3 !text-[1.15rem]">Content</h2>
        </div>
        <div class="mt-4 space-y-4">
          <div>
            <label for="quiz-description" class="label">Description</label>
            <textarea
              id="quiz-description"
              v-model="description"
              rows="3"
              class="field h-auto py-2.5"
              placeholder="What this quiz covers"
            />
          </div>
          <div>
            <label for="quiz-attachments" class="label">
              Attachments <span class="font-normal text-ink-faint">(one URL per line)</span>
            </label>
            <textarea
              id="quiz-attachments"
              v-model="attachments"
              rows="3"
              class="field h-auto py-2.5 font-mono text-[12px]"
              placeholder="https://example.com/file.pdf"
            />
          </div>
        </div>
      </section>

      <p v-if="errorMessage" class="notice notice-danger mt-4" role="alert">
        {{ errorMessage }}
      </p>

      <div class="mt-5 flex items-center justify-end gap-2">
        <RouterLink to="/admin" class="btn btn-outline btn-sm">Cancel</RouterLink>
        <button type="submit" class="btn btn-primary btn-sm" :disabled="submitting">
          <Plus class="size-3.5" />
          {{ submitting ? 'Creating…' : 'Create quiz' }}
        </button>
      </div>
    </form>
  </div>
</template>
