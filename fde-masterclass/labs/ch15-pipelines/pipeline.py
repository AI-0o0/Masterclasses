"""Deterministic in-memory incremental pipeline model for Chapter 15."""
from dataclasses import dataclass, field

@dataclass
class Pipeline:
    checkpoint: int = 0
    max_event_time: int | None = None
    applied: dict[str,int] = field(default_factory=dict)
    runs: list[dict] = field(default_factory=list)

    def process(self, events: list[dict], *, validation_ok: bool = True) -> dict:
        run_id=f"run-{len(self.runs)+1:03d}"
        pending=[event for event in events if event["offset"]>self.checkpoint]
        late=[e["event_id"] for e in pending
              if self.max_event_time is not None and e["event_time"]<self.max_event_time]
        if not validation_ok:
            run={"run_id":run_id,"status":"failed-validation","checkpoint":self.checkpoint,"applied":0}
            self.runs.append(run); return run
        staged=dict(self.applied)
        new_count=0
        for event in pending:
            event_id=event["event_id"]
            if event_id in staged:
                if staged[event_id]!=event["amount_minor"]:
                    run={"run_id":run_id,"status":"conflicting-event-id",
                         "checkpoint":self.checkpoint,"applied":0,"event_id":event_id}
                    self.runs.append(run); return run
                continue
            staged[event_id]=event["amount_minor"]
            new_count+=1
        self.applied=staged
        if pending: self.checkpoint=max(self.checkpoint,max(e["offset"] for e in pending))
        if pending:
            latest=max(e["event_time"] for e in pending)
            self.max_event_time=latest if self.max_event_time is None else max(self.max_event_time,latest)
        run={"run_id":run_id,"status":"late-event-included" if late else "success",
             "checkpoint":self.checkpoint,"applied":new_count,"late_ids":late}
        self.runs.append(run); return run

    def alerts(self, *, now: int, last_validated: int, expected_run_missing: bool) -> list[str]:
        alerts=[]
        if self.runs and self.runs[-1]["status"]=="failed-validation": alerts.append("failed-run")
        if now-last_validated>10: alerts.append("stale-data")
        if expected_run_missing: alerts.append("missing-expected-run")
        return alerts

def demo()->None:
    pipeline=Pipeline()
    first=pipeline.process([{"event_id":"e1","offset":1,"event_time":10,"amount_minor":1250}])
    replay=pipeline.process([{"event_id":"e1","offset":1,"event_time":10,"amount_minor":1250}])
    late=pipeline.process([{"event_id":"e2","offset":2,"event_time":9,"amount_minor":100}])
    print(f"Incremental demo: checkpoint={pipeline.checkpoint}, unique_events={len(pipeline.applied)}")
    print(f"Late-event demo: status={late['status']}, event_ids={late['late_ids']}")
    print(f"Replay demo: stored_event_ids={len(pipeline.applied)}, replay_applied={replay['applied']}")

if __name__=="__main__": demo()
