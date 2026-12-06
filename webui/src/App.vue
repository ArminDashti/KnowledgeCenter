<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import {
  BookOpen,
  CircleUserRound,
  Home,
  LogIn,
  LogOut,
  Map as MapIcon,
  MapPin,
  Server,
  Shield,
  Trophy,
} from 'lucide-vue-next'
import { useTopics } from '@/composables/useTopics'
import { useTheme } from '@/composables/useTheme'
import { useAuth } from '@/composables/useAuth'
import { countFor, TOPICS } from '@/lib/topics'
import { resolveAssetUrl } from '@/api/client'

const route = useRoute()
const router = useRouter()
const { topics } = useTopics()
const { icon: themeIcon, label: themeLabel, cycle: cycleTheme } = useTheme()
const { user, isAuthenticated, isAdmin, logout } = useAuth()

const totalEntries = computed(() => topics.value.reduce((sum, topic) => sum + topic.count, 0))
const avatarUrl = computed(() => resolveAssetUrl(user.value?.avatar_url))
const displayName = computed(() => user.value?.first_name || user.value?.username || 'Reader')
const initial = computed(() => displayName.value.charAt(0).toUpperCase())

const isScores = computed(() => route.path.startsWith('/scores'))
const isAccount = computed(
  () => route.path === '/account' || route.path.startsWith('/profile') || route.path.startsWith('/admin'),
)

function isTopic(key: string): boolean {
  return route.path === `/topic/${key}`
}

function onLogout() {
  logout()
  void router.push('/')
}
</script>

