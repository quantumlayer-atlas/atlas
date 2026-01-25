"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import {
  LayoutDashboard,
  UserCheck,
  FileText,
  Link2,
  Shield,
} from "lucide-react";
import { cn } from "@/lib/utils";

const navItems = [
  { href: "/", label: "Dashboard", icon: LayoutDashboard },
  { href: "/approvals", label: "Approvals", icon: UserCheck },
  { href: "/audit", label: "Audit", icon: FileText },
  { href: "/connect", label: "Connect", icon: Link2 },
];

export function Nav() {
  const pathname = usePathname();

  return (
    <nav className="w-64 bg-slate-900 text-white min-h-screen flex flex-col">
      <div className="p-6 border-b border-slate-700">
        <div className="flex items-center gap-3">
          <Shield className="h-8 w-8 text-blue-400" />
          <div>
            <h1 className="text-lg font-semibold tracking-tight">
              QuantumLayer
            </h1>
            <p className="text-xs text-slate-400 font-medium">ATLAS</p>
          </div>
        </div>
      </div>

      <div className="flex-1 py-6">
        <ul className="space-y-1 px-3">
          {navItems.map((item) => {
            const isActive = pathname === item.href;
            const Icon = item.icon;
            return (
              <li key={item.href}>
                <Link
                  href={item.href}
                  className={cn(
                    "flex items-center gap-3 px-3 py-2.5 rounded-md text-sm font-medium transition-colors",
                    isActive
                      ? "bg-blue-600 text-white"
                      : "text-slate-300 hover:bg-slate-800 hover:text-white"
                  )}
                >
                  <Icon className="h-4 w-4" />
                  {item.label}
                </Link>
              </li>
            );
          })}
        </ul>
      </div>

      <div className="p-4 border-t border-slate-700">
        <div className="px-3 py-2 rounded-md bg-slate-800">
          <p className="text-xs text-slate-400">Environment</p>
          <p className="text-sm font-medium text-amber-400">Local Demo</p>
        </div>
      </div>
    </nav>
  );
}
