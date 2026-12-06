import { useState } from "react";
import { post } from "../api";
import { errorMessage } from "../state";

export function TailcatInvite() {
  const [name, setName] = useState("");
  const [result, setResult] = useState<{qr: string; invite: {expiresAt: string}} | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  async function create() {
    setBusy(true); setError(""); setResult(null);
    try { setResult(await post("/api/tailcat/invites", {name})); }
    catch (e) { setError(errorMessage(e)); } finally { setBusy(false); }
  }
  return <section className="card device-invite">
    <div className="device-invite-row">
      <h2>Thêm thiết bị</h2>
      <label htmlFor="invite-device-name">Tên thiết bị</label>
      <input id="invite-device-name" className="input" value={name} maxLength={64} onChange={e => setName(e.target.value)} />
      <button className="btn primary" disabled={busy || !name.trim()} onClick={create}>{busy ? "Đang tạo…" : "Tạo mã mời"}</button>
    </div>
    {error && <p role="alert">{error}</p>}
    {result && <div><img src={result.qr} style={{maxWidth: "100%", height: "auto"}} width={280} height={280} alt="Mã mời ghép thiết bị VPN20 một lần" />
      <p>Quét bằng VPN20 Client. Mã dùng một lần, hết hạn lúc {new Date(result.invite.expiresAt).toLocaleTimeString("vi-VN")}.</p>
      <button className="btn" onClick={() => { const blob = new Blob([JSON.stringify(result.invite)], {type: "application/json"}); const url = URL.createObjectURL(blob); const a = document.createElement("a"); a.href = url; a.download = "vpn20-invite.json"; a.click(); setTimeout(() => URL.revokeObjectURL(url), 1000); }}>Tải gói mời</button>{" "}
      <button className="btn" onClick={() => setResult(null)}>Ẩn mã mời</button></div>}
  </section>;
}
