<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useData } from 'vitepress'

const props = defineProps<{ code: string }>()

const { isDark } = useData()
const svg = ref('')
const error = ref('')
const source = decodeURIComponent(props.code)

let seq = 0
async function draw() {
  try {
    const { default: mermaid } = await import('mermaid')
    mermaid.initialize({ startOnLoad: false, theme: isDark.value ? 'dark' : 'default' })
    const result = await mermaid.render(`mermaid-${Date.now()}-${seq++}`, source)
    svg.value = result.svg
    error.value = ''
  } catch (e) {
    error.value = e instanceof Error ? e.message : String(e)
  }
}

onMounted(draw)
watch(isDark, draw)
</script>

<template>
  <div class="mermaid">
    <pre v-if="error" class="mermaid-error">{{ error }}</pre>
    <div v-else v-html="svg" />
  </div>
</template>

<style scoped>
.mermaid {
  margin: 16px 0;
  overflow-x: auto;
}
.mermaid-error {
  color: var(--vp-c-danger-1);
  white-space: pre-wrap;
}
</style>
