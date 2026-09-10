// ==========================================
// 示例 1：获取用户列表（useQuery）
// ==========================================

import { useQuery } from '@tanstack/react-query'
import axios from 'axios'

// API 函数
const fetchUsers = async () => {
  const { data } = await axios.get('/api/users')
  return data
}

function UserList() {
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ['users'],           // 缓存的 key（唯一标识）
    queryFn: fetchUsers,           // 请求函数
    staleTime: 60000,              // 1 分钟内不重新请求
    gcTime: 300000,                // 5 分钟后清除缓存（以前叫 cacheTime）
  })

  if (isLoading) return <div>Loading...</div>
  if (error) return <div>Error: {error.message}</div>

  return (
    <div>
      <button onClick={() => refetch()}>刷新</button>
      <ul>
        {data?.map((user) => (
          <li key={user.id}>{user.name}</li>
        ))}
      </ul>
    </div>
  )
}

// ==========================================
// 示例 2：带参数的查询
// ==========================================

const fetchUserById = async (userId: number) => {
  const { data } = await axios.get(`/api/users/${userId}`)
  return data
}

function UserDetail({ userId }: { userId: number }) {
  const { data: user } = useQuery({
    queryKey: ['user', userId],    // key 包含参数（重要！）
    queryFn: () => fetchUserById(userId),
    enabled: !!userId,             // 只有 userId 存在时才请求
  })

  return <div>{user?.name}</div>
}

// ==========================================
// 示例 3：创建用户（useMutation）
// ==========================================

import { useMutation, useQueryClient } from '@tanstack/react-query'

const createUser = async (newUser: { name: string; email: string }) => {
  const { data } = await axios.post('/api/users', newUser)
  return data
}

function CreateUserForm() {
  const queryClient = useQueryClient()

  const mutation = useMutation({
    mutationFn: createUser,
    onSuccess: () => {
      // 创建成功后，刷新用户列表
      queryClient.invalidateQueries({ queryKey: ['users'] })
      toast.success('用户创建成功！')
    },
    onError: (error) => {
      toast.error('创建失败：' + error.message)
    },
  })

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    mutation.mutate({
      name: 'New User',
      email: 'user@example.com',
    })
  }

  return (
    <form onSubmit={handleSubmit}>
      <input type="text" placeholder="Name" />
      <input type="email" placeholder="Email" />
      <button type="submit" disabled={mutation.isPending}>
        {mutation.isPending ? '创建中...' : '创建用户'}
      </button>
    </form>
  )
}

// ==========================================
// 示例 4：删除用户
// ==========================================

const deleteUser = async (userId: number) => {
  await axios.delete(`/api/users/${userId}`)
}

function UserListWithDelete() {
  const queryClient = useQueryClient()
  const { data: users } = useQuery({
    queryKey: ['users'],
    queryFn: fetchUsers,
  })

  const deleteMutation = useMutation({
    mutationFn: deleteUser,
    onSuccess: () => {
      // 删除成功后刷新列表
      queryClient.invalidateQueries({ queryKey: ['users'] })
      toast.success('删除成功！')
    },
  })

  return (
    <ul>
      {users?.map((user) => (
        <li key={user.id}>
          {user.name}
          <button
            onClick={() => deleteMutation.mutate(user.id)}
            disabled={deleteMutation.isPending}
          >
            删除
          </button>
        </li>
      ))}
    </ul>
  )
}

// ==========================================
// 示例 5：乐观更新（高级）
// ==========================================

const updateUser = async (user: { id: number; name: string }) => {
  const { data } = await axios.put(`/api/users/${user.id}`, user)
  return data
}

function UserListWithOptimisticUpdate() {
  const queryClient = useQueryClient()

  const updateMutation = useMutation({
    mutationFn: updateUser,

    // 乐观更新：立即更新 UI
    onMutate: async (updatedUser) => {
      // 取消正在进行的请求
      await queryClient.cancelQueries({ queryKey: ['users'] })

      // 保存旧数据（用于回滚）
      const previousUsers = queryClient.getQueryData(['users'])

      // 立即更新 UI
      queryClient.setQueryData(['users'], (old: any) =>
        old.map((user: any) =>
          user.id === updatedUser.id ? { ...user, ...updatedUser } : user
        )
      )

      // 返回上下文（用于回滚）
      return { previousUsers }
    },

    // 如果失败，回滚
    onError: (err, updatedUser, context) => {
      queryClient.setQueryData(['users'], context?.previousUsers)
      toast.error('更新失败')
    },

    // 成功后刷新
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['users'] })
      toast.success('更新成功')
    },
  })

  return <div>...</div>
}

// ==========================================
// 示例 6：分页查询
// ==========================================

const fetchUsersPage = async (page: number) => {
  const { data } = await axios.get(`/api/users?page=${page}`)
  return data
}

