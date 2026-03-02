"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  LayoutDashboard,
  Bot,
  DollarSign,
  Shield,
  FileText,
  FlaskConical,
  Power,
  Users,
  Settings,
  Key,
} from "lucide-react";
import { cn } from "@/lib/utils";

const navigation = [
  { name: "Dashboard", href: "/dashboard", icon: LayoutDashboard },
  { name: "Teams", href: "/teams", icon: Users },
  { name: "Agents", href: "/agents", icon: Bot },
  { name: "Costs", href: "/costs", icon: DollarSign },
  { name: "Audit", href: "/audit", icon: Shield },
  { name: "Policies", href: "/policies", icon: FileText },
  { name: "Kill Switches", href: "/killswitches", icon: Power },
  { name: "Sandbox", href: "/sandbox", icon: FlaskConical },
  { name: "Settings", href: "/settings", icon: Settings },
];

export function Sidebar() {
  const pathname = usePathname();

  return (
    <aside className="flex h-screen w-64 flex-col bg-sidebar text-sidebar-foreground">
      <div className="flex h-16 items-center gap-2 px-6">
        <Shield className="h-6 w-6 text-primary" />
        <span className="text-lg font-bold">Open Governor</span>
      </div>

      <nav className="flex-1 space-y-1 px-3 py-4">
        {navigation.map((item) => {
          const isActive =
            pathname === item.href || pathname.startsWith(item.href + "/");
          return (
            <Link
              key={item.href}
              href={item.href}
              className={cn(
                "flex items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium transition-colors",
                isActive
                  ? "bg-sidebar-accent text-white"
                  : "text-sidebar-foreground/70 hover:bg-sidebar-accent/50 hover:text-sidebar-foreground"
              )}
            >
              <item.icon className="h-5 w-5" />
              {item.name}
            </Link>
          );
        })}
      </nav>

      <div className="border-t border-white/10 px-6 py-4">
        <p className="text-xs text-sidebar-foreground/50">v0.1.0</p>
      </div>
    </aside>
  );
}
