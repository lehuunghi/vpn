"""Disposable CI LAN endpoint; logs no VPN configuration or invitations."""
import socketserver

class Echo(socketserver.BaseRequestHandler):
    def handle(self):
        while data := self.request.recv(65535):
            self.request.sendall(data)

class Server(socketserver.ThreadingTCPServer):
    allow_reuse_address = True
    daemon_threads = True

with Server(("192.168.200.1", 18990), Echo) as server:
    server.serve_forever()
