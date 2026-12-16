"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { cn } from "@/lib/utils";

const links = [
  { href: "/", label: "Scan" },
  { href: "/evaluasi", label: "Evaluasi" },
  { href: "/rules", label: "Rules" },
] as const;

// SiteHeader is the floating capsule bar with the wordmark and primary navigation.
export function SiteHeader() {
  const pathname = usePathname();

  return (
    <div className="sticky top-0 z-20 px-4 pt-3 sm:px-6">
      <header className="mx-auto flex h-12 w-full max-w-3xl items-center justify-between gap-2 rounded-full border border-border/80 bg-background/85 pr-1.5 pl-4 shadow-sm backdrop-blur-md">
        <Link
          href="/"
          className="group flex shrink-0 items-baseline gap-2 rounded-full focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-ring"
        >
          <span className="font-mono text-[0.95rem] font-semibold tracking-tight">
            phishscan
          </span>
          <span className="hidden text-[0.68rem] tracking-[0.16em] text-muted-foreground uppercase sm:inline">
            lab heuristik URL
          </span>
        </Link>
        <nav aria-label="Navigasi utama" className="flex items-center gap-0.5">
          {links.map((link) => {
            const active =
              link.href === "/"
                ? pathname === "/"
                : pathname.startsWith(link.href);
            return (
              <Link
                key={link.href}
                href={link.href}
                aria-current={active ? "page" : undefined}
                className={cn(
                  "rounded-full px-3 py-1.5 text-sm transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring",
                  active
                    ? "bg-foreground font-medium text-background"
                    : "text-muted-foreground hover:bg-accent hover:text-foreground",
                )}
              >
                {link.label}
              </Link>
            );
          })}
        </nav>
      </header>
    </div>
  );
}
