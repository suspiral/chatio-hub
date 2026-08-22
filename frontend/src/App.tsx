import { BrowserRouter, Navigate, Routes, Route } from "react-router-dom";
import LandingPage from "./pages/LandingPage";
import AdminDashboard from "./pages/AdminDashboard";
import WidgetLab from "./pages/WidgetLab";
import RAGPlayground from "./pages/RAGPlayground";

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<LandingPage />} />
        <Route path="/admin" element={<AdminDashboard />} />
        <Route path="/lab" element={<Navigate to="/lab/widget" replace />} />
        <Route path="/lab/widget" element={<WidgetLab />} />
        <Route path="/lab/rag" element={<RAGPlayground />} />
      </Routes>
    </BrowserRouter>
  );
}
