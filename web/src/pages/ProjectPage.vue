<script setup lang="ts">
import { onMounted } from 'vue'
import { useRoute } from 'vue-router'
import TimesheetBoard from '../components/TimesheetBoard.vue'
import { useTimesheetsStore } from '../stores/timesheets'
const route = useRoute()
const timesheets = useTimesheetsStore()
onMounted(() => timesheets.search(String(route.params.id)))
</script>

<template><main><header><h1>灵感协作项目</h1><el-input v-model="timesheets.query" placeholder="搜索标题、正文或标签" @keyup.enter="timesheets.search(String(route.params.id))"/></header><TimesheetBoard :timesheets="timesheets.items"/></main></template>
<style scoped>main { padding: 24px } header { display:flex; gap:24px; align-items:center; margin-bottom:24px } header .el-input { max-width: 520px }</style>
