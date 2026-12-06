import { useEffect, useRef, useState, type ReactNode } from "react";
import { Link, useLocation } from "wouter";
import { Activity, ClipboardList, LayoutDashboard, Menu, Settings, SquarePen, Users, X } from "lucide-react";
import { useAuth, useLive } from "../state";
import { Mark } from "./Mark";
import { ThemeToggle } from "./ThemeSwitch";
import { UserMenu } from "./UserMenu";
import { Legal } from "./Legal";

const groups = [
  { label: "Không gian làm việc", items: [
    { href: "/", label: "Bảng điều khiển", icon: LayoutDashboard },
    { href: "/peers", label: "Thiết bị", icon: Activity },
  ] },
  { label: "Quản lý", items: [
    { href: "/settings", label: "Cài đặt", icon: Settings },
    { href: "/users", label: "Người dùng", icon: Users },
    { href: "/audit", label: "Nhật ký hoạt động", icon: ClipboardList },
  ] },
];
function isActive(href: string, location: string) { return href === "/" ? location === "/" : location.startsWith(href); }
function LivePill() {
  const { connected } = useLive();
  return <span className={`live-pill${connected ? " on" : ""}`} title={connected ? "Đã kết nối cập nhật trực tiếp" : "Đang kết nối lại cập nhật trực tiếp"}>
    <i /> {connected ? "Đã đồng bộ" : "Đang kết nối lại"}
  </span>;
}
export function Layout({ children }: { children: ReactNode }) {
  const [location] = useLocation();
  const { me } = useAuth();
  const [drawer, setDrawer] = useState(false);
  const sidebar = useRef<HTMLElement>(null);
  useEffect(() => { setDrawer(false); }, [location]);
  useEffect(() => {
    if (!drawer) return;
    const previous = document.activeElement as HTMLElement | null;
    const overflow = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    sidebar.current?.querySelector<HTMLButtonElement>(".drawer-close")?.focus();
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") setDrawer(false);
      if (event.key !== "Tab") return;
      const items = Array.from(sidebar.current?.querySelectorAll<HTMLElement>('a[href], button:not(:disabled), [tabindex="0"]') ?? []).filter(item => item.getClientRects().length > 0);
      if (!items.length) return;
      if (event.shiftKey && document.activeElement === items[0]) { event.preventDefault(); items.at(-1)?.focus(); }
      else if (!event.shiftKey && document.activeElement === items.at(-1)) { event.preventDefault(); items[0].focus(); }
    };
    document.addEventListener("keydown", onKey);
    const onResize = () => { if (window.innerWidth >= 900) setDrawer(false); };
    window.addEventListener("resize", onResize);
    return () => { document.body.style.overflow = overflow; document.removeEventListener("keydown", onKey); window.removeEventListener("resize", onResize); previous?.focus(); };
  }, [drawer]);
  return <div className="shell">
    <header className="topbar">
      <div className="mobile-start">
        <button className="icon-btn" aria-label="Mở menu" aria-expanded={drawer} aria-controls="admin-sidebar" onClick={() => setDrawer(true)}><Menu size={21} /></button>
        <Link href="/" className="brand" aria-label="Bảng điều khiển VPN20"><Mark size={27} /><span className="brand-name">VPN20</span></Link>
      </div>
      <div className="topbar-right"><LivePill /><ThemeToggle /><UserMenu placement="down" /></div>
    </header>
    {drawer && <button className="drawer-backdrop" aria-label="Đóng menu điều hướng" tabIndex={-1} onClick={() => setDrawer(false)} />}
    <aside id="admin-sidebar" ref={sidebar} className={`sidebar${drawer ? " mobile-open" : ""}`} role={drawer ? "dialog" : undefined} aria-modal={drawer || undefined} aria-label="Không gian quản trị">
      <div className="sidebar-brand-row">
        <Link href="/" className="brand" aria-label="Bảng điều khiển VPN20"><Mark size={29} /><span className="brand-name">VPN20</span></Link>
        <button className="icon-btn drawer-close" aria-label="Đóng menu" onClick={() => setDrawer(false)}><X size={20} /></button>
      </div>
      {me?.role === "admin" && <Link href="/peers" className="new-device" onClick={() => { setDrawer(false); setTimeout(() => document.getElementById("invite-device-name")?.focus(), 0); }}><SquarePen size={18} /><span>Thêm thiết bị</span></Link>}
      <nav className="nav" aria-label="Điều hướng chính">
        {groups.map(group => <div className="nav-group" key={group.label}>
          <div className="nav-label">{group.label}</div>
          {group.items.map(item => {
            const Icon = item.icon;
            return <Link key={item.href} href={item.href} onClick={() => setDrawer(false)} className={isActive(item.href, location) ? "active" : ""} aria-current={isActive(item.href, location) ? "page" : undefined}><Icon /><span>{item.label}</span></Link>;
          })}
        </div>)}
      </nav>
      <div className="sidebar-foot"><UserMenu placement="up" showName /><Legal /></div>
    </aside>
    <div className="workspace">
      <header className="workspace-bar"><Link href="/" className="workspace-title">VPN20 <span>Không gian quản trị</span></Link><div className="workspace-actions"><LivePill /><ThemeToggle /></div></header>
      <main className="main" id="main">{children}</main>
    </div>
  </div>;
}
