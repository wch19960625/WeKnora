<template>
  <div class="user-management">
    <div class="page-header">
      <h2>用户管理</h2>
      <p class="page-description">管理系统用户，支持按部门、班组筛选和用户信息编辑</p>
    </div>

    <!-- 搜索和筛选 -->
    <div class="filter-bar">
      <t-input
        v-model="searchKeyword"
        placeholder="搜索用户名、账号、部门..."
        clearable
        class="search-input"
        @change="handleSearch"
      >
        <template #prefix-icon>
          <t-icon name="search" />
        </template>
      </t-input>

      <t-select
        v-model="filterDepartment"
        placeholder="选择部门"
        clearable
        class="filter-select"
        @change="handleFilter"
      >
        <t-option
          v-for="dept in departments"
          :key="dept"
          :value="dept"
          :label="dept"
        />
      </t-select>

      <t-select
        v-model="filterTeam"
        placeholder="选择班组"
        clearable
        class="filter-select"
        @change="handleFilter"
      >
        <t-option
          v-for="team in teams"
          :key="team"
          :value="team"
          :label="team"
        />
      </t-select>

      <t-button theme="primary" @click="showCreateDialog = true">
        <template #icon>
          <t-icon name="add" />
        </template>
        创建用户
      </t-button>
    </div>

    <!-- 用户列表 -->
    <t-table
      :data="filteredUsers"
      :columns="columns"
      :loading="loading"
      :pagination="pagination"
      @page-change="handlePageChange"
      row-key="id"
      bordered
      stripe
    >
      <template #status="{ row }">
        <t-tag :theme="row.is_active ? 'success' : 'danger'" variant="light">
          {{ row.is_active ? '启用' : '禁用' }}
        </t-tag>
      </template>

      <template #role="{ row }">
        <t-tag theme="primary" variant="light">
          {{ getRoleName(row.role) }}
        </t-tag>
      </template>

      <template #operation="{ row }">
        <t-space>
          <t-button size="small" theme="primary" variant="text" @click="handleEdit(row)">
            编辑
          </t-button>
          <t-button
            size="small"
            :theme="row.is_active ? 'danger' : 'success'"
            variant="text"
            @click="handleToggleStatus(row)"
          >
            {{ row.is_active ? '禁用' : '启用' }}
          </t-button>
        </t-space>
      </template>
    </t-table>

    <!-- 创建用户对话框 -->
    <t-dialog
      v-model:visible="showCreateDialog"
      header="创建用户"
      :confirm-btn="{ content: '创建', theme: 'primary' }"
      @confirm="handleCreateUser"
      width="600px"
    >
      <t-form :data="createFormData" :rules="formRules" ref="createFormRef" label-width="100px">
        <t-form-item label="用户名" name="username">
          <t-input v-model="createFormData.username" placeholder="请输入用户名" />
        </t-form-item>
        <t-form-item label="账号" name="account">
          <t-input v-model="createFormData.account" placeholder="请输入登录账号" />
        </t-form-item>
        <t-form-item label="密码" name="password">
          <t-input v-model="createFormData.password" type="password" placeholder="请输入密码" />
        </t-form-item>
        <t-form-item label="部门" name="department">
          <t-input v-model="createFormData.department" placeholder="请输入部门" />
        </t-form-item>
        <t-form-item label="班组" name="team">
          <t-input v-model="createFormData.team" placeholder="请输入班组" />
        </t-form-item>
        <t-form-item label="角色" name="role">
          <t-select v-model="createFormData.role" placeholder="选择角色">
            <t-option value="viewer" label="查看者" />
            <t-option value="contributor" label="贡献者" />
            <t-option value="admin" label="管理员" />
          </t-select>
        </t-form-item>
      </t-form>
    </t-dialog>

    <!-- 编辑用户对话框 -->
    <t-dialog
      v-model:visible="showEditDialog"
      header="编辑用户"
      :confirm-btn="{ content: '保存', theme: 'primary' }"
      @confirm="handleSaveUser"
      width="600px"
    >
      <t-form :data="editFormData" ref="editFormRef" label-width="100px">
        <t-form-item label="用户名" name="username">
          <t-input v-model="editFormData.username" placeholder="请输入用户名" />
        </t-form-item>
        <t-form-item label="账号" name="account">
          <t-input v-model="editFormData.account" disabled />
        </t-form-item>
        <t-form-item label="部门" name="department">
          <t-input v-model="editFormData.department" placeholder="请输入部门" />
        </t-form-item>
        <t-form-item label="班组" name="team">
          <t-input v-model="editFormData.team" placeholder="请输入班组" />
        </t-form-item>
        <t-form-item label="角色" name="role">
          <t-select v-model="editFormData.role" placeholder="选择角色">
            <t-option value="viewer" label="查看者" />
            <t-option value="contributor" label="贡献者" />
            <t-option value="admin" label="管理员" />
          </t-select>
        </t-form-item>
      </t-form>
    </t-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { MessagePlugin } from 'tdesign-vue-next'

interface User {
  id: string
  username: string
  account: string
  email: string
  department: string
  team: string
  role: string
  is_active: boolean
  created_at: string
}

const loading = ref(false)
const users = ref<User[]>([])
const searchKeyword = ref('')
const filterDepartment = ref('')
const filterTeam = ref('')
const showCreateDialog = ref(false)
const showEditDialog = ref(false)

const createFormRef = ref()
const editFormRef = ref()

const createFormData = ref({
  username: '',
  account: '',
  password: '',
  department: '',
  team: '',
  role: 'viewer'
})

