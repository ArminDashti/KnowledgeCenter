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
  <div class="mx-auto grid max-w-4xl overflow-hidden rounded-[14px] border border-line bg-surface md:grid-cols-[0.9fr_1.1fr]">
    <div class="hidden flex-col justify-between border-r border-line bg-surface-2/50 p-8 md:flex">
      <div>
        <span class="grid size-10 place-items-center rounded-[10px] bg-ink font-display text-lg italic text-canvas">
          K
        </span>
        <h1 class="mt-8 font-display text-3xl leading-[1.1] tracking-[-0.02em]">
          Start your<br /><em class="italic text-brand">reading log.</em>
        </h1>
        <p class="mt-4 max-w-xs text-sm leading-6 text-ink-soft">
          An account keeps your quiz history in one place. An invite code is required to join this archive.
        </p>
      </div>
      <p class="text-[12px] leading-5 text-ink-faint">
        Your email is only used to sign in and identify your account.
      </p>
    </div>

    <div class="p-6 sm:p-8">
      <div class="md:hidden">
        <span class="grid size-9 place-items-center rounded-[9px] bg-ink font-display text-base italic text-canvas">
          K
        </span>
      </div>
      <p class="eyebrow mt-5 md:mt-0">Create account</p>
      <h2 class="mt-2 font-display text-2xl tracking-[-0.01em]">Sign up</h2>
      <p class="mt-1 text-[13px] text-ink-soft">Names, email, password, and invite code.</p>

      <form class="mt-6 space-y-4" @submit.prevent="onSubmit">
        <div class="grid grid-cols-2 gap-3">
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
          <label for="signup-username" class="label">Username <span class="text-ink-faint">(optional)</span></label>
          <input id="signup-username" v-model="username" autocomplete="username" class="field" />
        </div>
        <div>
          <label for="signup-email" class="label">Email</label>
          <input id="signup-email" v-model="email" type="email" required autocomplete="email" class="field" />
        </div>
        <div>
          <label for="signup-password" class="label">Password <span class="text-ink-faint">(min 8)</span></label>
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
          <input id="signup-invite" v-model="inviteCode" required autocomplete="off" class="field" />
        </div>

        <p
          v-if="errorMessage"
          class="rounded-[10px] border border-danger/30 bg-danger/5 px-3.5 py-2.5 text-sm text-danger"
          role="alert"
        >
          {{ errorMessage }}
        </p>

        <button type="submit" class="btn btn-primary btn-block" :disabled="submitting">
          {{ submitting ? 'Creating…' : 'Create account' }}
          <ArrowRight v-if="!submitting" class="size-4" />
        </button>
      </form>

      <p class="mt-5 text-[13px] text-ink-soft">
        Already registered?
        <RouterLink to="/login" class="font-medium text-brand hover:underline">Log in</RouterLink>
      </p>
    </div>
  </div>
</template>
