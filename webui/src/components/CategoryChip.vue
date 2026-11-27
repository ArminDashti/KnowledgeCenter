<script setup lang="ts">
import { computed } from 'vue'
import type { Category } from '@/api/client'
import { topicMeta } from '@/lib/topics'

const props = defineProps<{ category: Category; label?: string }>()
const meta = computed(() => topicMeta(props.category))
const text = computed(() => props.label?.trim() || meta.value?.label || props.category)
</script>

<template>
  <span class="chip" :class="`chip-${category}`">
    <span class="size-1.5 rounded-full bg-current" />
    {{ text }}
  </span>
</template>
