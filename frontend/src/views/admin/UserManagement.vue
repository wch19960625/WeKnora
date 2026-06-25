<template>
  <div class="user-management">
    <div class="page-header">
      <h2>用户管理</h2>
      <t-button theme="primary" @click="showCreateDialog">
        <template #icon><t-icon name="add" /></template>
        创建用户
      </t-button>
    </div>

    <!-- 搜索和筛选 -->
    <div class="filter-bar">
      <t-input
        v-model="searchQuery"
        placeholder="搜索用户名或账号..."
        clearable
        :prefix-icon="() => h('span', { class: 'search-icon' }, '')"
        @enter="loadUsers"
      >
        <template #prefix-icon>
          <t-icon name="search" />
        </template>
      </t-input>
    </div>

    <!-- 用户列表表格 -->
    <t-table
      :data="filteredUsers"
      :columns="columns"
      row-key="user.id"
      :loading="loading"
      :pagination="pagination"
      @page-change="onPageChange"
      bordered
      stripe
    >
      <template #is_active="{ row }">
        <t-tag :theme="row.user.is_active ? 'success' : 'danger'" variant="light">
          {{ row.user.is_active ? '启用' : '禁用' }}
        </t-tag>
      </template>
      <template #role="{ row }">
        <t-tag theme="primary" variant="light">{{ roleLabel(row.role) }}</t-tag>
      </template>
      <template #actions="{ row }">
        <t-space size="small">
          <t-button size="small" variant="text" @click="showEditDialog(row)">编辑</t-button>
          <t-button
            size="small"
            variant="text"
            :theme="row.user.is_active ? 'warning' : 'success'"
            @click="handleToggleStatus(row)"
          >
            {{ row.user.is_active ? '禁用' : '启用' }}
          </t-button>
          <t-popconfirm content="确定要删除该用户吗？" @confirm="handleDelete(row)">
            <t-button size="small" variant="text" theme="danger">删除</t-button>
          </t-popconfirm>
        </t-space>
      </template>
    </t-table>

    <!-- 创建/编辑用户对话框 -->
    <t-dialog
      v-model:visible="dialogVisible"
      :header="isEditing ? '编辑用户' : '创建用户'"
      width="500px"
      :confirm-btn="{ content: isEditing ? '保存' : '创建', loading: submitting }"
      @confirm="handleSubmit"
    >
      <t-form ref="formRef" :data="formData" :rules="formRules" label-width="80px">
        <t-form-item label="用户名" name="username">
          <t-input v-model="formData.username" placeholder="请输入用户名" />
        </t-form-item>
        <t-form-item label="账号" name="account">
          <t-input v-model="formData.account" :disabled="isEditing" placeholder="请输入登录账号" />
        </t-form-item>
        <t-form-item label="密码" name="password" v-if="!isEditing || formData.password">
          <t-input v-model="formData.password" type="password" :placeholder="isEditing ? '留空则不修改密码' : '请输入登录密码'" />
        </t-form-item>
        <t-form-item label="部门" name="department">
          <t-input v-model="formData.department" placeholder="请输入部门" />
        </t-form-item>
        <t-form-item label="班组" name="team">
          <t-input v-model="formData.team" placeholder="请输入班组" />
        </t-form-item>
        <t-form-item label="角色" name="role">
          <t-select v-model="formData.role" placeholder="请选择角色">
            <t-option value="owner" label="所有者" />
            <t-option value="admin" label="管理员" />
            <t-option value="contributor" label="贡献者" />
            <t-option value="viewer" label="查看者" />
          </t-select>
        </t-form-item>
      </t-form>
    </t-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, h, onMounted } from 'vue'
import { MessagePlugin } from 'tdesign-vue-next'
import type { FormInstanceFunctions, FormRule } from 'tdesign-vue-next'
import { listUsers, createUser, updateUser, toggleUserStatus, deleteUser, type UserRow } from '@/api/user'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()

// 状态
const loading = ref(false)
const submitting = ref(false)
const searchQuery = ref('')
const dialogVisible = ref(false)
const isEditing = ref(false)
const editingUserId = ref('')
const users = ref<UserRow[]>([])
const formRef = ref<FormInstanceFunctions>()

// 分页
const pagination = reactive({
  current: 1,
  pageSize: 20,
  total: 0
})

// 表单数据
const formData = reactive({
  username: '',
  account: '',
  password: '',
  department: '',
  team: '',
  role: 'viewer'
})

