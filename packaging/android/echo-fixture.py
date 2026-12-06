"""Disposable CI LAN endpoint; logs no VPN configuration or invitations."""
import socketserver

class Echo(socketserver.BaseRequestHandler):
    def handle(self):
        # Reject emulator-to-host shortcuts: every successful echo must arrive
        # from the enrolled WireGuard address, including while UI is closed.
        if self.client_address[0] != "10.254.248.2":
            print("Rejected non-VPN fixture connection", flush=True)
            return
        while data := self.request.recv(65535):
            self.request.sendall(data)

class Server(socketserver.ThreadingTCPServer):
    allow_reuse_address = True
    daemon_threads = True

with Server(("192.168.200.1", 18990), Echo) as server:
    server.serve_forever()
