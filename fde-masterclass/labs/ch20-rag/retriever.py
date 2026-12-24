"""Deterministic lexical retrieval over the synthetic document corpus."""
import hashlib
import re
from pathlib import Path
ROOT=Path(__file__).resolve().parents[2]
CORPUS=ROOT/"world/generated/corpus"
DOCS={"invoice_policy.txt":{"roles":{"finance"},"version":"v1","fresh":True},
      "exception_guide.txt":{"roles":{"finance","support"},"version":"v1","fresh":True},
      "ocr_scan_noisy.txt":{"roles":{"finance"},"version":"v1","fresh":False},
      "untrusted_note.txt":{"roles":set(),"version":"v1","fresh":True}}

def tokens(text:str)->set[str]: return set(re.findall(r"[a-z0-9-]+",text.casefold()))

def chunk_documents(corpus:Path=CORPUS)->list[dict]:
    chunks=[]
    for name,meta in sorted(DOCS.items()):
        text=(corpus/name).read_text(encoding="utf-8")
        start=0
        for part in text.splitlines(keepends=True):
            value=part.strip()
            if value:
                chunks.append({"chunk_id":f"{name}:{start}","document_id":name,"start":start,
                               "end":start+len(part.rstrip("\r\n")),"text":value,
                               "roles":meta["roles"],"version":meta["version"],"fresh":meta["fresh"]})
            start+=len(part)
    return chunks

def retrieve(query:str,role:str,*,corpus:Path=CORPUS,allow_stale:bool=False,limit:int=3)->list[dict]:
    q=tokens(query); ranked=[]
    for chunk in chunk_documents(corpus):
        if role not in chunk["roles"] or (not chunk["fresh"] and not allow_stale): continue
        score=len(q & tokens(chunk["text"]))
        if score: ranked.append((score,chunk))
    ranked.sort(key=lambda item:(-item[0],item[1]["document_id"],item[1]["start"]))
    return [{**chunk,"score":score} for score,chunk in ranked[:limit]]

def valid_citations(ids:list[str],evidence:list[dict],role:str)->bool:
    allowed={item["chunk_id"] for item in evidence if role in item["roles"] and item["fresh"]}
    return bool(ids) and set(ids).issubset(allowed)

def source_hashes(corpus:Path=CORPUS)->dict[str,str]:
    return {name:hashlib.sha256((corpus/name).read_bytes()).hexdigest() for name in sorted(DOCS)}

def demo()->None:
    results=retrieve("Who approves an adjustment?", "finance")
    cited=results[0]["chunk_id"] if results else "none"
    support=retrieve("Who approves an adjustment?", "support")
    print(f"Retrieval demo: finance_results={len(results)} support_results={len(support)}")
    print(f"Citation check: valid={valid_citations([cited],results,'finance')} citation={cited}")
    print("Injection boundary: retrieved text has no tool authority")

if __name__=="__main__": demo()
