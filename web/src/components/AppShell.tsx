import { Outlet } from "react-router-dom";

import { NavBar } from "@/components/NavBar";

export function AppShell() {
  return (
    <div className="flex min-h-screen flex-col">
      <NavBar />
      <main className="mx-auto flex w-full max-w-5xl flex-1 flex-col gap-6 px-4 py-8 animate-fade-in">
        <Outlet />
      </main>
      <footer className="border-t border-border/40 py-4 text-center text-xs text-muted-foreground">
        Built with care -- {new Date().getFullYear()}
      </footer>
    </div>
  );
}
