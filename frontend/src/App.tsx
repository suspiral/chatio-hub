import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { WidgetDemo } from "@/pages/widget-demo"
import { AdminPanel } from "@/pages/admin-panel"

export default function App() {
  return (
    <main className="min-h-screen bg-gray-50">
      <div className="container mx-auto max-w-7xl px-4 py-8">
        <header className="mb-8">
          <h1 className="text-3xl font-bold mb-2 text-gray-900">ChatioHub</h1>
          <p className="text-gray-600">Web Widget first, multi-channel ready AI support hub.</p>
        </header>

        <Tabs defaultValue="widget" className="space-y-6">
          <TabsList className="bg-white border">
            <TabsTrigger value="widget">Widget Demo</TabsTrigger>
            <TabsTrigger value="admin">Admin</TabsTrigger>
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
