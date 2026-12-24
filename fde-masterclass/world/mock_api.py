"""Local-only mock REST service for integration exercises.
Run: python world/mock_api.py --port 8765. Binds ONLY to 127.0.0.1.
Test controls: X-Test-Flake: N returns N transient 503s per client token;
?version=v2 renames amount_minor to amount_cents (schema drift fixture).
"""
from __future__ import annotations
import argparse, json, time
from http.server import BaseHTTPRequestHandler, HTTPServer
from urllib.parse import urlparse, parse_qs

ROWS = [
 {'id':'pay-1','invoice_id':'INV-1001','amount_minor':125050,'currency':'EUR'},
 {'id':'pay-2','invoice_id':'INV-1003','amount_minor':899,'currency':'USD'},
 {'id':'pay-3','invoice_id':'INV-1003','amount_minor':100,'currency':'USD'},
 {'id':'pay-4','invoice_id':'INV-9999','amount_minor':500,'currency':'USD'},
]
FAILURES: dict[str,int] = {}
class Handler(BaseHTTPRequestHandler):
    server_version = 'FDETrainingMock/1'
    def log_message(self, fmt, *args):
        print(json.dumps({'event':'http_access','client':self.client_address[0],'message':fmt % args}))
    def _send(self, code, data, headers=None):
        raw=json.dumps(data).encode(); self.send_response(code); self.send_header('Content-Type','application/json'); self.send_header('Content-Length',str(len(raw)))
        for k,v in (headers or {}).items(): self.send_header(k,v)
        self.end_headers(); self.wfile.write(raw)
    def do_GET(self):
        if self.client_address[0] not in ('127.0.0.1','::1'):
            return self._send(403,{'error':'localhost_only'})
        if self.path.startswith('/health'):
            return self._send(200,{'status':'ok'})
        if self.path.startswith('/v1/payments'):
            if self.headers.get('Authorization') != 'Bearer training-token':
                return self._send(401,{'error':'unauthorized'})
            key=self.headers.get('X-Client-Id','anonymous')
            fail=int(self.headers.get('X-Test-Flake','0'))
            if FAILURES.get(key,0)<fail:
                FAILURES[key]=FAILURES.get(key,0)+1
                return self._send(503,{'error':'temporary_unavailable'}, {'Retry-After':'0'})
            q=parse_qs(urlparse(self.path).query); page=max(1,int(q.get('page',['1'])[0])); size=min(2,max(1,int(q.get('page_size',['2'])[0])))
            start=(page-1)*size; rows=ROWS[start:start+size]
            if q.get('version',['v1'])[0]=='v2':
                rows=[{('amount_cents' if k=='amount_minor' else k):v for k,v in r.items()} for r in rows]
            next_page=page+1 if start+size<len(ROWS) else None
            return self._send(200,{'items':rows,'next_page':next_page,'schema_version':q.get('version',['v1'])[0]}, {'X-RateLimit-Remaining':'9'})
        return self._send(404,{'error':'not_found'})

def main():
    ap=argparse.ArgumentParser(); ap.add_argument('--port',type=int,default=8765); args=ap.parse_args()
    print(f'Mock API listening on http://127.0.0.1:{args.port} (localhost only)')
    HTTPServer(('127.0.0.1',args.port),Handler).serve_forever()
if __name__=='__main__': main()
