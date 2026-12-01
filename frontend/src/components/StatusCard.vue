<template>
  <div class="status-card" :class="accent">
    <div class="sc-header">
      <span class="sc-label">{{ label }}</span>
      <div class="sc-icon-wrap">
        <slot name="icon" />
      </div>
    </div>
    <div class="sc-value" :class="{ mono: mono }">{{ value }}</div>
    <div v-if="subtext" class="sc-sub">{{ subtext }}</div>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  label: string
  value: string | number
  subtext?: string
  accent?: 'blue' | 'emerald' | 'purple' | 'amber'
  mono?: boolean
}>()
</script>

<style scoped>
.status-card {
  background: linear-gradient(180deg, rgba(24, 33, 49, 0.95) 0%, rgba(18, 25, 38, 0.98) 100%);
  border: 1px solid var(--border-subtle);
  border-radius: 13px;
  padding: 15px 17px;
  display: flex;
  flex-direction: column;
  gap: 6px;
  transition: transform 0.15s ease, border-color 0.15s ease;
}

.status-card:hover {
  border-color: rgba(99, 102, 241, 0.4);
}

.status-card.emerald {
  border-left: 3px solid #10b981;
}

.status-card.blue {
  border-left: 3px solid #3b82f6;
}

.status-card.purple {
  border-left: 3px solid #a855f7;
}

.status-card.amber {
  border-left: 3px solid #f59e0b;
}

.sc-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.sc-label {
  font-size: 12.5px;
  color: var(--text-secondary);
  font-weight: 500;
}

.sc-icon-wrap {
  color: var(--text-muted);
  font-size: 16px;
  display: flex;
  align-items: center;
}

.sc-value {
  font-size: 19px;
  font-weight: 700;
  color: var(--text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.sc-sub {
  font-size: 12px;
  color: var(--text-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
</style>
