#!/usr/bin/env python3
import pathlib, sys
ROOT = pathlib.Path(__file__).resolve().parents[1]
def validate(root=ROOT):
    errs = []
    for env in ("dev", "test", "preprod", "prod"):
        p = root / "envs" / env / "main.tf"
        if not p.is_file():
            errs.append(f"missing {p}")
            continue
        t = p.read_text()
        if 'project = "consent"' not in t or "0.0.0.0/0" in t:
            errs.append(f"invalid {p}")
    return errs
if __name__ == "__main__":
    e = validate()
    if e:
        print(e, file=sys.stderr); sys.exit(1)
    print("OK: Consent IaC stacks verified.")
