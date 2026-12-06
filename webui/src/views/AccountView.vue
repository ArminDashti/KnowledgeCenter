<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  AlertTriangle,
  Check,
  ImageUp,
  Moon,
  ShieldCheck,
  Sun,
} from 'lucide-vue-next'
import { AlertDialog } from '@/components/ui/alert-dialog'
import {
  changePassword,
  deleteAccount,
  resolveAssetUrl,
  updateAccount,
  uploadAvatar,
} from '@/api/client'
import { useAuth } from '@/composables/useAuth'
import { useTheme } from '@/composables/useTheme'

const router = useRouter()
const { user, setUser, logout, isAdmin } = useAuth()
const { label: themeLabel, cycle: cycleTheme, mode: themeMode } = useTheme()

const firstName = ref('')
const lastName = ref('')
const username = ref('')
const currentPassword = ref('')
const newPassword = ref('')
const message = ref<string | null>(null)
const errorMessage = ref<string | null>(null)
const saving = ref(false)
const deleting = ref(false)
const deleteOpen = ref(false)

const avatarUrl = computed(() => resolveAssetUrl(user.value?.avatar_url))
const displayName = computed(() => user.value?.first_name || user.value?.username || 'Reader')
const initial = computed(() => displayName.value.charAt(0).toUpperCase())
const themeIcon = computed(() => (themeMode.value === 'dark' ? Moon : themeMode.value === 'light' ? Sun : Moon))

onMounted(() => {
  if (!user.value) return
  firstName.value = user.value.first_name
  lastName.value = user.value.last_name
  username.value = user.value.username ?? ''
})

function clearNotices() {
  message.value = null
  errorMessage.value = null
}

async function saveProfile() {
  clearNotices()
  saving.value = true
  try {
    const updated = await updateAccount({
      first_name: firstName.value.trim(),
      last_name: lastName.value.trim(),
      username: username.value.trim(),
    })
    setUser(updated)
    message.value = 'Profile saved.'
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Save failed'
  } finally {
    saving.value = false
  }
}

async function onAvatarChange(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  clearNotices()
  try {
    const updated = await uploadAvatar(file)
    setUser(updated)
    message.value = 'Avatar updated.'
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Avatar upload failed'
  } finally {
    input.value = ''
  }
}

async function onChangePassword() {
  clearNotices()
  try {
    await changePassword({
      current_password: currentPassword.value,
      new_password: newPassword.value,
    })
    currentPassword.value = ''
    newPassword.value = ''
    message.value = 'Password changed.'
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Password change failed'
  }
}

async function onDeleteAccount() {
  deleting.value = true
  clearNotices()
  try {
    await deleteAccount()
    logout()
    await router.push('/')
  } catch (err) {
    errorMessage.value = err instanceof Error ? err.message : 'Delete failed'
  } finally {
    deleting.value = false
    deleteOpen.value = false
  }
}
</script>

