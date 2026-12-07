"""Disposable CI LAN endpoint; logs no VPN configuration or invitations."""
import socketserver
import http.server
import threading
import os
import struct
import json
from pathlib import Path

if os.environ.get("GITHUB_ACTIONS") != "true":
    raise SystemExit("LAN/DNS fixture requires disposable CI")

def allowed(server, source):
    expected = "192.168.200.1" if os.environ.get("VPN20_ANDROID_SERVER_BACKEND") == "relay" else "10.254.248.2"
    return source == expected

dns_queries = 0
dns_lock = threading.Lock()

class Echo(socketserver.BaseRequestHandler):
    def handle(self):
        # Reject emulator-to-host shortcuts: every successful echo must arrive
        # from the enrolled WireGuard address, including while UI is closed.
        if not allowed(self.server, self.client_address[0]):
            print("Rejected non-VPN fixture connection", flush=True)
            return
        while data := self.request.recv(65535):
            self.request.sendall(data)

class Server(socketserver.ThreadingTCPServer):
    allow_reuse_address = True
    daemon_threads = True

class HTTP(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        if not allowed(self.server, self.client_address[0]):
            self.close_connection = True
            return
        body = b"VPN20 LAN HTTP response"
        self.send_response(200)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *_):
        pass

class DNS(socketserver.BaseRequestHandler):
    def handle(self):
        global dns_queries
        if not allowed(self.server, self.client_address[0]):
            return
        data, socket = self.request
        if len(data) < 17:
            return
        at, labels = 12, []
        try:
            while data[at]:
                size = data[at]
                if size > 63:
                    return
                at += 1
                labels.append(data[at:at+size].decode("ascii"))
                at += size
            end = at+5
            kind, klass = struct.unpack("!HH", data[at+1:end])
            fixture = ".".join(labels).lower() == "vpn20-fixture.test"
            answers = int(fixture and kind == 1 and klass == 1)
            header = data[:2] + struct.pack("!HHHHH", 0x8180 if fixture else 0x8183, 1, answers, 0, 0)
            response = header + data[12:end]
            if answers:
                response += b"\xc0\x0c" + struct.pack("!HHIH", 1, 1, 0, 4) + bytes([198,18,200,1])
            if fixture:
                with dns_lock:
                    dns_queries += 1
                    path = Path(os.environ["VPN20_DNS_COUNTER_FILE"])
                    temporary = path.with_suffix(".tmp")
                    temporary.write_text(json.dumps({"fixtureQueries": dns_queries}), encoding="utf-8")
                    temporary.replace(path)
            socket.sendto(response, self.client_address)
        except (IndexError, UnicodeError, struct.error):
            return

class UDP(socketserver.ThreadingUDPServer):
    allow_reuse_address = True
    daemon_threads = True

with Server(("192.168.200.1", 18990), Echo) as server, \
     http.server.ThreadingHTTPServer(("192.168.200.1", 18991), HTTP) as web, \
     http.server.ThreadingHTTPServer(("198.18.200.1", 18991), HTTP) as internet, \
     UDP(("198.18.200.53", 53), DNS) as dns:
    for service in (web, internet, dns):
        threading.Thread(target=service.serve_forever, daemon=True).start()
    server.serve_forever()
