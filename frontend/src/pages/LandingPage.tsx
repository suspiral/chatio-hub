import { Header } from "../components/landing/Header";
import { Hero } from "../components/landing/Hero";
import { Capabilities } from "../components/landing/Capabilities";
import { Workflow } from "../components/landing/Workflow";
import { LiveDemo } from "../components/landing/LiveDemo";
import { BackendShowcase } from "../components/landing/BackendShowcase";
import { Footer } from "../components/landing/Footer";
import { LandingWidget } from "../components/landing/LandingWidget";

export default function LandingPage() {
  return (
    <div className="landing-page">
      <Header />
      <main>
        <Hero />
        <Capabilities />
        <Workflow />
        <LiveDemo />
        <BackendShowcase />
      </main>
      <Footer />
      <LandingWidget />
    </div>
  );
}
