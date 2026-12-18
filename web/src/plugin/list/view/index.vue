<template>
  <el-card shadow="never" class="table-card">
    <div class="table-toolbar"><h2>已安装插件</h2></div>
    <el-table :data="list" v-loading="loading" empty-text="暂无已安装插件">
      <el-table-column prop="name" label="插件名称" min-width="200" />
      <el-table-column prop="version" label="版本" width="120" align="center">
        <template #default="s">
          <el-tag size="small" effect="plain">{{ s.row.version }}</el-tag>
        </template>
      </el-table-column>
    </el-table>
  </el-card>
</template>

<script setup>
import { ref } from 'vue'
import { pluginList } from '../api/plugin'

const list = ref([])
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    const { data } = await pluginList()
    list.value = data.list || []
  } finally { loading.value = false }
}

load()
</script>
