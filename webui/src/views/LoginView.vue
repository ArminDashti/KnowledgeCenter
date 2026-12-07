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
  <div
    class="mx-auto grid max-w-5xl overflow-hidden rounded-[6px] border border-line bg-surface md:grid-cols-[minmax(0,0.95fr)_minmax(0,1.05fr)]"
  >
    <div class="relative hidden flex-col justify-between overflow-hidden bg-ink p-8 text-canvas md:flex lg:p-10">
      <span
        aria-hidden="true"
        class="pointer-events-none absolute -bottom-16 -right-6 font-display text-[16rem] italic leading-none text-canvas/[0.06]"
      >
        K
      </span>

      <div class="relative flex items-center justify-between">
        <span
          class="grid size-10 place-items-center rounded-[3px] border border-canvas/30 font-display text-lg italic"
        >
          K
        </span>
        <span class="font-mono text-[10px] uppercase tracking-[0.18em] text-canvas/55">Est. archive</span>
      </div>

      <div class="relative mt-16">
        <p class="font-mono text-[10px] uppercase tracking-[0.18em] text-canvas/55">Member access</p>
        <h1 class="mt-4 font-display text-[2.5rem] leading-[1.03] tracking-[-0.02em] lg:text-[2.9rem]">
          Welcome back to<br />the archive.
        </h1>
        <p class="mt-4 max-w-xs text-sm leading-6 text-canvas/70">
          Read what you saved, then prove it with a quiz. One account keeps your scores together.
        </p>
      </div>

      <ol class="relative mt-16 space-y-2.5 border-t border-canvas/15 pt-5 font-mono text-[10px] uppercase tracking-[0.12em] text-canvas/60">
        <li class="flex gap-3"><span class="text-canvas/40">01</span> Four library sections</li>
        <li class="flex gap-3"><span class="text-canvas/40">02</span> CS quiz topics</li>
        <li class="flex gap-3"><span class="text-canvas/40">03</span> Flag and map rounds</li>
      </ol>
    </div>

    <div class="p-6 sm:p-8 lg:p-10">
      <div class="md:hidden">
        <span
          class="grid size-9 place-items-center rounded-[3px] bg-ink font-display text-base italic text-canvas"
        >
          K
        </span>
      </div>

      <p class="eyebrow mt-6 md:mt-0">Sign in</p>
      <h2 class="display-2 mt-2">Log in</h2>
      <p class="mt-2 text-[13px] text-ink-soft">Use your username and password.</p>

      <form class="mt-7 space-y-4" @submit.prevent="onSubmit">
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

        <p v-if="errorMessage" class="notice notice-danger" role="alert">
          {{ errorMessage }}
        </p>

        <button type="submit" class="btn btn-primary btn-block" :disabled="submitting">
          {{ submitting ? 'Signing in…' : 'Log in' }}
          <ArrowRight v-if="!submitting" class="size-4" />
        </button>
      </form>

      <div class="mt-7 flex items-center gap-3">
        <span class="h-px flex-1 bg-line" />
        <span class="font-mono text-[10px] uppercase tracking-[0.12em] text-ink-faint">or</span>
        <span class="h-px flex-1 bg-line" />
      </div>

      <p class="mt-4 text-[13px] text-ink-soft">
        No account yet?
        <RouterLink to="/signup" class="font-medium text-brand hover:underline">Create one</RouterLink>
      </p>
    </div>
  </div>
</template>
