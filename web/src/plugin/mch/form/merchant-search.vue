<template>
  <el-form :inline="true" :model="filters" class="search-form" @submit.prevent="submit">
    <el-form-item label="商户编号">
      <el-input v-model="filters.mch_no" placeholder="请输入商户编号" clearable style="width:160px"
                @clear="submit" />
    </el-form-item>
    <el-form-item label="商户名称">
      <el-input v-model="filters.mch_name" placeholder="请输入商户名称" clearable style="width:160px"
                @clear="submit" />
    </el-form-item>
    <el-form-item label="状态">
      <el-select v-model="filters.status" placeholder="请选择状态" clearable style="width:120px" @change="submit">
        <el-option label="启用" :value="1" />
        <el-option label="禁用" :value="2" />
      </el-select>
    </el-form-item>
    <el-form-item>
      <el-button type="primary" native-type="submit">查询</el-button>
      <el-button @click="reset">重置</el-button>
    </el-form-item>
  </el-form>
</template>

<script setup>
import { reactive } from 'vue'

const emit = defineEmits(['search'])
const defaults = { mch_no: '', mch_name: '', status: null }
const filters = reactive({ ...defaults })

function submit() {
  emit('search', { ...filters })
}

function reset() {
  Object.assign(filters, defaults)
  submit()
}
</script>

<style scoped>
.search-form { display: flex; align-items: center; flex-wrap: wrap; gap: 4px; }
.search-form .el-form-item { margin-bottom: 0; }
</style>
