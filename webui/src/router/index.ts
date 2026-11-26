import { createRouter, createWebHistory } from 'vue-router'
import OverviewView from '@/views/OverviewView.vue'
import TopicView from '@/views/TopicView.vue'
import ImportView from '@/views/ImportView.vue'
import ScrapingView from '@/views/ScrapingView.vue'
import ImportDetailView from '@/views/ImportDetailView.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'overview', component: OverviewView },
    { path: '/topic/:key', name: 'topic', component: TopicView },
    { path: '/import', name: 'import', component: ImportView },
    { path: '/imports/:id', name: 'import-detail', component: ImportDetailView },
    { path: '/scraping', name: 'scraping', component: ScrapingView },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
})

export default router
