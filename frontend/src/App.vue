<template>
  <div class="app-layout">
    <Sidebar />
    <main class="main-viewport">
      <router-view />
    </main>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import Sidebar from './components/Sidebar.vue'
import { useAppStore } from './stores/appStore'

const store = useAppStore()

onMounted(() => {
  store.initApp()
})
</script>

<style scoped>
.app-layout {
  width: 100vw;
  height: 100vh;
  display: flex;
  overflow: hidden;
  background: var(--bg-base);
}

.main-viewport {
  flex: 1;
  min-width: 0;
  height: 100%;
  overflow: hidden;
  background: radial-gradient(circle at top right, rgba(59, 130, 246, 0.06), transparent 42%),
    var(--bg-base);
}
</style>