function UserListPaginated() {
  const [page, setPage] = React.useState(1)

  const { data, isLoading } = useQuery({
    queryKey: ['users', page],      // key 包含 page
    queryFn: () => fetchUsersPage(page),
    staleTime: 60000,
  })

  return (
    <div>
      {isLoading ? (
        <div>Loading...</div>
      ) : (
        <>
          <ul>
            {data?.users.map((user) => (
              <li key={user.id}>{user.name}</li>
            ))}
          </ul>
          <div>
            <button onClick={() => setPage((p) => p - 1)} disabled={page === 1}>
              上一页
            </button>
            <span>第 {page} 页</span>
            <button onClick={() => setPage((p) => p + 1)}>下一页</button>
          </div>
        </>
      )}
    </div>
  )
}

// ==========================================
// 示例 7：无限滚动
// ==========================================

import { useInfiniteQuery } from '@tanstack/react-query'

const fetchUsersInfinite = async ({ pageParam = 1 }) => {
  const { data } = await axios.get(`/api/users?page=${pageParam}`)
  return data
}

function UserListInfinite() {
  const {
    data,
    fetchNextPage,
    hasNextPage,
    isFetchingNextPage,
  } = useInfiniteQuery({
    queryKey: ['users-infinite'],
    queryFn: fetchUsersInfinite,
    getNextPageParam: (lastPage, pages) => {
      // 如果还有下一页，返回下一页的参数
      return lastPage.hasMore ? pages.length + 1 : undefined
    },
    initialPageParam: 1,
  })

  return (
    <div>
      {data?.pages.map((page, i) => (
        <div key={i}>
          {page.users.map((user) => (
            <div key={user.id}>{user.name}</div>
          ))}
        </div>
      ))}

      <button
        onClick={() => fetchNextPage()}
        disabled={!hasNextPage || isFetchingNextPage}
      >
        {isFetchingNextPage
          ? '加载中...'
          : hasNextPage
          ? '加载更多'
          : '没有更多了'}
      </button>
    </div>
  )
}

// ==========================================
// 示例 8：依赖查询
// ==========================================

function UserPosts({ userId }: { userId: number }) {
  // 先获取用户信息
  const { data: user } = useQuery({
    queryKey: ['user', userId],
    queryFn: () => fetchUserById(userId),
  })

  // 等用户信息加载完，再获取文章
  const { data: posts } = useQuery({
    queryKey: ['posts', userId],
    queryFn: () => axios.get(`/api/users/${userId}/posts`).then((res) => res.data),
    enabled: !!user,  // 只有 user 存在时才请求
  })

  return (
    <div>
      <h2>{user?.name} 的文章</h2>
      <ul>
        {posts?.map((post) => (
          <li key={post.id}>{post.title}</li>
        ))}
      </ul>
    </div>
  )
}

// ==========================================
// 示例 9：手动操作缓存
// ==========================================

function ManualCacheExample() {
  const queryClient = useQueryClient()

  const handleClick = () => {
    // 读取缓存
    const users = queryClient.getQueryData(['users'])
    console.log('当前缓存的用户：', users)

    // 修改缓存
    queryClient.setQueryData(['users'], (old: any) => [
      ...old,
      { id: 999, name: 'New User' },
    ])

    // 刷新缓存
    queryClient.invalidateQueries({ queryKey: ['users'] })

    // 删除缓存
    queryClient.removeQueries({ queryKey: ['users'] })

    // 预加载数据
    queryClient.prefetchQuery({
      queryKey: ['users'],
      queryFn: fetchUsers,
    })
  }

  return <button onClick={handleClick}>操作缓存</button>
}

// ==========================================
// 示例 10：结合表单使用
// ==========================================

import { useForm } from 'react-hook-form'
import { z } from 'zod'
import { zodResolver } from '@hookform/resolvers/zod'

const userSchema = z.object({
  name: z.string().min(2, '名字至少 2 个字符'),
  email: z.string().email('邮箱格式不正确'),
})

type UserFormData = z.infer<typeof userSchema>

function UserForm() {
  const queryClient = useQueryClient()
  const form = useForm<UserFormData>({
    resolver: zodResolver(userSchema),
  })

  const mutation = useMutation({
    mutationFn: createUser,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['users'] })
      form.reset()
      toast.success('创建成功！')
    },
  })

  const onSubmit = (data: UserFormData) => {
    mutation.mutate(data)
  }

  return (
    <form onSubmit={form.handleSubmit(onSubmit)}>
      <input {...form.register('name')} placeholder="Name" />
      {form.formState.errors.name && <p>{form.formState.errors.name.message}</p>}

      <input {...form.register('email')} placeholder="Email" />
      {form.formState.errors.email && <p>{form.formState.errors.email.message}</p>}

      <button type="submit" disabled={mutation.isPending}>
        {mutation.isPending ? '提交中...' : '创建用户'}
      </button>
    </form>
  )
}
