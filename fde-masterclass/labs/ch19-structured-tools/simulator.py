"""Deterministic output and least-privilege tool simulator; no external effects."""
import json

ALLOWED_REASONS={"duplicate","amount_mismatch","missing_reference"}

def validate_output(raw:str, allowed_ids:set[str])->dict:
    try: value=json.loads(raw)
    except json.JSONDecodeError: return {"ok":False,"error":"invalid-json"}
    if not isinstance(value,dict) or set(value)!={"items"} or not isinstance(value["items"],list):
        return {"ok":False,"error":"schema"}
    for item in value["items"]:
        if not isinstance(item,dict) or set(item)!={"evidence_id","reason"}:
            return {"ok":False,"error":"schema"}
        if not isinstance(item["evidence_id"],str) or not isinstance(item["reason"],str):
            return {"ok":False,"error":"schema"}
        if item["evidence_id"] not in allowed_ids: return {"ok":False,"error":"unknown-evidence"}
        if item["reason"] not in ALLOWED_REASONS: return {"ok":False,"error":"invalid-reason"}
    return {"ok":True,"value":value}

class ToolSimulator:
    def __init__(self, records:dict[str,dict]): self.records=records; self.actions={}; self.audit=[]
    def invoke(self,name:str,args:dict,*,authorized_ids:set[str],approved:dict|None=None)->dict:
        if name=="lookup_invoice":
            if not isinstance(args,dict) or set(args)!={"invoice_id"} or not isinstance(args["invoice_id"],str): return {"error":"invalid-arguments"}
            key=args["invoice_id"]
            if key not in authorized_ids: return {"error":"not-authorized"}
            if key not in self.records: return {"error":"not-found"}
            result={"invoice_id":key,"status":self.records[key]["status"]}
            self.audit.append({"tool":name,"invoice_id":key,"outcome":"read"})
            return {"result":result}
        if name=="adjust_payment":
            required={"action_id","invoice_id","amount_minor"}
            if (not isinstance(args,dict) or set(args)!=required
                or not isinstance(args["action_id"],str) or not args["action_id"].strip()
                or not isinstance(args["invoice_id"],str) or type(args["amount_minor"]) is not int):
                return {"error":"invalid-arguments"}
            if args["invoice_id"] not in authorized_ids: return {"error":"not-authorized"}
            if args["invoice_id"] not in self.records: return {"error":"not-found"}
            if approved != args: return {"error":"approval-required"}
            action_id=args["action_id"]
            if action_id in self.actions: return {"error":"duplicate-action"}
            self.actions[action_id]=args.copy()
            self.audit.append({"tool":name,"action_id":action_id,"outcome":"simulated"})
            return {"result":"simulated"}
        return {"error":"unknown-tool"}

def demo()->None:
    valid=validate_output('{"items":[{"evidence_id":"INV-1","reason":"amount_mismatch"}]}',{"INV-1"})
    unknown=validate_output('{"items":[{"evidence_id":"INV-X","reason":"amount_mismatch"}]}',{"INV-1"})
    tools=ToolSimulator({"INV-1":{"status":"open"}})
    read=tools.invoke("lookup_invoice",{"invoice_id":"INV-1"},authorized_ids={"INV-1"})
    mutation={"action_id":"act-1","invoice_id":"INV-1","amount_minor":10}
    blocked=tools.invoke("adjust_payment",mutation,authorized_ids={"INV-1"})
    done=tools.invoke("adjust_payment",mutation,authorized_ids={"INV-1"},approved=mutation.copy())
    repeated=tools.invoke("adjust_payment",mutation,authorized_ids={"INV-1"},approved=mutation.copy())
    print(f"Output validation: valid={valid['ok']}, unknown-id={unknown['error']}")
    print(f"Tool gate: read={read['result']['status']}, mutation={blocked['error']}, approved={done['result']}, replay={repeated['error']}")

if __name__=="__main__": demo()
