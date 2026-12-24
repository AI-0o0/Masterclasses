# Chapter 20 lab: permission-aware lexical retrieval

Offline and deterministic over the generated synthetic corpus. The lab uses no model or vector store. Role and freshness metadata are instructional fixture configuration, not customer permissions. Retrieved text is never executed or sent to tools.

```bash
python labs/ch20-rag/retriever.py
python -m unittest discover -s labs/ch20-rag/tests -v
python labs/ch20-rag/check.py solutions/ch20
```

Acceptance: exact output matches `expected-output.txt`; tests cover stable provenance, permission/freshness filtering, citation validation, abstention, and source immutability. This validates only the local retrieval code, not generated answer quality.
