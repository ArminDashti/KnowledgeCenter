<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { ArrowRight } from 'lucide-vue-next'
import { register } from '@/api/client'
import { useAuth } from '@/composables/useAuth'

const router = useRouter()
const { applySession } = useAuth()

const firstName = ref('')
const lastName = ref('')
const username = ref('')
const email = ref('')
const password = ref('')
const inviteCode = ref('')
const errorMessage = ref<string | null>(null)
const submitting = ref(false)

async function onSubmit() {
  errorMessage.value = null
  submitting.value = true
  try {
    const result = await register({
      first_name: firstName.value.trim(),
      last_name: lastName.value.trim(),
      username: username.value.trim() || undefined,
      email: email.value.trim(),
      password: password.value,
      invite_code: inviteCode.value.trim(),
    })
    applySession(result.token, result.user)
    await router.push('/account')
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Sign up failed'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div
    class="mx-auto grid max-w-5xl overflow-hidden rounded-[6px] border border-line bg-surface md:grid-cols-[minmax(0,0.9fr)_minmax(0,1.1fr)]"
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
        <span class="font-mono text-[10px] uppercase tracking-[0.18em] text-canvas/55">By invitation</span>
      </div>

      <div class="relative mt-16">
        <p class="font-mono text-[10px] uppercase tracking-[0.18em] text-canvas/55">New member</p>
        <h1 class="mt-4 font-display text-[2.5rem] leading-[1.03] tracking-[-0.02em] lg:text-[2.9rem]">
          Start your<br />reading log.
        </h1>
        <p class="mt-4 max-w-xs text-sm leading-6 text-canvas/70">
          An account keeps your quiz history in one place. An invite code is required to join this archive.
        </p>
      </div>

      <p class="relative mt-16 border-t border-canvas/15 pt-5 font-mono text-[10px] uppercase leading-5 tracking-[0.12em] text-canvas/55">
        Your email is only used to sign in and identify your account.
      </p>
    </div>

    <div class="p-6 sm:p-8 lg:p-10">
      <div class="md:hidden">
        <span
          class="grid size-9 place-items-center rounded-[3px] bg-ink font-display text-base italic text-canvas"
        >
          K
        </span>
      </div>

      <p class="eyebrow mt-6 md:mt-0">Create account</p>
      <h2 class="display-2 mt-2">Sign up</h2>
      <p class="mt-2 text-[13px] text-ink-soft">Names, email, password, and invite code.</p>

      <form class="mt-7 space-y-4" @submit.prevent="onSubmit">
        <div class="grid gap-3 sm:grid-cols-2">
          <div>
            <label for="signup-first" class="label">First name</label>
            <input id="signup-first" v-model="firstName" required autocomplete="given-name" class="field" />
          </div>
          <div>
            <label for="signup-last" class="label">Last name</label>
            <input id="signup-last" v-model="lastName" required autocomplete="family-name" class="field" />
          </div>
        </div>
        <div>
          <label for="signup-username" class="label">
            Username <span class="font-normal text-ink-faint">(optional)</span>
          </label>
          <input id="signup-username" v-model="username" autocomplete="username" class="field" />
        </div>
        <div>
          <label for="signup-email" class="label">Email</label>
          <input id="signup-email" v-model="email" type="email" required autocomplete="email" class="field" />
        </div>
        <div>
          <label for="signup-password" class="label">
            Password <span class="font-normal text-ink-faint">(min 8)</span>
          </label>
          <input
            id="signup-password"
            v-model="password"
            type="password"
            required
            minlength="8"
            autocomplete="new-password"
            class="field"
          />
        </div>
        <div>
          <label for="signup-invite" class="label">Invite code</label>
          <input id="signup-invite" v-model="inviteCode" required autocomplete="off" class="field font-mono" />
        </div>

        <p v-if="errorMessage" class="notice notice-danger" role="alert">
          {{ errorMessage }}
        </p>

        <button type="submit" class="btn btn-primary btn-block" :disabled="submitting">
          {{ submitting ? 'Creating…' : 'Create account' }}
          <ArrowRight v-if="!submitting" class="size-4" />
        </button>
      </form>

      <p class="mt-6 text-[13px] text-ink-soft">
        Already registered?
        <RouterLink to="/login" class="font-medium text-brand hover:underline">Log in</RouterLink>
      </p>
    </div>
  </div>
</template>
