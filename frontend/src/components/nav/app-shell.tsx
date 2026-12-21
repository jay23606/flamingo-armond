import { useTranslations } from "next-intl";
import { OfflineBanner } from "@/components/pwa/offline-banner";
import { SidebarInset, SidebarProvider } from "@/components/ui/sidebar";
import { GlobalRail } from "./global-rail";
import { LogoDrawer } from "./logo-drawer";

interface AppShellProps {
  user: { email: string | null } | null;
  isAdmin: boolean;
  children: React.ReactNode;
}

export function AppShell({ user, isAdmin, children }: AppShellProps) {
  const t = useTranslations("Nav");

  return (
    <SidebarProvider>
      {/* The Sidebar gap div must participate in the flex row to offset SidebarInset. */}
      <aside
        data-testid="rail-container"
        className="hidden md:flex"
        aria-label={t("primaryNavigation")}
      >
        <GlobalRail user={user} isAdmin={isAdmin} />
      </aside>

      {/* min-w-0 overrides the content-based minimum width so long tokens can truncate or wrap within the viewport. */}
      <div className="flex min-w-0 flex-1 flex-col">
        <header
          data-testid="mobile-header"
          className="md:hidden flex items-center justify-between px-4 h-12 border-b"
        >
          <LogoDrawer user={user} isAdmin={isAdmin} />
        </header>

        <OfflineBanner />
        <SidebarInset>{children}</SidebarInset>
      </div>
    </SidebarProvider>
  );
}
