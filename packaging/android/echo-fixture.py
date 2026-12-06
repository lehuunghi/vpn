"""Disposable CI LAN endpoint; logs no VPN configuration or invitations."""
import socketserver
import http.server
import threading
import os

expected_source = "192.168.200.1" if os.environ.get("VPN20_ANDROID_SERVER_BACKEND") == "relay" else "10.254.248.2"

class Echo(socketserver.BaseRequestHandler):
    def handle(self):
        # Reject emulator-to-host shortcuts: every successful echo must arrive
        # from the enrolled WireGuard address, including while UI is closed.
        if self.client_address[0] != expected_source:
            print("Rejected non-VPN fixture connection", flush=True)
            return
        while data := self.request.recv(65535):
            self.request.sendall(data)

class Server(socketserver.ThreadingTCPServer):
    allow_reuse_address = True
    daemon_threads = True

class HTTP(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        if self.client_address[0] != expected_source:
            self.close_connection = True
            return
        body = b"VPN20 LAN HTTP response"
        self.send_response(200)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *_):
        pass

with Server(("192.168.200.1", 18990), Echo) as server, http.server.ThreadingHTTPServer(("192.168.200.1", 18991), HTTP) as web:
    threading.Thread(target=web.serve_forever, daemon=True).start()
    server.serve_forever()
