package server

import "net/http"

// Legacy endpoints remain explicit tombstones for upgraded dashboards.
// Neither endpoint loads credentials or starts the retired VPS enrollment flow.
func (s *Server) handleRelay(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusGone, "VPS relay đã được thay bằng Tailcat. Xem mục Kết nối Tailcat.")
}
func (s *Server) handleRelayUpdate(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusGone, "VPS relay đã được thay bằng Tailcat. Ghép lại thiết bị trong mục Thêm thiết bị.")
}