<template>
  <div class="mx-auto max-w-4xl">
    <header>
      <p class="eyebrow">Account</p>
      <h1 class="mt-3 font-display text-[2.1rem] leading-tight tracking-[-0.02em]">Your account</h1>
      <p class="mt-2 text-sm leading-6 text-ink-soft">Update your profile, avatar, password, and appearance.</p>
    </header>

    <transition name="fade">
      <div v-if="message || errorMessage" class="mt-5 space-y-2">
        <p
          v-if="message"
          class="flex items-center gap-2 rounded-[10px] border border-success/30 bg-success/5 px-4 py-2.5 text-sm text-success"
          role="status"
        >
          <Check class="size-4 shrink-0" /> {{ message }}
        </p>
        <p
          v-if="errorMessage"
          class="flex items-center gap-2 rounded-[10px] border border-danger/30 bg-danger/5 px-4 py-2.5 text-sm text-danger"
          role="alert"
        >
          <AlertTriangle class="size-4 shrink-0" /> {{ errorMessage }}
        </p>
      </div>
    </transition>

    <div class="mt-6 grid gap-4 lg:grid-cols-[1.15fr_0.85fr]">
      <section class="panel p-5 sm:p-6">
        <div class="flex items-center gap-3 border-b border-line pb-5">
          <img
            v-if="avatarUrl"
            :src="avatarUrl"
            alt=""
            class="size-14 rounded-full border border-line object-cover"
          />
          <span v-else class="grid size-14 place-items-center rounded-full bg-surface-2 font-display text-xl">
            {{ initial }}
          </span>
          <div class="min-w-0 flex-1">
            <p class="truncate font-display text-lg leading-tight">{{ displayName }}</p>
            <p class="truncate text-xs text-ink-faint">{{ user?.email }}</p>
            <span v-if="isAdmin" class="chip mt-1.5 !text-brand !border-brand/30 !bg-brand/10">
              <ShieldCheck class="size-3" /> Admin
            </span>
          </div>
          <label class="btn btn-outline btn-sm cursor-pointer">
            <ImageUp class="size-3.5" /> Avatar
            <input type="file" accept="image/*" class="sr-only" @change="onAvatarChange" />
          </label>
        </div>

        <form class="mt-5 space-y-4" @submit.prevent="saveProfile">
          <div class="grid gap-4 sm:grid-cols-2">
            <div>
              <label for="account-first" class="label">First name</label>
              <input id="account-first" v-model="firstName" autocomplete="given-name" class="field" />
            </div>
            <div>
              <label for="account-last" class="label">Last name</label>
              <input id="account-last" v-model="lastName" autocomplete="family-name" class="field" />
            </div>
          </div>
          <div>
            <label for="account-username" class="label">Username</label>
            <input id="account-username" v-model="username" autocomplete="username" class="field" />
            <p class="mt-1.5 text-[11px] text-ink-faint">Shown on scores and your public profile.</p>
          </div>
          <button type="submit" class="btn btn-primary" :disabled="saving">
            {{ saving ? 'Saving…' : 'Save profile' }}
          </button>
        </form>
      </section>

      <div class="space-y-4">
        <section class="panel p-5 sm:p-6">
          <h2 class="font-display text-lg tracking-[-0.01em]">Password</h2>
          <form class="mt-4 space-y-3" @submit.prevent="onChangePassword">
            <div>
              <label for="account-current" class="label">Current password</label>
              <input
                id="account-current"
                v-model="currentPassword"
                type="password"
                required
                autocomplete="current-password"
                class="field"
              />
            </div>
            <div>
              <label for="account-new" class="label">New password</label>
              <input
                id="account-new"
                v-model="newPassword"
                type="password"
                required
                minlength="8"
                autocomplete="new-password"
                class="field"
              />
            </div>
            <button type="submit" class="btn btn-outline btn-block">Update password</button>
          </form>
        </section>

        <section class="panel flex items-center gap-3 p-5">
          <span class="grid size-9 place-items-center rounded-[9px] bg-surface-2 text-ink-soft">
            <component :is="themeIcon" class="size-4" />
          </span>
          <div class="flex-1">
            <p class="text-sm font-medium">Appearance</p>
            <p class="text-[11px] text-ink-faint">Theme: {{ themeLabel }}</p>
          </div>
          <button type="button" class="btn btn-outline btn-sm" @click="cycleTheme">Change</button>
        </section>

        <section class="panel border-danger/30 p-5">
          <h2 class="flex items-center gap-2 font-display text-lg tracking-[-0.01em]">
            <AlertTriangle class="size-4 text-danger" /> Danger zone
          </h2>
          <p class="mt-1 text-[12px] leading-5 text-ink-soft">
            Deleting your account also removes your scores. This cannot be undone.
          </p>
          <button type="button" class="btn btn-danger btn-sm mt-3" @click="deleteOpen = true">
            Delete account
          </button>
        </section>
      </div>
    </div>

    <AlertDialog v-model:open="deleteOpen" @confirm="onDeleteAccount">
      <template #title>Delete your account?</template>
      <template #description>
        Your profile, scores, and avatar will be removed permanently. This cannot be undone.
        <span v-if="deleting" class="mt-2 block text-ink-faint">Deleting…</span>
      </template>
    </AlertDialog>
  </div>
</template>
