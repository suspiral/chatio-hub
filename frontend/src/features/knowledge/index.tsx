import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { FileText, Plus, RefreshCw, Trash2 } from 'lucide-react'
import { toast } from 'sonner'
import { api, type Chunk, type KnowledgeDocument, type Page } from '@/lib/api'
import { useSession } from '@/lib/session'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Textarea } from '@/components/ui/textarea'
import { ConnectionNotice, DataState } from '@/components/data-state'
import { Header } from '@/components/layout/header'
import { Main } from '@/components/layout/main'
import { Markdown } from '@/components/markdown'
import { ThemeSwitch } from '@/components/theme-switch'

const labels: Record<string, string> = {
  indexed: '已索引',
  indexing: '索引中',
  failed: '索引失败',
}
export function Knowledge() {
  const session = useSession()
  return (
    <>
      <Header>
        <span className='me-auto text-sm font-medium'>知识库</span>
        <ThemeSwitch />
      </Header>
      <Main id='content'>
        {session === 'authenticated' ? <Documents /> : <ConnectionNotice />}
      </Main>
    </>
  )
}
function Documents() {
  const client = useQueryClient()
  const [page, setPage] = useState(1)
  const [status, setStatus] = useState('all')
  const [selected, setSelected] = useState<string | null>(null)
  const [adding, setAdding] = useState(false)
  const [deleting, setDeleting] = useState<KnowledgeDocument | null>(null)
  const query = useQuery({
    queryKey: ['documents', page, status],
    queryFn: ({ signal }) =>
      api<Page<KnowledgeDocument>>(
        `/knowledge/documents?${new URLSearchParams({ page: String(page), page_size: '20', status: status === 'all' ? '' : status })}`,
        { signal }
      ),
    refetchInterval: 10000,
  })
  const remove = useMutation({
    mutationFn: (id: string) =>
      api(`/knowledge/documents/${id}`, { method: 'DELETE' }),
    onSuccess: () => {
      setDeleting(null)
      if (query.data?.items?.length === 1 && page > 1) setPage(page - 1)
      void client.invalidateQueries({ queryKey: ['documents'] })
      toast.success('文档已删除')
    },
  })
  return (
    <div className='space-y-6'>
      <div className='flex flex-wrap items-start justify-between gap-4'>
        <div>
          <h1 className='text-2xl font-bold tracking-tight'>知识库</h1>
          <p className='mt-1 text-sm text-muted-foreground'>
            管理知识文档，查看索引状态与切片内容。
          </p>
        </div>
        <Button onClick={() => setAdding(true)}>
          <Plus />
          添加文档
        </Button>
      </div>
      <div className='flex items-center gap-3'>
        <Select
          value={status}
          onValueChange={(value) => {
            setStatus(value)
            setPage(1)
          }}
        >
          <SelectTrigger aria-label='索引状态' className='w-40'>
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value='all'>全部状态</SelectItem>
            {Object.entries(labels).map(([value, label]) => (
              <SelectItem key={value} value={value}>
                {label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <span className='text-sm text-muted-foreground'>
          共 {query.data?.total ?? 0} 篇
        </span>
        <Button
          variant='outline'
          size='icon'
          className='ml-auto'
          aria-label='刷新文档'
          disabled={query.isFetching}
          onClick={() => void query.refetch()}
        >
          <RefreshCw />
        </Button>
      </div>
      <div className='overflow-hidden rounded-md border'>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className='min-w-64'>文档标题</TableHead>
              <TableHead>状态</TableHead>
              <TableHead className='text-right'>切片数</TableHead>
              <TableHead className='min-w-36'>更新时间</TableHead>
              <TableHead className='text-right'>操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {query.data?.items?.map((doc) => (
              <TableRow key={doc.id}>
                <TableCell>
                  <button
                    className='flex max-w-lg items-center gap-2 text-left font-medium hover:underline'
                    onClick={() => setSelected(doc.id)}
                  >
                    <FileText className='size-4 shrink-0 text-muted-foreground' />
                    <span className='line-clamp-2'>{doc.title}</span>
                  </button>
                </TableCell>
                <TableCell>
                  <Badge
                    variant={
                      doc.status === 'failed' ? 'destructive' : 'secondary'
                    }
                  >
                    {labels[doc.status] ?? doc.status}
                  </Badge>
                </TableCell>
                <TableCell className='text-right tabular-nums'>
                  {doc.chunk_count}
                </TableCell>
                <TableCell className='text-xs text-muted-foreground'>
                  {new Date(doc.updated_at).toLocaleString('zh-CN')}
                </TableCell>
                <TableCell className='text-right'>
                  <Button
                    size='icon'
                    variant='ghost'
                    aria-label={`删除 ${doc.title}`}
                    disabled={doc.status === 'indexing'}
                    onClick={() => {
                      remove.reset()
                      setDeleting(doc)
                    }}
                  >
                    <Trash2 className='size-4' />
                  </Button>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
        {(query.isPending || query.isError || !query.data?.items?.length) && (
          <DataState
            loading={query.isPending}
            error={query.error}
            empty='暂无文档。添加第一篇文档，让 AI 基于你的知识回答。'
            retry={() => void query.refetch()}
          />
        )}
      </div>
      <div className='flex items-center justify-end gap-3 text-sm'>
        <Button
          size='sm'
          variant='outline'
          disabled={page === 1}
          onClick={() => setPage(page - 1)}
        >
          上一页
        </Button>
        <span>
          第 {page} / {Math.max(1, Math.ceil((query.data?.total ?? 0) / 20))} 页
        </span>
        <Button
          size='sm'
          variant='outline'
          disabled={!query.data || page * 20 >= query.data.total}
          onClick={() => setPage(page + 1)}
        >
          下一页
        </Button>
      </div>
      <Sheet
        open={!!selected}
        onOpenChange={(open) => {
          if (!open) setSelected(null)
        }}
      >
        <SheetContent className='w-full overflow-y-auto sm:max-w-2xl'>
          <SheetHeader>
            <SheetTitle>文档详情</SheetTitle>
            <SheetDescription>查看原文、索引状态和检索切片。</SheetDescription>
          </SheetHeader>
          {selected && <DocumentDetail key={selected} id={selected} />}
        </SheetContent>
      </Sheet>
      <Dialog open={adding} onOpenChange={setAdding}>
        <DialogContent className='max-h-[90svh] overflow-y-auto sm:max-w-2xl'>
          <DialogHeader>
            <DialogTitle>添加文档</DialogTitle>
            <DialogDescription>
              粘贴 Markdown
              或纯文本。保存后将调用现有索引接口，可能需要一些时间。
            </DialogDescription>
          </DialogHeader>
          {adding && <AddDocument onDone={() => setAdding(false)} />}
        </DialogContent>
      </Dialog>
      <Dialog
        open={!!deleting}
        onOpenChange={(open) => {
          if (!open && !remove.isPending) setDeleting(null)
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>删除文档？</DialogTitle>
            <DialogDescription>
              将永久删除「{deleting?.title}」及其所有切片。此操作不可撤销。
            </DialogDescription>
          </DialogHeader>
          {remove.error && (
            <p role='alert' className='text-sm text-destructive'>
              {remove.error.message}
            </p>
          )}
          <div className='flex justify-end gap-2'>
            <Button
              variant='outline'
              disabled={remove.isPending}
              onClick={() => setDeleting(null)}
            >
              取消
            </Button>
            <Button
              variant='destructive'
              disabled={remove.isPending}
              onClick={() => deleting && remove.mutate(deleting.id)}
            >
              {remove.isPending ? '删除中…' : '确认删除'}
            </Button>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  )
}

function AddDocument({ onDone }: { onDone: () => void }) {
  const client = useQueryClient()
  const [title, setTitle] = useState('')
  const [content, setContent] = useState('')
  const [url, setUrl] = useState('')
  const create = useMutation({
    mutationFn: () =>
      api<KnowledgeDocument>('/knowledge/documents', {
        method: 'POST',
        body: JSON.stringify({
          title: title.trim(),
          content,
          source_type: 'manual',
          source_url: url.trim(),
        }),
      }),
    onSuccess: (doc) => {
      void client.invalidateQueries({ queryKey: ['documents'] })
      if (doc.status === 'failed')
        toast.error('文档已保存，但索引失败。请在文档详情中查看原因并重试。')
      else toast.success('文档已保存')
      onDone()
    },
  })
  return (
    <form
      className='space-y-4'
      onSubmit={(e) => {
        e.preventDefault()
        create.mutate()
      }}
    >
      <div className='space-y-2'>
        <Label htmlFor='doc-title'>标题</Label>
        <Input
          id='doc-title'
          required
          maxLength={300}
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          disabled={create.isPending}
        />
      </div>
      <div className='space-y-2'>
        <Label htmlFor='doc-url'>来源链接（可选）</Label>
        <Input
          id='doc-url'
          type='url'
          placeholder='https://'
          value={url}
          onChange={(e) => setUrl(e.target.value)}
          disabled={create.isPending}
        />
        <p className='text-xs text-muted-foreground'>
          仅记录来源，不会自动抓取网页。
        </p>
      </div>
      <div className='space-y-2'>
        <Label htmlFor='doc-content'>正文</Label>
        <Textarea
          id='doc-content'
          className='min-h-64 font-mono text-sm'
          required
          value={content}
          onChange={(e) => setContent(e.target.value)}
          disabled={create.isPending}
        />
      </div>
      {create.error && (
        <p role='alert' className='text-sm text-destructive'>
          {create.error.message}
        </p>
      )}
      <div className='flex justify-end gap-2'>
        <Button
          type='button'
          variant='outline'
          disabled={create.isPending}
          onClick={onDone}
        >
          取消
        </Button>
        <Button disabled={create.isPending || !title.trim() || !content.trim()}>
          {create.isPending ? '正在保存并索引…' : '保存并索引'}
        </Button>
      </div>
    </form>
  )
}

function DocumentDetail({ id }: { id: string }) {
  const client = useQueryClient()
  const [tab, setTab] = useState('content')
  const doc = useQuery({
    queryKey: ['document', id],
    queryFn: ({ signal }) =>
      api<KnowledgeDocument>(`/knowledge/documents/${id}`, { signal }),
    refetchInterval: (query) =>
      query.state.data?.status === 'indexing' ? 3000 : false,
  })
  const chunks = useQuery({
    queryKey: ['chunks', id],
    queryFn: ({ signal }) =>
      api<{ items: Chunk[] | null }>(`/knowledge/documents/${id}/chunks`, {
        signal,
      }),
    enabled: tab === 'chunks',
  })
  const reindex = useMutation({
    mutationFn: () =>
      api<KnowledgeDocument>(`/knowledge/documents/${id}/reindex`, {
        method: 'POST',
      }),
    onSuccess: (result) => {
      client.setQueryData(['document', id], result)
      void client.invalidateQueries({ queryKey: ['documents'] })
      void client.invalidateQueries({ queryKey: ['chunks', id] })
      if (result.status === 'failed')
        toast.error('重新索引失败，请查看错误详情。')
      else toast.success('索引请求已完成')
    },
  })
  if (!doc.data)
    return (
      <DataState
        loading={doc.isPending}
        error={doc.error}
        retry={() => void doc.refetch()}
      />
    )
  return (
    <div className='space-y-4 px-4 pb-6'>
      <h3 className='text-lg font-semibold'>{doc.data.title}</h3>
      <div className='flex flex-wrap items-center gap-3'>
        <Badge
          variant={doc.data.status === 'failed' ? 'destructive' : 'secondary'}
        >
          {labels[doc.data.status]}
        </Badge>
        <span className='text-sm text-muted-foreground'>
          {doc.data.chunk_count} 个切片
        </span>
        <Button
          size='sm'
          variant='outline'
          className='ml-auto'
          disabled={reindex.isPending || doc.data.status === 'indexing'}
          onClick={() => reindex.mutate()}
        >
          <RefreshCw className='size-3' />
          {reindex.isPending ? '索引中…' : '重新索引'}
        </Button>
      </div>
      {doc.data.source_url && /^https?:\/\//i.test(doc.data.source_url) && (
        <a
          href={doc.data.source_url}
          target='_blank'
          rel='noopener noreferrer'
          className='block text-xs break-all text-muted-foreground underline'
        >
          查看来源文档
        </a>
      )}
      {(doc.data.error || reindex.error) && (
        <p
          role='alert'
          className='rounded-md border border-destructive/30 p-3 text-sm break-words text-destructive'
        >
          {reindex.error?.message || doc.data.error}
        </p>
      )}
      <Tabs value={tab} onValueChange={setTab}>
        <TabsList>
          <TabsTrigger value='content'>原文</TabsTrigger>
          <TabsTrigger value='chunks'>切片</TabsTrigger>
        </TabsList>
        <TabsContent value='content' className='pt-4'>
          <Markdown>{doc.data.content || '暂无正文'}</Markdown>
        </TabsContent>
        <TabsContent value='chunks' className='space-y-4 pt-4'>
          {chunks.isPending || chunks.isError || !chunks.data?.items?.length ? (
            <DataState
              loading={chunks.isPending}
              error={chunks.error}
              empty='暂无切片，请检查索引状态。'
              retry={() => void chunks.refetch()}
            />
          ) : (
            chunks.data.items.map((chunk) => (
              <section key={chunk.id} className='rounded-md border p-4'>
                <p className='mb-2 text-xs text-muted-foreground'>
                  切片 {chunk.chunk_index + 1} · {chunk.token_count} Token
                </p>
                {chunk.heading_path?.length ? (
                  <p className='mb-2 text-sm font-medium'>
                    {chunk.heading_path.join(' / ')}
                  </p>
                ) : null}
                <Markdown>{chunk.content}</Markdown>
              </section>
            ))
          )}
        </TabsContent>
      </Tabs>
    </div>
  )
}
