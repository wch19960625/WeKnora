import { get, post, put, del } from '@/utils/request'

export interface UserRow {
  user: {
    id: string
    username: string
    account: string
    email: string
    department: string
    team: string
    is_active: boolean
    tenant_id: number
    can_access_all_tenants: boolean
    is_system_admin: boolean
    created_at: string
    updated_at: string
  }
  role: string
}

export interface ListUsersResponse {
  success: boolean
  data: UserRow[]
  total: number
  page: number
  page_size: number
}

export interface CreateUserRequest {
  username: string
  account: string
  password: string
  department: string
  team: string
  role: string
}

export interface UpdateUserRequest {
  username: string
  department: string
  team: string
  password?: string
}

// 获取用户列表
export async function listUsers(page = 1, pageSize = 50): Promise<ListUsersResponse> {
  try {
    const response = await get(`/api/v1/users?page=${page}&page_size=${pageSize}`)
    return response as unknown as ListUsersResponse
  } catch (error: any) {
    return {
      success: false,
      data: [],
      total: 0,
      page: 1,
      page_size: 50
    }
  }
}

// 创建用户
export async function createUser(data: CreateUserRequest): Promise<{ success: boolean; data?: any; message?: string }> {
  try {
    const response = await post('/api/v1/users', data)
    return response as unknown as any
  } catch (error: any) {
    return { success: false, message: error.message || '创建失败' }
  }
}

// 更新用户
export async function updateUser(id: string, data: UpdateUserRequest): Promise<{ success: boolean; message?: string }> {
  try {
    const response = await put(`/api/v1/users/${id}`, data)
    return response as unknown as any
  } catch (error: any) {
    return { success: false, message: error.message || '更新失败' }
  }
}

// 切换用户启用/禁用状态
export async function toggleUserStatus(id: string): Promise<{ success: boolean; data?: any; message?: string }> {
  try {
    const response = await post(`/api/v1/users/${id}/toggle-status`)
    return response as unknown as any
  } catch (error: any) {
    return { success: false, message: error.message || '操作失败' }
  }
}

// 删除用户
export async function deleteUser(id: string): Promise<{ success: boolean; message?: string }> {
  try {
    const response = await del(`/api/v1/users/${id}`)
    return response as unknown as any
  } catch (error: any) {
    return { success: false, message: error.message || '删除失败' }
  }
}