<template>
  <div class="min-h-dvh">
    <aside
      class="fixed inset-y-0 left-0 z-30 hidden w-[16.5rem] flex-col border-r border-line bg-surface lg:flex"
    >
      <div class="px-5 pb-4 pt-6">
        <RouterLink to="/" class="flex items-center gap-3" aria-label="Knowledge Center home">
          <span
            class="grid size-9 place-items-center rounded-[10px] bg-ink font-display text-base italic text-canvas"
          >
            K
          </span>
          <span class="leading-tight">
            <span class="block font-display text-[17px] tracking-[-0.01em]">Knowledge Center</span>
            <span class="eyebrow mt-0.5 block">A quiet archive</span>
          </span>
        </RouterLink>
      </div>

      <nav class="flex-1 overflow-y-auto px-3 pb-4" aria-label="Primary">
        <p class="eyebrow px-3 pb-2 pt-3">Library</p>
        <RouterLink
          to="/"
          class="nav-link"
          :class="{ 'is-active': route.path === '/' }"
          aria-current="page"
        >
          <Home class="size-4 shrink-0" :stroke-width="1.75" />
          Home
        </RouterLink>
        <RouterLink
          v-for="topic in TOPICS"
          :key="topic.key"
          :to="`/topic/${topic.key}`"
          class="nav-link"
          :class="{ 'is-active': isTopic(topic.key) }"
        >
          <component
            :is="topic.icon"
            class="size-4 shrink-0"
            :style="{ color: topic.accent }"
            :stroke-width="1.75"
          />
          {{ topic.label }}
          <span class="ml-auto font-mono text-[10px] text-ink-faint tnum">
            {{ countFor(topics, topic.key) }}
          </span>
        </RouterLink>

        <p class="eyebrow px-3 pb-2 pt-6">Quizzes</p>
        <RouterLink to="/quiz" class="nav-link" :class="{ 'is-active': route.path.startsWith('/quiz') }">
          <BookOpen class="size-4 shrink-0" :stroke-width="1.75" />
          CS quizzes
        </RouterLink>
        <RouterLink to="/geo/flag" class="nav-link" :class="{ 'is-active': route.path === '/geo/flag' }">
          <Trophy class="size-4 shrink-0" :stroke-width="1.75" />
          Flag quiz
        </RouterLink>
        <RouterLink to="/geo/map" class="nav-link" :class="{ 'is-active': route.path === '/geo/map' }">
          <MapPin class="size-4 shrink-0" :stroke-width="1.75" />
          Map quiz
        </RouterLink>

        <p class="eyebrow px-3 pb-2 pt-6">Scores</p>
        <RouterLink to="/scores" class="nav-link" :class="{ 'is-active': isScores }">
          <Trophy class="size-4 shrink-0" :stroke-width="1.75" />
          Score board
        </RouterLink>
        <RouterLink v-if="isAdmin" to="/admin" class="nav-link" :class="{ 'is-active': route.path.startsWith('/admin') }">
          <Shield class="size-4 shrink-0" :stroke-width="1.75" />
          Admin
        </RouterLink>

        <div class="mt-6 flex items-center justify-between rounded-[10px] border border-line px-3 py-2">
          <span class="flex items-center gap-2 text-[11px] text-ink-faint">
            <Server class="size-3.5" />
            {{ totalEntries }} entries
          </span>
          <button
            type="button"
            class="grid size-8 place-items-center rounded-[8px] text-ink-faint transition-colors hover:bg-surface-2 hover:text-ink"
            :title="`Theme: ${themeLabel}. Change theme`"
            :aria-label="`Theme: ${themeLabel}. Change theme`"
            @click="cycleTheme"
          >
            <component :is="themeIcon" class="size-4" />
          </button>
        </div>
      </nav>

      <div class="border-t border-line p-3">
        <template v-if="isAuthenticated && user">
          <RouterLink
            to="/account"
            class="flex items-center gap-3 rounded-[10px] px-2 py-2 transition-colors hover:bg-surface-2"
          >
            <img
              v-if="avatarUrl"
              :src="avatarUrl"
              alt=""
              class="size-9 rounded-full border border-line object-cover"
            />
            <span
              v-else
              class="grid size-9 place-items-center rounded-full bg-surface-2 font-display text-sm text-ink"
            >
              {{ initial }}
            </span>
            <span class="min-w-0 leading-tight">
              <span class="block truncate text-sm font-medium">{{ displayName }}</span>
              <span class="block truncate text-[11px] text-ink-faint">
                {{ user.username ? `@${user.username}` : user.email }}
              </span>
            </span>
          </RouterLink>
          <div class="mt-1 flex gap-1">
            <RouterLink v-if="user.username" :to="`/profile/${user.username}`" class="nav-link flex-1 !min-h-9 !py-1.5 text-xs">
              <CircleUserRound class="size-3.5" /> Profile
            </RouterLink>
            <button
              type="button"
              class="nav-link flex-1 !min-h-9 !justify-start !py-1.5 text-xs"
              @click="onLogout"
            >
              <LogOut class="size-3.5" /> Log out
            </button>
          </div>
        </template>
        <template v-else>
          <RouterLink to="/login" class="btn btn-outline btn-sm btn-block">
            <LogIn class="size-3.5" /> Log in
          </RouterLink>
          <RouterLink to="/signup" class="btn btn-ghost btn-sm btn-block mt-1">
            Create account
          </RouterLink>
        </template>
      </div>
    </aside>

    <header class="sticky top-0 z-30 border-b border-line bg-canvas lg:hidden">
      <div class="flex items-center justify-between px-5 py-3">
        <RouterLink to="/" class="flex items-center gap-2.5">
          <span
            class="grid size-8 place-items-center rounded-[9px] bg-ink font-display text-sm italic text-canvas"
          >
            K
          </span>
          <span class="font-display text-[15px]">Knowledge Center</span>
        </RouterLink>
        <button
          type="button"
          class="grid size-11 place-items-center rounded-[9px] text-ink-soft transition-colors hover:bg-surface-2 hover:text-ink"
          :title="`Theme: ${themeLabel}. Change theme`"
          :aria-label="`Theme: ${themeLabel}. Change theme`"
          @click="cycleTheme"
        >
          <component :is="themeIcon" class="size-4" />
        </button>
      </div>
    </header>

    <div class="lg:pl-[16.5rem]">
      <main class="w-full px-5 pb-28 pt-7 sm:px-8 lg:px-10 lg:pb-14 lg:pt-10">
        <RouterView />
      </main>
    </div>

    <nav
      class="fixed inset-x-0 bottom-0 z-40 border-t border-line bg-surface lg:hidden"
      aria-label="Primary"
      style="padding-bottom: env(safe-area-inset-bottom)"
    >
      <div class="grid grid-cols-5">
        <RouterLink to="/" class="tab" :class="{ 'tab-active': route.path === '/' }">
          <Home class="size-5" :stroke-width="1.75" />
          <span>Home</span>
        </RouterLink>
        <RouterLink to="/quiz" class="tab" :class="{ 'tab-active': route.path.startsWith('/quiz') }">
          <BookOpen class="size-5" :stroke-width="1.75" />
          <span>CS</span>
        </RouterLink>
        <RouterLink to="/geo/flag" class="tab" :class="{ 'tab-active': route.path.startsWith('/geo') }">
          <MapIcon class="size-5" :stroke-width="1.75" />
          <span>Geo</span>
        </RouterLink>
        <RouterLink to="/scores" class="tab" :class="{ 'tab-active': isScores }">
          <Trophy class="size-5" :stroke-width="1.75" />
          <span>Scores</span>
        </RouterLink>
        <RouterLink
          :to="isAuthenticated ? '/account' : '/login'"
          class="tab"
          :class="{ 'tab-active': isAccount }"
        >
          <CircleUserRound class="size-5" :stroke-width="1.75" />
          <span>{{ isAuthenticated ? 'Me' : 'Log in' }}</span>
        </RouterLink>
      </div>
    </nav>
  </div>
</template>

<style scoped>
.tab {
  display: flex;
  min-height: 56px;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 3px;
  color: var(--ink-faint);
  font-size: 10px;
  font-weight: 500;
  letter-spacing: 0.02em;
  transition: color 150ms ease-out;
}
.tab:hover {
  color: var(--ink);
}
.tab-active {
  color: var(--brand);
}
.tab-active :deep(svg) {
  stroke-width: 2.1;
}
</style>


