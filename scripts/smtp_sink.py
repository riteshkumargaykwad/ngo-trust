"""A tiny SMTP sink for the end-to-end test: accepts any mail and appends it to a file.
Usage: python smtp_sink.py <port> <output-file>
It only speaks what the Go mailer needs (EHLO, MAIL, RCPT, DATA, QUIT). No relaying, no storage
beyond the output file. Not for production use.
"""
import socketserver
import sys
import threading

PORT = int(sys.argv[1])
OUT = sys.argv[2]
LOCK = threading.Lock()


class Handler(socketserver.StreamRequestHandler):
    def reply(self, text):
        self.wfile.write((text + "\r\n").encode())
        self.wfile.flush()

    def handle(self):
        self.reply("220 sink ESMTP")
        rcpts = []
        while True:
            line = self.rfile.readline()
            if not line:
                return
            cmd = line.decode("utf-8", "replace").strip()
            up = cmd.upper()
            if up.startswith(("EHLO", "HELO")):
                self.reply("250 sink")
            elif up.startswith("MAIL FROM:"):
                rcpts = []
                self.reply("250 ok")
            elif up.startswith("RCPT TO:"):
                rcpts.append(cmd[8:].strip())
                self.reply("250 ok")
            elif up == "DATA":
                self.reply("354 end with <CRLF>.<CRLF>")
                body = []
                while True:
                    l = self.rfile.readline()
                    if not l or l == b".\r\n":
                        break
                    body.append(l.decode("utf-8", "replace"))
                with LOCK, open(OUT, "a", encoding="utf-8") as f:
                    f.write("=== MESSAGE rcpt=%s\n%s\n" % (",".join(rcpts), "".join(body)))
                self.reply("250 queued")
            elif up == "QUIT":
                self.reply("221 bye")
                return
            else:
                self.reply("250 ok")


class Server(socketserver.ThreadingTCPServer):
    allow_reuse_address = True
    daemon_threads = True


with Server(("127.0.0.1", PORT), Handler) as srv:
    srv.serve_forever()
