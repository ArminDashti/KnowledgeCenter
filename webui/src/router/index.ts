import { createRouter, createWebHistory } from 'vue-router'
import OverviewView from '@/views/OverviewView.vue'
import TopicView from '@/views/TopicView.vue'
import QuizListView from '@/views/QuizListView.vue'
import QuizPlayView from '@/views/QuizPlayView.vue'
import GeoFlagQuizView from '@/views/GeoFlagQuizView.vue'
import GeoMapQuizView from '@/views/GeoMapQuizView.vue'
import ScoreBoardView from '@/views/ScoreBoardView.vue'
import LoginView from '@/views/LoginView.vue'
import SignupView from '@/views/SignupView.vue'
import AccountView from '@/views/AccountView.vue'
import ProfileView from '@/views/ProfileView.vue'
import ManagementView from '@/views/ManagementView.vue'
import AddQuizView from '@/views/AddQuizView.vue'
import QuestionsListView from '@/views/QuestionsListView.vue'
import { getStoredUser, getToken } from '@/api/client'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'overview', component: OverviewView },
    { path: '/topic/:key', name: 'topic', component: TopicView },
    { path: '/quiz', name: 'quiz-list', component: QuizListView },
    { path: '/quiz/:slug', name: 'quiz-play', component: QuizPlayView, meta: { requiresAuth: true } },
    { path: '/geo/flag', name: 'geo-flag', component: GeoFlagQuizView, meta: { requiresAuth: true } },
    { path: '/geo/map', name: 'geo-map', component: GeoMapQuizView, meta: { requiresAuth: true } },
    { path: '/scores', name: 'scores', component: ScoreBoardView },
    { path: '/login', name: 'login', component: LoginView, meta: { guest: true } },
    { path: '/signup', name: 'signup', component: SignupView, meta: { guest: true } },
    { path: '/account', name: 'account', component: AccountView, meta: { requiresAuth: true } },
    { path: '/profile/:username', name: 'profile', component: ProfileView },
    {
      path: '/admin',
      name: 'management',
      component: ManagementView,
      meta: { requiresAuth: true, requiresAdmin: true },
    },
    {
      path: '/admin/add-quiz',
      name: 'add-quiz',
      component: AddQuizView,
      meta: { requiresAuth: true, requiresAdmin: true },
    },
    {
      path: '/admin/quiz/:slug/questions',
      name: 'questions-list',
      component: QuestionsListView,
      meta: { requiresAuth: true, requiresAdmin: true },
    },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
})

router.beforeEach((to) => {
  const token = getToken()
  const user = getStoredUser()

  if (to.meta.requiresAuth && !token) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
  if (to.meta.requiresAdmin && !user?.is_admin) {
    return { name: 'overview' }
  }
  if (to.meta.guest && token) {
    return { name: 'overview' }
  }
  return true
})

export default router
