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
  <div class="mx-auto max-w-2xl">
    <RouterLink to="/admin" class="text-xs text-ink-soft hover:text-ink">
      <span class="flex items-center gap-1"><ArrowLeft class="size-3.5" /> Management</span>
    </RouterLink>

    <header class="mt-4">
      <p class="eyebrow">Admin</p>
      <h1 class="mt-3 font-display text-[2.1rem] leading-tight tracking-[-0.02em]">Add quiz</h1>
      <p class="mt-2 text-sm leading-6 text-ink-soft">
        Create a quiz topic. You can add questions on the next screen.
      </p>
    </header>

    <form class="panel mt-6 p-5 sm:p-6" @submit.prevent="onSubmit">
      <div class="space-y-4">
        <div class="grid gap-4 sm:grid-cols-[1.4fr_1fr]">
          <div>
            <label for="quiz-name" class="label">Title</label>
            <input id="quiz-name" v-model="name" required class="field" placeholder="e.g. C#" />
          </div>
          <div>
            <label for="quiz-category" class="label">Category</label>
            <input id="quiz-category" v-model="category" class="field" placeholder="Language" />
          </div>
        </div>
        <div>
          <label for="quiz-slug" class="label">Slug <span class="text-ink-faint">(optional)</span></label>
          <input id="quiz-slug" v-model="slug" class="field font-mono text-[13px]" placeholder="auto from title" />
        </div>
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
          <label for="quiz-attachments" class="label">Attachments <span class="text-ink-faint">(one URL per line)</span></label>
          <textarea
            id="quiz-attachments"
            v-model="attachments"
            rows="3"
            class="field h-auto py-2.5 font-mono text-[12px]"
            placeholder="https://example.com/file.pdf"
          />
        </div>

        <p
          v-if="errorMessage"
          class="rounded-[10px] border border-danger/30 bg-danger/5 px-3.5 py-2.5 text-sm text-danger"
          role="alert"
        >
          {{ errorMessage }}
        </p>

        <div class="flex items-center justify-end gap-2 border-t border-line pt-4">
          <RouterLink to="/admin" class="btn btn-outline btn-sm">Cancel</RouterLink>
          <button type="submit" class="btn btn-primary btn-sm" :disabled="submitting">
            <Plus class="size-3.5" />
            {{ submitting ? 'Creating…' : 'Create quiz' }}
          </button>
        </div>
      </div>
    </form>
  </div>
</template>