const editFormData = ref<User>({
  id: '',
  username: '',
  account: '',
  email: '',
  department: '',
  team: '',
  role: 'viewer',
  is_active: true,
  created_at: ''
})

const formRules = {
  username: [{ required: true, message: '请输入用户名', type: 'error' }],
  account: [{ required: true, message: '请输入账号', type: 'error' }],
  password: [
    { required: true, message: '请输入密码', type: 'error' },
    { min: 6, message: '密码至少6个字符', type: 'error' }
  ]
}

const pagination = ref({
  current: 1,
  pageSize: 20,
  total: 0
})

const columns = [
  { colKey: 'username', title: '用户名', width: 120 },
  { colKey: 'account', title: '账号', width: 120 },
  { colKey: 'department', title: '部门', width: 150 },
  { colKey: 'team', title: '班组', width: 150 },
  { colKey: 'role', title: '角色', width: 100, cell: 'role' },
  { colKey: 'status', title: '状态', width: 80, cell: 'status' },
  { colKey: 'created_at', title: '创建时间', width: 180 },
  { colKey: 'operation', title: '操作', width: 150, cell: 'operation' }
]

const departments = computed(() => {
  const depts = new Set(users.value.map(u => u.department).filter(Boolean))
  return Array.from(depts).sort()
})

const teams = computed(() => {
  const teamList = new Set(users.value.map(u => u.team).filter(Boolean))
  return Array.from(teamList).sort()
})

const filteredUsers = computed(() => {
  let result = users.value

  if (searchKeyword.value) {
    const keyword = searchKeyword.value.toLowerCase()
    result = result.filter(u =>
      u.username.toLowerCase().includes(keyword) ||
      u.account.toLowerCase().includes(keyword) ||
      u.department.toLowerCase().includes(keyword) ||
      u.team.toLowerCase().includes(keyword)
    )
  }

  if (filterDepartment.value) {
    result = result.filter(u => u.department === filterDepartment.value)
  }

  if (filterTeam.value) {
    result = result.filter(u => u.team === filterTeam.value)
  }

  pagination.value.total = result.length
  return result.slice(
    (pagination.value.current - 1) * pagination.value.pageSize,
    pagination.value.current * pagination.value.pageSize
  )
})

const getRoleName = (role: string) => {
  const roleMap: Record<string, string> = {
    viewer: '查看者',
    contributor: '贡献者',
    admin: '管理员',
    owner: '所有者'
  }
  return roleMap[role] || role
}

const handleSearch = () => {
  pagination.value.current = 1
}

const handleFilter = () => {
  pagination.value.current = 1
}

const handlePageChange = (pageInfo: any) => {
  pagination.value.current = pageInfo.current
  pagination.value.pageSize = pageInfo.pageSize
}

const handleEdit = (user: User) => {
  editFormData.value = { ...user }
  showEditDialog.value = true
}

const handleToggleStatus = async (user: User) => {
  try {
    // TODO: 调用后端 API 切换用户状态
    user.is_active = !user.is_active
    MessagePlugin.success(`用户已${user.is_active ? '启用' : '禁用'}`)
  } catch (error) {
    MessagePlugin.error('操作失败')
  }
}

const handleCreateUser = async () => {
  try {
    const valid = await createFormRef.value?.validate()
    if (valid !== true) return

    // TODO: 调用后端 API 创建用户
    const newUser: User = {
      id: Date.now().toString(),
      ...createFormData.value,
      email: '',
      is_active: true,
      created_at: new Date().toISOString()
    }
    users.value.unshift(newUser)
    showCreateDialog.value = false
    MessagePlugin.success('用户创建成功')

    // 重置表单
    createFormData.value = {
      username: '',
      account: '',
      password: '',
      department: '',
      team: '',
      role: 'viewer'
    }
  } catch (error) {
    MessagePlugin.error('创建失败')
  }
}

const handleSaveUser = async () => {
  try {
    // TODO: 调用后端 API 更新用户
    const index = users.value.findIndex(u => u.id === editFormData.value.id)
    if (index !== -1) {
      users.value[index] = { ...editFormData.value }
    }
    showEditDialog.value = false
    MessagePlugin.success('用户信息已更新')
  } catch (error) {
    MessagePlugin.error('保存失败')
  }
}

// 加载用户列表
const loadUsers = async () => {
  loading.value = true
  try {
    // TODO: 调用后端 API 获取用户列表
    // 模拟数据
    users.value = [
      {
        id: '1',
        username: '王承浩',
        account: 'wangch',
        email: 'wangch@sgcc.com.cn',
        department: '生产指挥中心',
        team: '变电集控（调度）班',
        role: 'admin',
        is_active: true,
        created_at: '2026-06-24T10:00:00Z'
      }
    ]
    pagination.value.total = users.value.length
  } catch (error) {
    MessagePlugin.error('加载用户列表失败')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadUsers()
})
</script>

<style lang="less" scoped>
.user-management {
  padding: 24px;
}

.page-header {
  margin-bottom: 24px;

  h2 {
    font-size: 24px;
    font-weight: 600;
    color: #1a1a1a;
    margin: 0 0 8px 0;
  }

  .page-description {
    font-size: 14px;
    color: #666;
    margin: 0;
  }
}

.filter-bar {
  display: flex;
  gap: 12px;
  margin-bottom: 24px;
  flex-wrap: wrap;

  .search-input {
    width: 300px;
  }

  .filter-select {
    width: 180px;
  }
}
</style>
