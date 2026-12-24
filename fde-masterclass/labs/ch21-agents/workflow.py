"""Deterministic bounded workflow simulator with synthetic in-memory tools."""
class Workflow:
    def __init__(self, max_steps=3, run_id='fixture-run'):
        self.run_id = run_id
        if max_steps < 1: raise ValueError("max_steps must be positive")
        self.max_steps=max_steps; self.steps=0; self.state="ready"; self.evidence=[]; self.actions=set()
    def step(self, evidence_id):
        if self.state in {"complete","incomplete","effect-simulated"}: return {"error":"terminal-state"}
        if self.steps >= self.max_steps:
            self.state="incomplete"; return {"error":"budget-exhausted"}
        self.steps+=1
        if evidence_id not in {"INV-1","PAY-1"}:
            self.state="incomplete"; return {"error":"unknown-evidence"}
        self.evidence.append(evidence_id)
        if "INV-1" in self.evidence and "PAY-1" in self.evidence: self.state="complete"
        else: self.state="collecting"
        return {"result":self.state}
    def proposal(self, action_id):
        if self.state != 'complete' or not isinstance(action_id, str) or not action_id.strip():
            return None
        return (self.run_id, action_id, 'mark-reviewed', tuple(self.evidence))

    def simulate_action(self, action_id, *, approved=None):
        if not isinstance(action_id, str): return {"error":"invalid-action"}
        if action_id in self.actions: return {"error":"duplicate-action"}
        proposal = self.proposal(action_id)
        if proposal is None or approved != proposal: return {"error":"approval-required"}
        self.actions.add(action_id); self.state="effect-simulated"
        return {"result":"simulated"}

def demo():
    w=Workflow(max_steps=2); w.step("INV-1"); w.step("PAY-1")
    approval=w.proposal("A-1")
    blocked=w.simulate_action("A-1"); done=w.simulate_action("A-1",approved=approval)
    repeated=w.simulate_action("A-1",approved=approval)
    exhausted=Workflow(max_steps=1); exhausted.step("INV-1"); out=exhausted.step("PAY-1")
    print(f"Workflow: state={w.state}, steps={w.steps}, evidence={len(w.evidence)}")
    print(f"Action gate: blocked={blocked['error']}, approved={done['result']}, replay={repeated['error']}")
    print(f"Budget: state={exhausted.state}, next={out['error']}")

if __name__=="__main__": demo()
