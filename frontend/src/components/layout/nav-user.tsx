import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { SidebarMenu, SidebarMenuItem } from '@/components/ui/sidebar'

type NavUserProps = {
  user: { name: string; email: string; avatar: string }
}

// 当前模板尚未接入鉴权，不展示不可用的账号、账单和退出操作。
export function NavUser({ user }: NavUserProps) {
  return (
    <SidebarMenu>
      <SidebarMenuItem>
        <div className='flex h-12 items-center gap-2 overflow-hidden rounded-md p-2 group-data-[collapsible=icon]:size-8 group-data-[collapsible=icon]:p-0'>
          <Avatar className='size-8 shrink-0 rounded-lg'>
            {user.avatar && <AvatarImage src={user.avatar} alt={user.name} />}
            <AvatarFallback className='rounded-lg'>{user.name.slice(0, 2)}</AvatarFallback>
          </Avatar>
          <div className='grid min-w-0 flex-1 text-start text-sm leading-tight group-data-[collapsible=icon]:hidden'>
            <span className='truncate font-semibold'>{user.name}</span>
            <span className='truncate text-xs text-muted-foreground'>本地开发 · 尚未接入登录</span>
          </div>
        </div>
      </SidebarMenuItem>
    </SidebarMenu>
  )
}
