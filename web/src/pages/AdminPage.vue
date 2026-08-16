<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../services/api'
const stats = ref<Record<string, unknown>>({})
onMounted(async () => { stats.value = (await api.get('/admin/stats')).data })
</script>
<template><main><h1>平台统计</h1><el-descriptions border><el-descriptions-item v-for="(value,key) in stats" :key="key" :label="String(key)">{{ value }}</el-descriptions-item></el-descriptions></main></template>
<style scoped>main { padding:24px }</style>
