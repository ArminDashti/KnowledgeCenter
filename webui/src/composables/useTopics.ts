import { ref } from 'vue'
import { getTopics, type TopicCount } from '@/api/client'

const topics = ref<TopicCount[]>([])
const loading = ref(false)
const loaded = ref(false)
let inflight: Promise<void> | null = null
let lastLoadedAt = 0

async function load(force = false) {
  if (inflight) return inflight
  if (!force && loaded.value && Date.now() - lastLoadedAt < 5_000) return
  loading.value = true
  inflight = (async () => {
    try {
      topics.value = await getTopics()
      loaded.value = true
      lastLoadedAt = Date.now()
    } finally {
      loading.value = false
      inflight = null
    }
  })()
  return inflight
}

export function useTopics() {
  if (!loaded.value) {
    void load().catch(() => {
      // The views surface their own errors; the sidebar keeps its last counts.
    })
  }
  return {
    topics,
    loading,
    loaded,
    refresh: () => load(true),
  }
}
