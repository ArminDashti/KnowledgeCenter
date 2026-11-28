import type { Component } from 'vue'
import { Cpu, FlaskConical, Landmark, Wrench } from 'lucide-vue-next'
import type { Category, TopicCount } from '@/api/client'

export interface TopicMeta {
  key: Category
  label: string
  description: string
  icon: Component
  accent: string
  index: string
}

export const TOPICS: TopicMeta[] = [
  {
    key: 'history',
    label: 'History',
    description: 'People, events, and ideas that shaped the world.',
    icon: Landmark,
    accent: 'var(--topic-history)',
    index: '01',
  },
  {
    key: 'tech',
    label: 'Tech',
    description: 'Software, hardware, and the tools we build with.',
    icon: Cpu,
    accent: 'var(--topic-tech)',
    index: '02',
  },
  {
    key: 'science',
    label: 'Science',
    description: 'Research, discovery, and how the universe works.',
    icon: FlaskConical,
    accent: 'var(--topic-science)',
    index: '03',
  },
  {
    key: 'engineering',
    label: 'Engineering',
    description: 'Systems, structures, and applied problem solving.',
    icon: Wrench,
    accent: 'var(--topic-engineering)',
    index: '04',
  },
]

export function topicMeta(key: string): TopicMeta | undefined {
  return TOPICS.find((topic) => topic.key === key)
}

export function isCategory(value: unknown): value is Category {
  return TOPICS.some((topic) => topic.key === value)
}

export function countFor(topics: TopicCount[], key: Category): number {
  return topics.find((topic) => topic.key === key)?.count ?? 0
}
