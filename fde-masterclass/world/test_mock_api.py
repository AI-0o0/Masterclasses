import json, subprocess, sys, time, urllib.error, urllib.request
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1]

def request(url, headers=None):
    req=urllib.request.Request(url,headers=headers or {})
    try:
        with urllib.request.urlopen(req,timeout=3) as response:
            return response.status,json.loads(response.read())
    except urllib.error.HTTPError as e:
        return e.code,json.loads(e.read())

def main():
    port=18765
    proc=subprocess.Popen([sys.executable,str(ROOT/'world/mock_api.py'),'--port',str(port)],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
    try:
        for _ in range(50):
            try: request(f'http://127.0.0.1:{port}/health'); break
            except Exception: time.sleep(.05)
        base=f'http://127.0.0.1:{port}'
        code,_=request(base+'/v1/payments')
        assert code==401, f'expected 401 unauthenticated, got {code}'
        headers={'Authorization':'Bearer training-token','X-Client-Id':'check','X-Test-Flake':'1'}
        code,_=request(base+'/v1/payments',headers)
        assert code==503, f'expected first deterministic 503, got {code}'
        code,data=request(base+'/v1/payments?page=1&page_size=2',headers)
        assert code==200 and len(data['items'])==2 and data['next_page']==2
        code,data=request(base+'/v1/payments?page=1&page_size=2&version=v2',{'Authorization':'Bearer training-token','X-Client-Id':'drift'})
        assert 'amount_cents' in data['items'][0] and 'amount_minor' not in data['items'][0]
        print('Mock API test passed: auth gate, deterministic transient failure, pagination, v2 schema change')
        return 0
    finally:
        proc.terminate(); proc.wait(timeout=5)
if __name__=='__main__': sys.exit(main())
