// ==========================================
// 实际项目场景：用户列表页面
// ==========================================

// 1. 创建 API 文件：src/api/users.ts
// ==========================================

import axios from 'axios'

export const usersApi = {
  // 获取用户列表
  getUsers: async (page: number = 1) => {
    const { data } = await axios.get(`/api/users?page=${page}`)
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
}

// 2. 创建路由：src/routes/users/index.tsx
// ==========================================

import { createFileRoute } from '@tanstack/react-router'
import { UserList } from '@/features/users/user-list'

export const Route = createFileRoute('/users/')({
  component: UserList,
})

// 3. 创建页面组件：src/features/users/user-list.tsx
// ==========================================

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { usersApi } from '@/api/users'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { toast } from 'sonner'

export function UserList() {
  const queryClient = useQueryClient()

  // ✅ 使用 useQuery 获取数据
  const { data: users, isLoading, error } = useQuery({
    queryKey: ['users'],           // 缓存的 key
    queryFn: () => usersApi.getUsers(),  // API 调用
    staleTime: 30000,              // 30 秒内不重复请求
    // 这里会使用 main.tsx 中配置的 retry、refetchOnWindowFocus 等
  })

  // ✅ 使用 useMutation 创建用户
  const createMutation = useMutation({
    mutationFn: usersApi.createUser,
    onSuccess: () => {
      // 创建成功后，刷新用户列表
      queryClient.invalidateQueries({ queryKey: ['users'] })
      toast.success('用户创建成功！')
    },
    onError: (error) => {
      // 这里会触发 main.tsx 中的 mutations.onError
      // 不需要手动写，会自动显示 toast
    },
  })

  // 加载状态
  if (isLoading) {
    return <div>Loading...</div>
  }

  // 错误状态（会被 main.tsx 的 queryCache.onError 处理）
  if (error) {
    return <div>Error: {error.message}</div>
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>用户列表</CardTitle>
        <Button
          onClick={() => {
            createMutation.mutate({
              name: 'Test User',
              email: 'test@example.com',
            })
          }}
          disabled={createMutation.isPending}
        >
          {createMutation.isPending ? '创建中...' : '创建用户'}
        </Button>
      </CardHeader>

      <CardContent>
        <ul className='space-y-2'>
          {users?.map((user: any) => (
            <li key={user.id} className='flex items-center justify-between p-2 border rounded'>
              <span>{user.name}</span>
              <span className='text-muted-foreground'>{user.email}</span>
            </li>
          ))}
        </ul>
      </CardContent>
    </Card>
  )
}

// ==========================================
// 实际流程：用户操作 → 自动处理
// ==========================================

/*
1. 用户访问 /users 页面
   ↓
2. useQuery 自动请求 /api/users
   ↓
3. main.tsx 的配置生效：
   - 失败自动重试 3 次
   - 30 秒内再次访问，直接用缓存
   - 切换窗口回来，后台刷新
   ↓
4. 用户点击"创建用户"
   ↓
5. useMutation 提交 POST /api/users
   ↓
6. 成功后：
   - invalidateQueries 刷新用户列表
   - 自动重新请求 /api/users
   - 列表更新
   ↓
7. 如果失败（401）：
   - main.tsx 的 queryCache.onError 触发
   - 自动跳转登录页
*/

// ==========================================
// 更复杂的例子：用户详情页
// ==========================================

// src/routes/users/$userId.tsx
export const Route = createFileRoute('/users/$userId')({
  component: UserDetail,
  // ✅ TanStack Router + Query 集成
  loader: ({ context, params }) => {
    const { queryClient } = context
    // 预加载数据（SSR 友好）
    return queryClient.ensureQueryData({
      queryKey: ['user', params.userId],
      queryFn: () => usersApi.getUser(Number(params.userId)),
    })
  },
})

function UserDetail() {
  const { userId } = Route.useParams()

  const { data: user } = useQuery({
    queryKey: ['user', userId],
    queryFn: () => usersApi.getUser(Number(userId)),
    // 数据已经被 loader 预加载，这里直接从缓存读取
  })

  return (
    <Card>
      <CardHeader>
        <CardTitle>{user?.name}</CardTitle>
      </CardHeader>
      <CardContent>
        <p>Email: {user?.email}</p>
      </CardContent>
    </Card>
  )
}

// ==========================================
// main.tsx 配置如何影响上面的代码
// ==========================================

/*
defaultOptions.queries.retry:
  → useQuery 失败时自动重试 3 次

defaultOptions.queries.staleTime:
  → 10 秒内，useQuery 不会重复请求

defaultOptions.queries.refetchOnWindowFocus:
  → 用户切换窗口回来，自动刷新数据

defaultOptions.mutations.onError:
  → useMutation 失败时，自动显示 toast

queryCache.onError:
  → 任何请求返回 401，自动跳转登录页
  → 任何请求返回 500，自动跳转错误页
*/
