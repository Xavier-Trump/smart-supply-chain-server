<script setup lang="ts">
import { computed, ref } from 'vue'
import { listRoles, listUsers } from '../../api/system'
import { useUserStore } from '../../stores/user'

const props = defineProps<{ multiple?: boolean; groups?: boolean; excludeSelf?: boolean }>()
const selected = defineModel<string>({ default: '' })
const userStore = useUserStore()
const loading = ref(false)
const options = ref<Array<{ value: string; label: string }>>([])
const canSearch = computed(() => userStore.hasPermission(props.groups ? 'system:role:list' : 'system:user:list'))
const subject = computed(() => props.groups ? '角色' : '用户')
let requestId = 0

// 引擎使用逗号分隔的用户或角色编号，选择器多选时使用数组
const selection = computed({
  get: () => props.multiple ? selected.value.split(',').filter(Boolean) : selected.value,
  set: (value: string | string[]) => { selected.value = Array.isArray(value) ? value.join(',') : value || '' },
})

async function search(keyword: string) {
  const id = ++requestId
  loading.value = true
  const params = { pageNum: 1, pageSize: 30, status: '0' }
  try {
    const rows = props.groups
      ? ((await listRoles({ ...params, roleName: keyword })).rows || []).map(role => ({
          value: String(role.roleId), label: role.roleName,
        }))
      : ((await listUsers({ ...params, userName: keyword })).rows || [])
          .filter(user => !props.excludeSelf || user.userId !== userStore.profile?.user.userId)
          .map(user => ({ value: String(user.userId), label: user.nickName + '（' + user.userName + '）' }))
    if (requestId !== id) return
    const keep = options.value.filter(item => selected.value.split(',').includes(item.value))
    options.value = [...new Map([...keep, ...rows].map(item => [item.value, item])).values()]
  } catch {
    if (requestId === id) options.value = []
  } finally {
    if (requestId === id) loading.value = false
  }
}
</script>

<template>
  <el-select v-if="canSearch" v-model="selection" clearable filterable remote :multiple="multiple"
    :loading="loading" :remote-method="search" :placeholder="groups ? '搜索角色名称' : '搜索用户账号'"
    @visible-change="(visible: boolean) => visible && search('')">
    <el-option v-for="item in options" :key="item.value" :label="item.label" :value="item.value" />
  </el-select>
  <el-input v-else v-model.trim="selected" :placeholder="subject + '编号' + (multiple ? '，多个用英文逗号分隔' : '')" />
</template>
