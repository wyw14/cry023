<script setup lang="ts">
import type { Timesheet } from '../types'
defineProps<{ timesheets: Timesheet[] }>()
</script>

<template>
  <el-row :gutter="16">
    <el-col v-for="timesheet in timesheets" :key="timesheet.id" :span="8">
      <el-timesheet class="idea-timesheet">
        <template #header><strong>{{ timesheet.title }}</strong></template>
        <p>{{ timesheet.body }}</p>
        <el-tag>{{ timesheet.visibility }}</el-tag>
        <el-tag type="success">{{ timesheet.status }}</el-tag>
      </el-timesheet>
    </el-col>
  </el-row>
</template>

<style scoped>.idea-timesheet { margin-bottom: 16px; min-height: 180px }</style>
