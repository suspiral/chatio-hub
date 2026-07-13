import { Header } from "../components/landing/Header";
import { Hero } from "../components/landing/Hero";
import { Features } from "../components/landing/Features";
import { LiveDemo } from "../components/landing/LiveDemo";
import { Footer } from "../components/landing/Footer";

export default function LandingPage() {
  return (
    <div className="min-h-screen bg-gradient-to-br from-slate-50 via-slate-100 to-slate-50">
      <Header />
      <Hero />
      <Features />
      <LiveDemo />
      <Footer />
    </div>
  );
}
