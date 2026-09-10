// ==========================================
// 完整示例：用户管理（CRUD）
// ==========================================

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import axios from 'axios'
import { toast } from 'sonner'

// ========== API 函数 ==========

const api = {
  // 获取用户列表
  getUsers: async () => {
    const { data } = await axios.get('/api/users')
    return data
  },

  // 获取单个用户
  getUser: async (id: number) => {
    const { data } = await axios.get(`/api/users/${id}`)
    return data
  },

  // 创建用户
  createUser: async (user: { name: string; email: string }) => {
    const { data } = await axios.post('/api/users', user)
    return data
  },

  // 更新用户
  updateUser: async (user: { id: number; name: string; email: string }) => {
    const { data } = await axios.put(`/api/users/${user.id}`, user)
    return data
  },

  // 删除用户
  deleteUser: async (id: number) => {
    await axios.delete(`/api/users/${id}`)
  },
}

// ========== 组件 ==========

function UserManagement() {
  const queryClient = useQueryClient()

  // 1️⃣ 获取用户列表
  const { data: users, isLoading } = useQuery({
    queryKey: ['users'],
    queryFn: api.getUsers,
    staleTime: 30000, // 30 秒内不重复请求
  })

  // 2️⃣ 创建用户
  const createMutation = useMutation({
    mutationFn: api.createUser,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['users'] })
      toast.success('创建成功！')
    },
    onError: (error) => {
      toast.error('创建失败：' + error.message)
    },
  })

  // 3️⃣ 更新用户
  const updateMutation = useMutation({
    mutationFn: api.updateUser,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['users'] })
      toast.success('更新成功！')
    },
  })

  // 4️⃣ 删除用户
  const deleteMutation = useMutation({
    mutationFn: api.deleteUser,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['users'] })
      toast.success('删除成功！')
    },
  })

  // 加载状态
  if (isLoading) return <div>Loading...</div>

  return (
    <div>
      <h1>用户管理</h1>

      {/* 创建按钮 */}
      <button
        onClick={() => {
          createMutation.mutate({
            name: 'New User',
            email: 'new@example.com',
          })
        }}
        disabled={createMutation.isPending}
      >
        {createMutation.isPending ? '创建中...' : '创建用户'}
      </button>

      {/* 用户列表 */}
      <ul>
        {users?.map((user) => (
          <li key={user.id}>
            {user.name} - {user.email}

            {/* 更新按钮 */}
            <button
              onClick={() => {
                updateMutation.mutate({
                  id: user.id,
                  name: user.name + ' (Updated)',
                  email: user.email,
                })
              }}
            >
              更新
            </button>

            {/* 删除按钮 */}
            <button
              onClick={() => {
                if (confirm('确定删除？')) {
                  deleteMutation.mutate(user.id)
                }
              }}
              disabled={deleteMutation.isPending}
            >
              删除
            </button>
          </li>
        ))}
      </ul>
    </div>
  )
}

export default UserManagement
