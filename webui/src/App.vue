<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import {
  ArrowUpRight,
  BookOpen,
  CircleUserRound,
  Home,
  LogIn,
  LogOut,
  MapPin,
  Menu,
  Shield,
  Trophy,
  X,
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

const menuOpen = ref(false)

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
  menuOpen.value = false
  void router.push('/')
}

watch(
  () => route.fullPath,
  () => {
    menuOpen.value = false
  },
)

watch(menuOpen, (open) => {
  document.body.style.overflow = open ? 'hidden' : ''
})

function onKey(event: KeyboardEvent) {
  if (event.key === 'Escape') menuOpen.value = false
}

if (typeof window !== 'undefined') {
  window.addEventListener('keydown', onKey)
}
</script>

<template>
  <div class="min-h-dvh">
    <!-- Desktop contents rail -->
    <aside
      class="fixed inset-y-0 left-0 z-30 hidden w-[16.25rem] flex-col border-r border-line bg-surface lg:flex"
    >
      <div class="border-b border-line px-4 py-5">
        <RouterLink to="/" class="flex items-center gap-3" aria-label="Knowledge Center home">
          <span
            class="grid size-9 shrink-0 place-items-center rounded-[3px] bg-ink font-display text-lg italic leading-none text-canvas"
          >
            K
          </span>
          <span class="leading-tight">
            <span class="block font-display text-[17px] tracking-[-0.01em]">Knowledge Center</span>
            <span class="eyebrow mt-1 block">Field notes &amp; quizzes</span>
          </span>
        </RouterLink>
      </div>

      <nav class="flex-1 overflow-y-auto px-2 py-4" aria-label="Primary">
        <RouterLink
          to="/"
          class="nav-link"
          :class="{ 'is-active': route.path === '/' }"
          aria-current="page"
        >
          <Home class="size-4 shrink-0" :stroke-width="1.8" />
          Overview
        </RouterLink>

        <p class="eyebrow px-3 pb-2 pt-6">Sections</p>
        <RouterLink
          v-for="topic in TOPICS"
          :key="topic.key"
          :to="`/topic/${topic.key}`"
          class="nav-link"
          :class="{ 'is-active': isTopic(topic.key) }"
        >
          <span class="w-5 shrink-0 font-mono text-[10px] tnum" :style="{ color: topic.accent }">
            {{ topic.index }}
          </span>
          <span class="flex-1 truncate">{{ topic.label }}</span>
          <span class="font-mono text-[10px] text-ink-faint tnum">{{ countFor(topics, topic.key) }}</span>
        </RouterLink>

        <p class="eyebrow px-3 pb-2 pt-6">Practice</p>
        <RouterLink
          to="/quiz"
          class="nav-link"
          :class="{ 'is-active': route.path.startsWith('/quiz') }"
        >
          <BookOpen class="size-4 shrink-0" :stroke-width="1.8" />
          <span class="flex-1">CS quizzes</span>
        </RouterLink>
        <RouterLink
          to="/geo/flag"
          class="nav-link"
          :class="{ 'is-active': route.path === '/geo/flag' }"
        >
          <Trophy class="size-4 shrink-0" :stroke-width="1.8" />
          <span class="flex-1">Flag quiz</span>
        </RouterLink>
        <RouterLink
          to="/geo/map"
          class="nav-link"
          :class="{ 'is-active': route.path === '/geo/map' }"
        >
          <MapPin class="size-4 shrink-0" :stroke-width="1.8" />
          <span class="flex-1">Map quiz</span>
        </RouterLink>

        <p class="eyebrow px-3 pb-2 pt-6">Records</p>
        <RouterLink to="/scores" class="nav-link" :class="{ 'is-active': isScores }">
          <Trophy class="size-4 shrink-0" :stroke-width="1.8" />
          <span class="flex-1">Score board</span>
        </RouterLink>
        <RouterLink
          v-if="isAdmin"
          to="/admin"
          class="nav-link"
          :class="{ 'is-active': route.path.startsWith('/admin') }"
        >
          <Shield class="size-4 shrink-0" :stroke-width="1.8" />
          <span class="flex-1">Admin</span>
        </RouterLink>
      </nav>

      <div class="border-t border-line p-3">
        <template v-if="isAuthenticated && user">
          <RouterLink
            to="/account"
            class="flex items-center gap-3 rounded-[4px] px-2 py-2 transition-colors hover:bg-surface-2"
          >
            <img
              v-if="avatarUrl"
              :src="avatarUrl"
              alt=""
              class="size-9 rounded-[3px] border border-line object-cover"
            />
            <span
              v-else
              class="grid size-9 place-items-center rounded-[3px] bg-ink font-display text-sm text-canvas"
            >
              {{ initial }}
            </span>
            <span class="min-w-0 leading-tight">
              <span class="block truncate text-sm font-medium">{{ displayName }}</span>
              <span class="block truncate font-mono text-[10px] text-ink-faint">
                {{ user.username ? `@${user.username}` : user.email }}
              </span>
            </span>
          </RouterLink>
          <div class="mt-1 flex gap-1">
            <RouterLink
              v-if="user.username"
              :to="`/profile/${user.username}`"
              class="nav-link flex-1 !min-h-9 !py-1.5 text-xs"
            >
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
          <RouterLink to="/login" class="btn btn-primary btn-sm btn-block">
            <LogIn class="size-3.5" /> Log in
          </RouterLink>
          <RouterLink to="/signup" class="btn btn-ghost btn-sm btn-block mt-1">
            Create account
          </RouterLink>
        </template>

        <div class="mt-3 flex items-center justify-between border-t border-line pt-2.5">
          <span class="font-mono text-[10px] uppercase tracking-[0.1em] text-ink-faint tnum">
            {{ totalEntries }} entries
          </span>
          <button
            type="button"
            class="inline-flex h-8 items-center gap-1.5 rounded-[3px] px-2 text-[10px] uppercase tracking-[0.1em] text-ink-faint transition-colors hover:bg-surface-2 hover:text-ink"
            :title="`Theme: ${themeLabel}. Change theme`"
            :aria-label="`Theme: ${themeLabel}. Change theme`"
            @click="cycleTheme"
          >
            <component :is="themeIcon" class="size-3.5" />
            {{ themeLabel }}
          </button>
        </div>
      </div>
    </aside>

    <!-- Mobile header -->
    <header class="sticky top-0 z-30 border-b border-line bg-canvas/95 backdrop-blur lg:hidden">
      <div class="flex items-center justify-between px-4 py-3">
        <RouterLink to="/" class="flex items-center gap-2.5">
          <span
            class="grid size-8 place-items-center rounded-[3px] bg-ink font-display text-sm italic text-canvas"
          >
            K
          </span>
          <span class="font-display text-[15px] tracking-[-0.01em]">Knowledge Center</span>
        </RouterLink>
        <div class="flex items-center gap-1">
          <button
            type="button"
            class="grid size-11 place-items-center rounded-[4px] text-ink-soft transition-colors hover:bg-surface-2 hover:text-ink"
            :title="`Theme: ${themeLabel}. Change theme`"
            :aria-label="`Theme: ${themeLabel}. Change theme`"
            @click="cycleTheme"
          >
            <component :is="themeIcon" class="size-4" />
          </button>
          <button
            type="button"
            class="grid size-11 place-items-center rounded-[4px] text-ink-soft transition-colors hover:bg-surface-2 hover:text-ink"
            aria-label="Open menu"
            :aria-expanded="menuOpen"
            @click="menuOpen = true"
          >
            <Menu class="size-5" />
          </button>
        </div>
      </div>
    </header>

    <div class="lg:pl-[16.25rem]">
      <main class="mx-auto w-full max-w-6xl px-4 pb-28 pt-7 sm:px-7 lg:px-10 lg:pb-16 lg:pt-12">
        <RouterView />
      </main>
    </div>

    <!-- Mobile menu -->
    <Transition name="drawer">
      <div v-if="menuOpen" class="fixed inset-0 z-50 lg:hidden">
        <button
          type="button"
          class="absolute inset-0 bg-ink/40"
          aria-label="Close menu"
          @click="menuOpen = false"
        />
        <aside
          class="drawer-panel absolute inset-y-0 right-0 flex w-[min(21rem,88vw)] flex-col border-l border-line bg-surface shadow-[0_24px_60px_-30px_rgba(0,0,0,0.55)]"
          role="dialog"
          aria-label="Menu"
        >
          <div class="flex items-center justify-between border-b border-line px-4 py-3">
            <span class="eyebrow">Contents</span>
            <button
              type="button"
              class="grid size-10 place-items-center rounded-[4px] text-ink-soft hover:bg-surface-2 hover:text-ink"
              aria-label="Close menu"
              @click="menuOpen = false"
            >
              <X class="size-4" />
            </button>
          </div>

          <nav class="flex-1 overflow-y-auto px-2 py-3" aria-label="Mobile primary">
            <RouterLink to="/" class="nav-link" :class="{ 'is-active': route.path === '/' }">
              <Home class="size-4" :stroke-width="1.8" /> Overview
            </RouterLink>

            <p class="eyebrow px-3 pb-2 pt-5">Sections</p>
            <RouterLink
              v-for="topic in TOPICS"
              :key="topic.key"
              :to="`/topic/${topic.key}`"
              class="nav-link"
              :class="{ 'is-active': isTopic(topic.key) }"
            >
              <span class="w-5 font-mono text-[10px] tnum" :style="{ color: topic.accent }">
                {{ topic.index }}
              </span>
              <span class="flex-1">{{ topic.label }}</span>
              <span class="font-mono text-[10px] text-ink-faint tnum">{{ countFor(topics, topic.key) }}</span>
            </RouterLink>

            <p class="eyebrow px-3 pb-2 pt-5">Practice</p>
            <RouterLink to="/quiz" class="nav-link" :class="{ 'is-active': route.path.startsWith('/quiz') }">
              <BookOpen class="size-4" :stroke-width="1.8" /> CS quizzes
            </RouterLink>
            <RouterLink to="/geo/flag" class="nav-link" :class="{ 'is-active': route.path === '/geo/flag' }">
              <Trophy class="size-4" :stroke-width="1.8" /> Flag quiz
            </RouterLink>
            <RouterLink to="/geo/map" class="nav-link" :class="{ 'is-active': route.path === '/geo/map' }">
              <MapPin class="size-4" :stroke-width="1.8" /> Map quiz
            </RouterLink>

            <p class="eyebrow px-3 pb-2 pt-5">Records</p>
            <RouterLink to="/scores" class="nav-link" :class="{ 'is-active': isScores }">
              <Trophy class="size-4" :stroke-width="1.8" /> Score board
            </RouterLink>
            <RouterLink
              v-if="isAdmin"
              to="/admin"
              class="nav-link"
              :class="{ 'is-active': route.path.startsWith('/admin') }"
            >
              <Shield class="size-4" :stroke-width="1.8" /> Admin
            </RouterLink>

            <p class="eyebrow px-3 pb-2 pt-5">Account</p>
            <template v-if="isAuthenticated && user">
              <RouterLink to="/account" class="nav-link" :class="{ 'is-active': isAccount }">
                <CircleUserRound class="size-4" :stroke-width="1.8" /> {{ displayName }}
              </RouterLink>
              <button type="button" class="nav-link w-full" @click="onLogout">
                <LogOut class="size-4" :stroke-width="1.8" /> Log out
              </button>
            </template>
            <template v-else>
              <RouterLink to="/login" class="nav-link">
                <LogIn class="size-4" :stroke-width="1.8" /> Log in
              </RouterLink>
              <RouterLink to="/signup" class="nav-link">
                <ArrowUpRight class="size-4" :stroke-width="1.8" /> Create account
              </RouterLink>
            </template>
          </nav>

          <div class="flex items-center justify-between border-t border-line px-4 py-3">
            <span class="font-mono text-[10px] uppercase tracking-[0.1em] text-ink-faint tnum">
              {{ totalEntries }} entries indexed
            </span>
            <button type="button" class="btn btn-ghost btn-sm" @click="cycleTheme">
              <component :is="themeIcon" class="size-3.5" /> {{ themeLabel }}
            </button>
          </div>
        </aside>
      </div>
    </Transition>

    <!-- Mobile tabs -->
    <nav
      class="fixed inset-x-0 bottom-0 z-40 border-t border-line bg-surface lg:hidden"
      aria-label="Primary"
      style="padding-bottom: env(safe-area-inset-bottom)"
    >
      <div class="grid grid-cols-5">
        <RouterLink to="/" class="tab" :class="{ 'is-active': route.path === '/' }">
          <Home class="size-5" :stroke-width="1.7" />
          <span>Home</span>
        </RouterLink>
        <RouterLink to="/quiz" class="tab" :class="{ 'is-active': route.path.startsWith('/quiz') }">
          <BookOpen class="size-5" :stroke-width="1.7" />
          <span>CS</span>
        </RouterLink>
        <RouterLink to="/geo/flag" class="tab" :class="{ 'is-active': route.path.startsWith('/geo') }">
          <MapPin class="size-5" :stroke-width="1.7" />
          <span>Geo</span>
        </RouterLink>
        <RouterLink to="/scores" class="tab" :class="{ 'is-active': isScores }">
          <Trophy class="size-5" :stroke-width="1.7" />
          <span>Scores</span>
        </RouterLink>
        <RouterLink
          :to="isAuthenticated ? '/account' : '/login'"
          class="tab"
          :class="{ 'is-active': isAccount }"
        >
          <CircleUserRound class="size-5" :stroke-width="1.7" />
          <span>{{ isAuthenticated ? 'Me' : 'Log in' }}</span>
        </RouterLink>
      </div>
    </nav>
  </div>
</template>
