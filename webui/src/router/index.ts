import { createRouter, createWebHistory } from 'vue-router'
import OverviewView from '@/views/OverviewView.vue'
import TopicView from '@/views/TopicView.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'overview', component: OverviewView },
    { path: '/topic/:key', name: 'topic', component: TopicView },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
})

export default router
