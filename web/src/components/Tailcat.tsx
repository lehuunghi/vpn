import { useEffect, useState } from "react";
import { get, post } from "../api";
import { errorMessage } from "../state";

export function TailcatStatus() {
  const [state, setState] = useState<{enabled: boolean; migrationRequired: boolean; message: string} | null>(null);
  const [error, setError] = useState("");
  useEffect(() => { get<{enabled: boolean; migrationRequired: boolean; message: string}>("/api/tailcat").then(setState).catch(e => setError(errorMessage(e))); }, []);
  return <section className="card" style={{padding: 20}}><h2>Kết nối Tailcat</h2>
    {error && <p role="alert">{error}</p>}
    {state && <><p>{state.enabled ? "Chỉ dùng Tailcat · Không cần tài khoản Tailscale hoặc mở cổng router." : "Tailcat chưa sẵn sàng. Kiểm tra Internet của máy chủ."}</p>
    {state.migrationRequired && <p role="alert">{state.message}</p>}
    <p>Split tunnel vào VPN và các mạng LAN riêng đã cấu hình. Thiết bị cũ được giữ trong danh sách; ghép lại bằng VPN20 Client để kết nối qua Tailcat.</p></>}
  </section>;
}

export function TailcatInvite() {
  const [platform, setPlatform] = useState("android");
  const [name, setName] = useState("");
  const [result, setResult] = useState<{qr: string; invite: {expiresAt: string}} | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  async function create() {
    setBusy(true); setError(""); setResult(null);
    try { setResult(await post("/api/tailcat/invites", {platform, name})); }
    catch (e) { setError(errorMessage(e)); } finally { setBusy(false); }
  }
  return <section className="card" style={{padding: 20, marginBottom: 20}}><h2>Thêm thiết bị qua Tailcat</h2>
    <label>Tên thiết bị <input className="input" value={name} maxLength={64} onChange={e => setName(e.target.value)} /></label>{" "}
    <label>Nền tảng <select aria-label="Nền tảng" className="input" value={platform} onChange={e => setPlatform(e.target.value)}><option value="android">Android</option><option value="windows">Windows</option></select></label>{" "}
    <button className="btn primary" disabled={busy || !name.trim()} onClick={create}>{busy ? "Đang tạo…" : "Tạo mã mời"}</button>
    {error && <p role="alert">{error}</p>}
    {result && <div><img src={result.qr} style={{maxWidth: "100%", height: "auto"}} width={280} height={280} alt="Mã mời ghép thiết bị VPN20 một lần" />
      <p>Quét bằng VPN20 Client. Mã dùng một lần, hết hạn lúc {new Date(result.invite.expiresAt).toLocaleTimeString("vi-VN")}.</p>
      <button className="btn" onClick={() => { const blob = new Blob([JSON.stringify(result.invite)], {type: "application/json"}); const url = URL.createObjectURL(blob); const a = document.createElement("a"); a.href = url; a.download = "vpn20-invite.json"; a.click(); setTimeout(() => URL.revokeObjectURL(url), 1000); }}>Tải gói mời</button>{" "}
      <button className="btn" onClick={() => setResult(null)}>Ẩn mã mời</button></div>}
  </section>;
}
