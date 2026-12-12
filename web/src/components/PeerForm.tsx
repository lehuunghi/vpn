import { useState, type FormEvent } from "react";
import { api, type Peer, type Settings } from "../api";
import { fromLocalInput, toLocalInput } from "../format";
import { errorMessage } from "../state";
import { Check, Field, Modal } from "./ui";

export function PeerForm({ peer, onClose, onSaved }: { peer: Peer; settings: Settings; onClose: () => void; onSaved: (peer: Peer) => void }) {
  const [name, setName] = useState(peer.name);
  const [notes, setNotes] = useState(peer.notes);
  const [expires, setExpires] = useState(toLocalInput(peer.expiresAt));
  const [enabled, setEnabled] = useState(peer.enabled);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  async function submit(event: FormEvent) {
    event.preventDefault(); setBusy(true); setError("");
    try {
      const saved = await api.updatePeer(peer.id, {
        name, notes, enabled, expiresAt: expires ? fromLocalInput(expires) : "1970-01-01T00:00:00Z",
        clientRoutes: peer.clientRoutes, dns: peer.dns, keepalive: peer.keepalive, mtu: peer.mtu,
      });
      onSaved(saved);
    } catch (failure) { setError(errorMessage(failure)); } finally { setBusy(false); }
  }
  return <Modal title={"Chỉnh sửa " + peer.name} onClose={onClose} footer={<>
    <button className="btn" onClick={onClose} disabled={busy}>Hủy</button>
    <button className="btn primary" type="submit" form="peer-form" disabled={busy}>{busy ? "…" : "Lưu"}</button>
  </>}>
    <form id="peer-form" onSubmit={submit}>
      {error && <div className="error">{error}</div>}
      <Field label="Tên thiết bị"><input className="input" autoFocus value={name} onChange={e => setName(e.target.value)} required maxLength={64} /></Field>
      <Field label="Hết hạn" hint="Để trống nếu không đặt thời hạn."><input className="input" type="datetime-local" value={expires} onChange={e => setExpires(e.target.value)} /></Field>
      <Field label="Ghi chú"><textarea className="input" value={notes} onChange={e => setNotes(e.target.value)} maxLength={2000} /></Field>
      <Check label="Đã bật" hint="Tắt thiết bị sẽ thu hồi quyền Tailcat và ngắt phiên VPN." checked={enabled} onChange={setEnabled} />
      <p className="small muted">Khóa riêng ở lại trên thiết bị. Để thay thiết bị, thu hồi thiết bị cũ và tạo mã mời mới.</p>
    </form>
  </Modal>;
}
