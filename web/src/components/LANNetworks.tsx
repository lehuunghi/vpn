import { useState } from "react";
import { api, type LANNetwork } from "../api";
import { errorMessage } from "../state";

export function LANNetworks({ routes, onChange }: { routes: string; onChange: (routes: string) => void }) {
  const [networks, setNetworks] = useState<LANNetwork[] | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  async function discover() {
    setBusy(true); setError("");
    try { setNetworks(await api.lanNetworks()); }
    catch (e) { setError(errorMessage(e)); }
    finally { setBusy(false); }
  }
  const existing = routes.split(",").map(route => route.trim());
  return <div className="card">
    <div className="card-head"><h2>Truy cập LAN</h2></div>
    <div className="card-body stack">
      <p>Thêm mạng LAN của Server vào tuyến VPN để truy cập NAS, thư mục chia sẻ, RDP và dịch vụ nội bộ bằng IP.</p>
      <div><button className="btn" type="button" onClick={discover} disabled={busy}>{busy ? "Đang tìm…" : "Tìm mạng LAN của Server"}</button></div>
      {error && <div className="error" role="alert">{error}</div>}
      {networks?.length === 0 && <p>Không tìm thấy mạng LAN riêng. Nếu dùng Docker hoặc LAN nằm sau router khác, nhập CIDR mạng đích vào ô Mạng VPN và LAN bên dưới.</p>}
      {networks?.map(network => <div key={`${network.interface}-${network.address}`} className="stack">
        <span><strong>{network.interface}</strong> · {network.address} · <code>{network.prefix}</code></span>
        <div><button className="btn" type="button" disabled={existing.includes(network.prefix)} onClick={() => onChange([...existing.filter(Boolean), network.prefix].join(", "))}>
          {existing.includes(network.prefix) ? `Đã thêm ${network.prefix}` : `Thêm ${network.prefix}`}
        </button></div>
      </div>)}
      <p className="muted">Chọn đúng card LAN, kiểm tra các tuyến rồi bấm Lưu cài đặt. Server và Client từ 1.7.1 cập nhật tuyến khi bấm Kết nối lại, giữ khóa và thiết bị đã ghép. Với bản cũ, tạo mã mời mới. Không chọn mạng trùng mạng VPN hoặc Wi-Fi phía Client.</p>
    </div>
  </div>;
}
