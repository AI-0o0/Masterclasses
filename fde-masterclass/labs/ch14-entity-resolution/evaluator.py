"""Deterministic labeled-pair entity-resolution metric evaluator."""
import json
from pathlib import Path

PAIRS = [
    {"id":"P1","score":0.95,"same_entity":True},
    {"id":"P2","score":0.82,"same_entity":True},
    {"id":"P3","score":0.90,"same_entity":False},
    {"id":"P4","score":0.65,"same_entity":True},
    {"id":"P5","score":0.40,"same_entity":False},
    {"id":"P6","score":0.75,"same_entity":False},
]

def evaluate(pairs: list[dict], threshold: float) -> dict:
    if not 0 <= threshold <= 1: raise ValueError("threshold must be in [0, 1]")
    tp=fp=fn=tn=0
    for pair in pairs:
        predicted=pair["score"] >= threshold; actual=pair["same_entity"]
        if predicted and actual: tp+=1
        elif predicted: fp+=1
        elif actual: fn+=1
        else: tn+=1
    precision=tp/(tp+fp) if tp+fp else None
    recall=tp/(tp+fn) if tp+fn else None
    return {"threshold":threshold,"tp":tp,"fp":fp,"fn":fn,"tn":tn,
            "precision":precision,"recall":recall}

def main() -> None:
    results=[evaluate(PAIRS,.70),evaluate(PAIRS,.90)]
    for row in results:
        print(f"threshold={row['threshold']:.2f} TP={row['tp']} FP={row['fp']} FN={row['fn']} TN={row['tn']} precision={row['precision']:.3f} recall={row['recall']:.3f}")

if __name__=="__main__": main()
