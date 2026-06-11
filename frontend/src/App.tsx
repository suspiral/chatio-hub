import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { WidgetDemo } from "@/pages/widget-demo"
import { AdminPanel } from "@/pages/admin-panel"

export default function App() {
  return (
    <main className="min-h-screen bg-[#fafafa]">
      <div className="container mx-auto max-w-6xl px-6 py-12">
        <header className="mb-12">
          <h1 className="text-4xl font-semibold tracking-tight mb-2">ChatioHub</h1>
          <p className="text-gray-500 text-sm">Web Widget first, multi-channel ready AI support hub.</p>
        </header>

        <Tabs defaultValue="widget">
          <TabsList className="bg-transparent border-b border-gray-200 rounded-none p-0 h-auto mb-8">
            <TabsTrigger
              value="widget"
              className="rounded-none border-b-2 border-transparent data-[state=active]:border-black data-[state=active]:bg-transparent px-4 pb-3"
            >
              Widget Demo
            </TabsTrigger>
            <TabsTrigger
              value="admin"
              className="rounded-none border-b-2 border-transparent data-[state=active]:border-black data-[state=active]:bg-transparent px-4 pb-3"
            >
              Admin
            </TabsTrigger>
          </TabsList>
          <TabsContent value="widget">
            <WidgetDemo />
          </TabsContent>
          <TabsContent value="admin">
            <AdminPanel />
          </TabsContent>
        </Tabs>
      </div>
    </main>
  )
}
