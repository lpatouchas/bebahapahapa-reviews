import { LogOut, Sparkles } from "lucide-react";
import { NavLink, useNavigate } from "react-router-dom";

import { useAuth } from "@/auth/AuthContext";
import { ThemeToggle } from "@/components/ThemeToggle";
import { useToast } from "@/components/ui/toast";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

const NAV_ITEMS = [
  { to: "/reviews", label: "Reviews" },
  { to: "/users", label: "Users" },
];

export function NavBar() {
  const { session, logout } = useAuth();
  const navigate = useNavigate();
  const { toast } = useToast();

  async function handleLogout() {
    await logout();
    toast({ title: "Signed out", description: "Come back soon!", variant: "success" });
    navigate("/login", { replace: true });
  }

  return (
    <header className="sticky top-0 z-30 border-b border-border/60 bg-background/80 backdrop-blur-md">
      <div className="mx-auto flex h-16 max-w-5xl items-center justify-between px-4">
        <NavLink to="/reviews" className="flex items-center gap-2 text-sm font-semibold">
          <span className="rounded-full bg-primary/15 p-1.5 text-primary">
            <Sparkles size={18} />
          </span>
          <span className="text-base font-bold tracking-tight">Bebahapahapa</span>
        </NavLink>
        <nav className="flex items-center gap-1">
          {NAV_ITEMS.map((item) => (
            <NavLink
              key={item.to}
              to={item.to}
              className={({ isActive }) =>
                cn(
                  "rounded-full px-4 py-2 text-sm font-medium transition-colors",
                  isActive
                    ? "bg-primary/15 text-primary"
                    : "text-muted-foreground hover:text-foreground hover:bg-muted/60",
                )
              }
            >
              {item.label}
            </NavLink>
          ))}
        </nav>
        <div className="flex items-center gap-2">
          {session ? (
            <span className="hidden text-xs text-muted-foreground sm:block">
              Hey, <span className="font-medium text-foreground">{session.user.display_name}</span>
            </span>
          ) : null}
          <ThemeToggle />
          <Button variant="ghost" size="sm" onClick={handleLogout}>
            <LogOut size={16} /> Sign out
          </Button>
        </div>
      </div>
    </header>
  );
}