// 表单校验规则
const formRules: Record<string, FormRule[]> = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  account: [{ required: true, message: '请输入登录账号', trigger: 'blur' }],
  role: [{ required: true, message: '请选择角色', trigger: 'change' }]
}

// 表格列定义
const columns = [
  { colKey: 'user.username', title: '用户名', width: 120 },
  { colKey: 'user.account', title: '账号', width: 120 },
  { colKey: 'user.department', title: '部门', width: 120 },
  { colKey: 'user.team', title: '班组', width: 100 },
  { colKey: 'role', title: '角色', width: 100 },
  { colKey: 'is_active', title: '状态', width: 80 },
  { colKey: 'actions', title: '操作', width: 220, fixed: 'right' as const }
]

// 角色标签
const roleLabel = (role: string) => {
  const map: Record<string, string> = {
    owner: '所有者',
    admin: '管理员',
    contributor: '贡献者',
    viewer: '查看者'
  }
  return map[role] || role
}

// 过滤后的用户
const filteredUsers = computed(() => {
  if (!searchQuery.value) return users.value
  const q = searchQuery.value.toLowerCase()
  return users.value.filter(u =>
    u.user.username.toLowerCase().includes(q) ||
    u.user.account.toLowerCase().includes(q)
  )
})

// 加载用户列表
const loadUsers = async () => {
  loading.value = true
  try {
    const result = await listUsers(pagination.current, pagination.pageSize)
    if (result.success) {
      users.value = result.data || []
      pagination.total = result.total || 0
    }
  } finally {
    loading.value = false
  }
}

// 分页变化
const onPageChange = (pageInfo: { current: number; pageSize: number }) => {
  pagination.current = pageInfo.current
  pagination.pageSize = pageInfo.pageSize
  loadUsers()
}

// 显示创建对话框
const showCreateDialog = () => {
  isEditing.value = false
  editingUserId.value = ''
  formData.username = ''
  formData.account = ''
  formData.password = ''
  formData.department = ''
  formData.team = ''
  formData.role = 'viewer'
  dialogVisible.value = true
}

// 显示编辑对话框
const showEditDialog = (row: UserRow) => {
  isEditing.value = true
  editingUserId.value = row.user.id
  formData.username = row.user.username
  formData.account = row.user.account
  formData.password = ''
  formData.department = row.user.department || ''
  formData.team = row.user.team || ''
  formData.role = row.role
  dialogVisible.value = true
}

// 提交表单
const handleSubmit = async () => {
  const valid = await formRef.value?.validate()
  if (valid !== true) return

  submitting.value = true
  try {
    if (isEditing.value) {
      const result = await updateUser(editingUserId.value, {
        username: formData.username,
        department: formData.department,
        team: formData.team,
        password: formData.password || undefined
      })
      if (result.success) {
        MessagePlugin.success('用户更新成功')
        dialogVisible.value = false
        loadUsers()
      } else {
        MessagePlugin.error(result.message || '更新失败')
      }
    } else {
      const result = await createUser({
        username: formData.username,
        account: formData.account,
        password: formData.password,
        department: formData.department,
        team: formData.team,
        role: formData.role
      })
      if (result.success) {
        MessagePlugin.success('用户创建成功')
        dialogVisible.value = false
        loadUsers()
      } else {
        MessagePlugin.error(result.message || '创建失败')
      }
    }
  } finally {
    submitting.value = false
  }
}

// 切换用户状态
const handleToggleStatus = async (row: UserRow) => {
  const action = row.user.is_active ? '禁用' : '启用'
  const result = await toggleUserStatus(row.user.id)
  if (result.success) {
    MessagePlugin.success(`用户已${action}`)
    loadUsers()
  } else {
    MessagePlugin.error(result.message || '操作失败')
  }
}

// 删除用户
const handleDelete = async (row: UserRow) => {
  const result = await deleteUser(row.user.id)
  if (result.success) {
    MessagePlugin.success('用户已删除')
    loadUsers()
  } else {
    MessagePlugin.error(result.message || '删除失败')
  }
}

onMounted(() => {
  loadUsers()
})
</script>

<style scoped lang="less">
.user-management {
  padding: 24px;

  .page-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 16px;

    h2 {
      margin: 0;
      font-size: 20px;
      font-weight: 600;
      color: #00A651;
    }
  }

  .filter-bar {
    margin-bottom: 16px;
    max-width: 320px;
  }
}
</style>
