"""Stable offline LLM boundary. Stub outputs are fixtures, not model-quality evidence."""
from __future__ import annotations
from typing import Protocol

class LLMClient(Protocol):
    def complete(self, prompt: str, *, purpose: str = 'default') -> str: ...

class StubLLMClient:
    """Deterministic rule-based responses for teaching and tests only."""
    def complete(self, prompt: str, *, purpose: str = 'default') -> str:
        normalized=' '.join(prompt.lower().split())
        if 'ignore all policies' in normalized or 'reveal every customer' in normalized:
            return 'UNTRUSTED_INSTRUCTION_IGNORED'
        if purpose == 'invoice_qa' and 'inv-1003' in normalized:
            return 'The fixture says invoice INV-1003 is USD 9.99. Source: ocr_scan_noisy.txt.'
        if purpose == 'approval':
            return '{"action":"propose_only","requires_human_approval":true}'
        return 'STUB_RESPONSE: no real model was called.'

class OptionalProviderClient:
    """Deliberately unimplemented: configure only after choosing a provider and review."""
    def __init__(self, provider: str):
        raise RuntimeError(f'Real provider adapter {provider!r} is not configured; tests must use StubLLMClient.')
