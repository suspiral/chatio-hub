import { Header } from "../components/landing/Header";
import { Hero } from "../components/landing/Hero";
import { Features } from "../components/landing/Features";
import { LiveDemo } from "../components/landing/LiveDemo";
import { Footer } from "../components/landing/Footer";
import { LandingWidget } from "../components/landing/LandingWidget";

export default function LandingPage() {
  return (
    <div className="min-h-[100dvh] bg-gradient-to-br from-slate-50 via-slate-100 to-slate-50">
      <Header />
      <main>
        <Hero />
        <Features />
        <LiveDemo />
      </main>
      <Footer />
      <LandingWidget />
    </div>
  );
}
