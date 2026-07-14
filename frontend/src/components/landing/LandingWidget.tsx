import { useEffect } from "react";

export type ChatioHubConfig = {
  siteKey?: string;
  apiBase?: string;
  title?: string;
  language?: "zh" | "en";
  launcherStyle?: string;
  rotatingText?: string;
  launcherMark?: string;
  primaryColor?: string;
  position?: string;
  theme?: "light" | "dark";
  preferLocalAppearance?: boolean;
  open?: () => void;
  close?: () => void;
  toggle?: () => void;
  refresh?: () => void;
  destroy?: () => void;
};

declare global {
  interface Window {
    ChatioHub?: ChatioHubConfig;
    __CHATIO_HUB_WIDGET_LOADED__?: boolean;
  }
}

export function requestLandingWidgetOpen() {
  if (window.ChatioHub?.open) {
    window.ChatioHub.open();
    return;
  }
  window.dispatchEvent(new Event("chatio:request-open"));
}

export function LandingWidget() {
  useEffect(() => {
    let openWhenReady = false;
    let cancelled = false;

    const openWidget = () => {
      if (window.ChatioHub?.open) window.ChatioHub.open();
      else openWhenReady = true;
    };

    window.addEventListener("chatio:request-open", openWidget);
    window.ChatioHub = {
      siteKey: "site_demo",
      apiBase: import.meta.env.VITE_API_BASE_URL || "http://localhost:8080",
      title: "ChatioHub 在线客服",
      language: "zh",
      launcherStyle: "pill",
      rotatingText: "CHATIOHUB AI SUPPORT",
      launcherMark: "AI",
      primaryColor: "#0066ff",
      position: "bottom-right",
    };

    const existing = document.getElementById("chatio-hub-landing-script");
    existing?.remove();

    const script = document.createElement("script");
    script.id = "chatio-hub-landing-script";
    script.src = "/widget.js";
    script.async = true;
    script.onload = () => {
      if (!cancelled && openWhenReady) window.ChatioHub?.open?.();
    };
    script.onerror = () => {
      if (!cancelled) console.error("[ChatioHub] Widget script failed to load");
    };
    document.body.appendChild(script);

    return () => {
      cancelled = true;
      window.removeEventListener("chatio:request-open", openWidget);
      script.onload = null;
      script.onerror = null;
      window.ChatioHub?.destroy?.();
      delete window.ChatioHub;
      delete window.__CHATIO_HUB_WIDGET_LOADED__;
      script.remove();
    };
  }, []);

  return null;
}
