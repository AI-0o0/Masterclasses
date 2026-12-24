"""Calculate an LLM scenario from explicit assumed inputs; no provider calls."""
import json
from pathlib import Path

def calculate(scenario:dict)->dict:
    calls=scenario["calls"]; prompt=scenario["prompt_tokens_per_call"]
    completion=scenario["completion_tokens_per_call"]; rate=scenario["assumed_blended_price_per_million"]
    if any(not isinstance(v,int) or v<0 for v in (calls,prompt,completion)) or rate<0:
        raise ValueError("calls and token inputs must be non-negative integers; rate must be non-negative")
    input_total=calls*prompt; output_total=calls*completion; total=input_total+output_total
    return {"input_tokens":input_total,"output_tokens":output_total,"total_tokens":total,
            "assumed_cost":total/1_000_000*rate,"provider_price_claim":False}

def main()->None:
    scenario=json.loads((Path(__file__).with_name("scenario.json")).read_text(encoding="utf-8"))
    result=calculate(scenario)
    print(f"Assumed token volume: input={result['input_tokens']} output={result['output_tokens']} total={result['total_tokens']}")
    print(f"Assumed scenario cost: {result['assumed_cost']:.6f} {scenario['currency_label']}")

if __name__=="__main__": main()
