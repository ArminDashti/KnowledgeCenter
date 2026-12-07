<script setup lang="ts">
import {
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogOverlay,
  AlertDialogPortal,
  AlertDialogRoot,
  AlertDialogTitle,
} from 'reka-ui'

const open = defineModel<boolean>('open', { default: false })

const emit = defineEmits<{ confirm: [] }>()
</script>

<template>
  <AlertDialogRoot v-model:open="open">
    <AlertDialogPortal>
      <AlertDialogOverlay class="fixed inset-0 z-50 bg-ink/40" />
      <AlertDialogContent
        class="fixed left-1/2 top-1/2 z-50 grid w-[calc(100%-2rem)] max-w-md -translate-x-1/2 -translate-y-1/2 gap-4 rounded-[6px] border border-line bg-surface p-5 shadow-[0_24px_60px_-24px_rgba(0,0,0,0.5)] sm:p-6"
      >
        <AlertDialogTitle class="font-display text-xl leading-tight tracking-[-0.01em] text-ink">
          <slot name="title">Confirm</slot>
        </AlertDialogTitle>
        <AlertDialogDescription class="text-sm leading-6 text-ink-soft">
          <slot name="description" />
        </AlertDialogDescription>
        <div class="mt-1 flex justify-end gap-2">
          <AlertDialogCancel class="btn btn-outline btn-sm">Cancel</AlertDialogCancel>
          <AlertDialogAction
            class="btn btn-sm border-danger bg-danger text-on-brand hover:opacity-90"
            @click="emit('confirm')"
          >
            Delete
          </AlertDialogAction>
        </div>
      </AlertDialogContent>
    </AlertDialogPortal>
  </AlertDialogRoot>
</template>
