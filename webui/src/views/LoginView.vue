<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowRight, LockKeyhole, UserRound } from 'lucide-vue-next'
import { login } from '@/api/client'
import { useAuth } from '@/composables/useAuth'

const router = useRouter()
const route = useRoute()
const { applySession } = useAuth()

const username = ref('')
const password = ref('')
const errorMessage = ref<string | null>(null)
const submitting = ref(false)

async function onSubmit() {
  errorMessage.value = null
  submitting.value = true
  try {
    const result = await login({ username: username.value.trim(), password: password.value })
    applySession(result.token, result.user)
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/'
    await router.push(redirect)
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Login failed'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="mx-auto grid max-w-4xl overflow-hidden rounded-[14px] border border-line bg-surface md:grid-cols-[0.9fr_1.1fr]">
    <div class="hidden flex-col justify-between border-r border-line bg-surface-2/50 p-8 md:flex">
      <div>
        <span class="grid size-10 place-items-center rounded-[10px] bg-ink font-display text-lg italic text-canvas">
          K
        </span>
        <h1 class="mt-8 font-display text-3xl leading-[1.1] tracking-[-0.02em]">
          Welcome back to<br /><em class="italic text-brand">the archive.</em>
        </h1>
        <p class="mt-4 max-w-xs text-sm leading-6 text-ink-soft">
          Read what you saved, then prove it with a quiz. One account keeps your scores together.
        </p>
      </div>
      <ul class="space-y-2 text-[13px] text-ink-soft">
        <li class="flex items-center gap-2"><span class="size-1.5 rounded-full bg-brand" /> Four library sections</li>
        <li class="flex items-center gap-2"><span class="size-1.5 rounded-full bg-quiz-cs" /> CS quiz topics</li>
        <li class="flex items-center gap-2"><span class="size-1.5 rounded-full bg-quiz-geo" /> Flag and map rounds</li>
      </ul>
    </div>

    <div class="p-6 sm:p-8">
      <div class="md:hidden">
        <span class="grid size-9 place-items-center rounded-[9px] bg-ink font-display text-base italic text-canvas">
          K
        </span>
      </div>
      <p class="eyebrow mt-5 md:mt-0">Sign in</p>
      <h2 class="mt-2 font-display text-2xl tracking-[-0.01em]">Log in</h2>
      <p class="mt-1 text-[13px] text-ink-soft">Use your username and password.</p>

      <form class="mt-6 space-y-4" @submit.prevent="onSubmit">
        <div>
          <label for="login-username" class="label">Username</label>
          <div class="relative">
            <UserRound class="pointer-events-none absolute left-3.5 top-1/2 size-4 -translate-y-1/2 text-ink-faint" />
            <input
              id="login-username"
              v-model="username"
              type="text"
              required
              autocomplete="username"
              class="field pl-10"
              placeholder="Your username"
            />
          </div>
        </div>
        <div>
          <label for="login-password" class="label">Password</label>
          <div class="relative">
            <LockKeyhole class="pointer-events-none absolute left-3.5 top-1/2 size-4 -translate-y-1/2 text-ink-faint" />
            <input
              id="login-password"
              v-model="password"
              type="password"
              required
              autocomplete="current-password"
              class="field pl-10"
              placeholder="Your password"
            />
          </div>
        </div>

        <p
          v-if="errorMessage"
          class="rounded-[10px] border border-danger/30 bg-danger/5 px-3.5 py-2.5 text-sm text-danger"
          role="alert"
        >
          {{ errorMessage }}
        </p>

        <button type="submit" class="btn btn-primary btn-block" :disabled="submitting">
          {{ submitting ? 'Signing in…' : 'Log in' }}
          <ArrowRight v-if="!submitting" class="size-4" />
        </button>
      </form>

      <p class="mt-5 text-[13px] text-ink-soft">
        No account?
        <RouterLink to="/signup" class="font-medium text-brand hover:underline">Create one</RouterLink>
      </p>
    </div>
  </div>
</template>
