<script setup lang="ts">
import { computed } from 'vue'
import type { Category } from '@/api/client'
import { topicMeta } from '@/lib/topics'

const props = defineProps<{ category: Category }>()
const meta = computed(() => topicMeta(props.category))
</script>

<template>
  <span class="chip" :class="`chip-${category}`">
    <span class="size-1.5 rounded-full bg-current" />
    {{ meta?.label ?? category }}
  </span>
</template>
