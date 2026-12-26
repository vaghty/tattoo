"use client";
import Link from "next/link";
import Image from "next/image";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { Dialog as SidebarDialog } from "radix-ui";
import {
  Activity,
  ArrowLeft,
  BookOpen,
  CalendarDays,
  ClipboardList,
  FileClock,
  Headphones,
  LayoutDashboard,
  LogOut,
  Menu,
  Moon,
  Search,
  ShieldCheck,
  Store,
  Tags,
  Sun,
  Users,
  Wallet,
  X,
} from "lucide-react";
import { useSession } from "./providers";
import { authProvider } from "@/lib/providers";
import { date } from "@/lib/format";
import { Button } from "./ui/button";
import { Input } from "./ui/input";
import { useAppearance } from "@/hooks/use-appearance";
const groups = [
  {
    name: "حساب و مدیریت",
    items: [
      {
        href: "/account/",
        name: "امنیت حساب",
        icon: ShieldCheck,
        right: "account.self",
      },
      {
        href: "/manage/",
        name: "ساخت و مدیریت",
        icon: Users,
        right: "agents.manage",
      },
      {
        href: "/",
        name: "داشبورد نماینده",
        icon: LayoutDashboard,
        right: "agent.overview.read",
      },
    ],
  },
  {
    name: "مرکز عملیات",
    items: [
      {
        href: "/",
        name: "نمای کلی",
        icon: LayoutDashboard,
        right: "overview.read",
      },
      {
        href: "/inbox/",
        name: "کارتابل اقدام",
        icon: ClipboardList,
        right: "cases.read",
      },
      {
        href: "/activity/",
        name: "رویدادهای عملیات",
        icon: Activity,
        right: "activity.read",
      },
    ],
  },
  {
    name: "بازار و پشتیبانی",
    items: [
      {
        href: "/businesses/",
        name: "کسب‌وکارها",
        icon: Store,
        right: "businesses.read",
      },
      {
        href: "/customers/",
        name: "مشتریان",
        icon: Users,
        right: "customers.read",
      },
      {
        href: "/bookings/",
        name: "نوبت‌ها",
        icon: CalendarDays,
        right: "bookings.read",
      },
      {
        href: "/cases/",
        name: "پرونده‌های پشتیبانی",
        icon: Headphones,
        right: "cases.read",
      },
      {
        href: "/notifications/",
        name: "پیامک‌های عملیاتی",
        icon: Activity,
        right: "notifications.read",
      },
    ],
  },
  {
    name: "امور مالی",
    items: [
      {
        href: "/transactions/",
        name: "تراکنش‌ها",
        icon: Wallet,
        right: "finance.read",
      },
      {
        href: "/outgoing/",
        name: "بازپرداخت و برداشت",
        icon: ArrowLeft,
        right: "finance.read",
      },
    ],
  },
  {
    name: "راهبری",
    items: [
      { href: "/reviews/", name: "مدیریت نظرها", icon: ShieldCheck, right: "reviews.manage" },
      { href: "/subscriptions/", name: "مدیریت اشتراک‌ها", icon: Tags, right: "subscription.catalogue.read" },
      {
        href: "/offers/",
        name: "پیشنهادها و تخفیف‌ها",
        icon: Tags,
        right: "offers.read",
      },
      { href: "/monitoring/", name: "پایش سامانه", icon: Activity, right: "observability.read" },
      {
        href: "/system/",
        name: "وضعیت سامانه",
        icon: Activity,
        right: "system.read",
      },
      {
        href: "/staff/",
        name: "تیم مدیریت",
        icon: ShieldCheck,
        right: "staff.read",
      },
      {
        href: "/audit/",
        name: "تاریخچهٔ دسترسی",
        icon: FileClock,
        right: "audit.read",
      },
      {
        href: "/policies/",
        name: "سیاست‌های جاری",
        icon: BookOpen,
        right: "policies.read",
      },
    ],
  },
];
const roles: Record<string, string> = {
  marketing_agent: "نمایندهٔ بازاریابی",
  support: "پشتیبانی",
  operations: "عملیات",
  verification: "بررسی کسب‌وکار",
  finance: "امور مالی",
  trust: "اعتماد و ایمنی",
  growth: "رشد",
  analyst: "تحلیل‌گر",
  auditor: "بازرس",
  super_admin: "مدیر پلتفرم",
};
export function Shell({ children }: { children: React.ReactNode }) {
  const p = useSession(),
    path = usePathname(),
    router = useRouter();
  const { dark, toggleAppearance } = useAppearance();
  const [menu, setMenu] = useState(false),
    [query, setQuery] = useState(""),
    [error, setError] = useState("");
  useEffect(() => {
    const wide = window.matchMedia("(min-width: 901px)");
    const resize = () => {
      if (wide.matches) setMenu(false);
    };
    wide.addEventListener("change", resize);
    return () => wide.removeEventListener("change", resize);
  }, []);
  async function logout() {
    try {
      await authProvider.logout({});
    } catch (e) {
      setError(e instanceof Error ? e.message : "خروج تأیید نشد.");
    }
  }
  const navigation = (
    <>
      <div className="sidebar-head">
        <Link href="/" className="wordmark">
          <span className="brand-mark">
            <Image src="/logo.svg" alt="" width={48} height={48} priority />
          </span>
          وقتی
          <span className="brand-meta">مرکز مدیریت</span>
        </Link>
        <SidebarDialog.Close asChild>
          <Button
            size="icon"
            variant="ghost"
            className="mobile-only"
            aria-label="بستن منو"
          >
            <X />
          </Button>
        </SidebarDialog.Close>
      </div>
      <div className="sidebar-caption">عملیات پلتفرم</div>
      <nav aria-label="بخش‌های مدیریت">
        {groups.map((group) => {
          const items = group.items.filter(
            (x) =>
              x.right === "account.self" || p.permissions.includes(x.right),
          );
          return items.length ? (
            <div className="nav-group" key={group.name}>
              <p>{group.name}</p>
              {items.map((item) => (
                <Link
                  key={item.href}
                  href={item.href}
                  onClick={() => setMenu(false)}
                  aria-current={
                    path === item.href || path.startsWith(`${item.href}show/`)
                      ? "page"
                      : undefined
                  }
                >
                  <item.icon size={18} />
                  {item.name}
                </Link>
              ))}
            </div>
          ) : null;
        })}
      </nav>
      <div className="sidebar-bottom">
        <ShieldCheck size={17} />
        <div>
          دسترسی محافظت‌شده<small>هر دسترسی در سابقه ثبت می‌شود</small>
        </div>
      </div>
    </>
  );
  return (
    <SidebarDialog.Root open={menu} onOpenChange={setMenu}>
      <div className="admin-shell" data-theme={dark ? "dark" : "light"}>
        <aside className="sidebar desktop-sidebar">{navigation}</aside>
        <SidebarDialog.Portal
          container={
            typeof document !== "undefined"
              ? document.querySelector<HTMLElement>(".admin-shell")
              : undefined
          }
        >
          <SidebarDialog.Overlay className="sidebar-backdrop" />
          <SidebarDialog.Content className="sidebar mobile-sidebar" dir="rtl">
            <SidebarDialog.Title className="sr-only">
              بخش‌های مدیریت
            </SidebarDialog.Title>
            <SidebarDialog.Description className="sr-only">
              بخش مورد نظر را انتخاب کن. برای بستن منو کلید Escape را بزن.
            </SidebarDialog.Description>
            {navigation}
          </SidebarDialog.Content>
        </SidebarDialog.Portal>
        <div className="workspace">
          <header className="topbar">
            <div className="flex items-center gap-3">
              <SidebarDialog.Trigger asChild>
                <Button
                  variant="ghost"
                  size="icon"
                  className="mobile-only"
                  aria-label="باز کردن منو"
                >
                  <Menu />
                </Button>
              </SidebarDialog.Trigger>
              <form
                className="global-search"
                role="search"
                onSubmit={(e) => {
                  e.preventDefault();
                  if (query.trim().length > 1) {
                    router.push(
                      `/search/?q=${encodeURIComponent(query.trim())}`,
                    );
                    setQuery("");
                  }
                }}
              >
                <Search size={17} />
                <Input
                  aria-label="جست‌وجوی سراسری"
                  placeholder="جست‌وجوی نام، نوبت یا شناسه…"
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  minLength={2}
                  maxLength={120}
                />
                <button type="submit" className="sr-only">
                  جست‌وجو
                </button>
              </form>
            </div>
            <div className="topbar-actions">
              <Button
                size="icon"
                variant="ghost"
                aria-label={dark ? "حالت روشن" : "حالت تیره"}
                onClick={toggleAppearance}
              >
                {dark ? <Sun /> : <Moon />}
              </Button>
              <div className="staff-identity">
                <span className="staff-avatar">{p.name.slice(0, 1)}</span>
                <span>
                  {p.name}
                  <small>{roles[p.role] || p.role}</small>
                </span>
              </div>
              <Button
                variant="ghost"
                size="icon"
                aria-label="خروج از حساب"
                onClick={() => void logout()}
              >
                <LogOut />
              </Button>
            </div>
          </header>
          <div className="purpose-strip">
            <span>
              <ShieldCheck size={13} />
              هدف دسترسی: {p.purpose}
            </span>
            <span>پایان نشست: {date(p.expires_at)} · تهران</span>
          </div>
          {error ? (
            <p className="form-error" role="alert">
              {error}
            </p>
          ) : null}
          <main id="main" className="main-content" tabIndex={-1}>
            {children}
          </main>
          <footer className="workspace-footer">
            <span>وقتی · کنسول عملیات</span>
            <span>زمان‌ها به وقت تهران · مبالغ به تومان</span>
          </footer>
        </div>
      </div>
    </SidebarDialog.Root>
  );
}
