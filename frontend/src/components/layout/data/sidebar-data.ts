import {
  LayoutDashboard,
  MessagesSquare,
  BookOpen,
  PanelBottom,
} from 'lucide-react'
import { type SidebarData } from '../types'

export const sidebarData: SidebarData = {
  user: {
    name: '管理员',
    email: '',
    avatar: '',
  },
  teams: [],
  navGroups: [
    {
      title: '工作空间',
      items: [
        {
          title: '仪表盘',
          url: '/',
          icon: LayoutDashboard,
        },
        {
          title: '会话中心',
          url: '/conversations',
          icon: MessagesSquare,
          badge: '待接入',
        },
        { title: '知识库', url: '/knowledge', icon: BookOpen, badge: '待接入' },
        {
          title: '组件体验',
          url: '/widget',
          icon: PanelBottom,
          badge: '待接入',
        },
      ],
    },
  ],
}
