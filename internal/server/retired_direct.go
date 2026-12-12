package server

import "net/http"

func (s *Server) handleRetiredDirect(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusGone, "VPN20 chỉ kết nối qua Tailcat. Hãy tạo mã mời Android hoặc Windows và ghép bằng VPN20 Client.")
}
