import { LogOut, UserRound } from 'lucide-react'
import { endSession, useSession } from '@/lib/session'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import { SidebarMenu, SidebarMenuItem } from '@/components/ui/sidebar'

type NavUserProps = {
  user: { name: string; email: string; avatar: string }
}

export function NavUser({ user }: NavUserProps) {
  const session = useSession()
  return (
    <SidebarMenu>
      <SidebarMenuItem>
        <div className='flex h-12 items-center gap-2 overflow-hidden rounded-md p-2 group-data-[collapsible=icon]:size-8 group-data-[collapsible=icon]:p-0'>
          <Avatar className='size-8 shrink-0 rounded-lg'>
            {user.avatar && <AvatarImage src={user.avatar} alt={user.name} />}
            <AvatarFallback className='rounded-lg'>
              <UserRound className='size-5 text-muted-foreground' aria-hidden='true' />
              <span className='sr-only'>{user.name}头像</span>
            </AvatarFallback>
          </Avatar>
          <div className='grid min-w-0 flex-1 text-start text-sm leading-tight group-data-[collapsible=icon]:hidden'>
            <span className='truncate font-semibold'>{user.name}</span>
            <span className='truncate text-xs text-muted-foreground'>
              {session === 'preview' ? '开发预览' : '已连接工作空间'}
            </span>
          </div>
          <Button
            variant='ghost'
            size='icon'
            aria-label='退出登录'
            title='退出登录'
            onClick={endSession}
            className='group-data-[collapsible=icon]:hidden'
          >
            <LogOut className='size-4' />
          </Button>
        </div>
      </SidebarMenuItem>
    </SidebarMenu>
  )
}
