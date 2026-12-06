<script setup lang="ts">
import {
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogOverlay,
  DialogPortal,
  DialogRoot,
  DialogTitle,
  DialogTrigger,
} from 'reka-ui'
import { X } from 'lucide-vue-next'

const open = defineModel<boolean>('open', { default: false })
</script>

<template>
  <DialogRoot v-model:open="open">
    <DialogTrigger v-if="$slots.trigger" as-child>
      <slot name="trigger" />
    </DialogTrigger>
    <DialogPortal>
      <DialogOverlay class="fixed inset-0 z-50 bg-ink/40" />
      <DialogContent
        class="fixed left-1/2 top-1/2 z-50 grid max-h-[90dvh] w-[calc(100%-2rem)] max-w-lg -translate-x-1/2 -translate-y-1/2 gap-4 overflow-y-auto rounded-[12px] border border-line bg-surface p-5 shadow-[0_24px_60px_-24px_rgba(0,0,0,0.5)] sm:p-6"
      >
        <div class="flex flex-col gap-1 pr-8 text-left">
          <DialogTitle class="font-display text-xl leading-tight tracking-[-0.01em] text-ink">
            <slot name="title" />
          </DialogTitle>
          <DialogDescription v-if="$slots.description" class="text-[13px] text-ink-soft">
            <slot name="description" />
          </DialogDescription>
        </div>
        <slot />
        <DialogClose
          class="absolute right-3 top-3 grid size-9 place-items-center rounded-[8px] text-ink-faint transition-colors hover:bg-surface-2 hover:text-ink"
          aria-label="Close"
        >
          <X class="size-4" />
        </DialogClose>
      </DialogContent>
    </DialogPortal>
  </DialogRoot>
</template>
