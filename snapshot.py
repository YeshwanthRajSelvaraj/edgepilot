"""Convert annotated node and pod lists to a planner input. Never contacts a cluster."""
import json
import re
import sys


def units(value, cpu):
    match = re.fullmatch(r"(\d+)([A-Za-z]*)", str(value))
    scales = {"m": 1, "": 1000} if cpu else {"Mi": 1, "Gi": 1024}
    if not match or match[2] not in scales:
        raise ValueError(f"unsupported quantity {value}")
    return int(match[1]) * scales[match[2]]


def build(nodes, pods):
    by_name = {}
    jobs = []
    for n in nodes["items"]:
        meta, status = n["metadata"], n["status"]
        spec = n.get("spec", {})
        ready = any(c["type"] == "Ready" and c["status"] == "True"
                    for c in status.get("conditions", []))
        if not ready or spec.get("unschedulable") or spec.get("taints"):
            continue
        if meta["name"] in by_name:
            raise ValueError("duplicate node")
        ann, cap = meta["annotations"], status["allocatable"]
        by_name[meta["name"]] = dict(Name=meta["name"], Labels=meta.get("labels", {}),
                                    CPU=units(cap["cpu"], True), Memory=units(cap["memory"], False),
                                    RTT=int(ann["edgepilot.dev/rtt-ms"]), Rate=int(ann["edgepilot.dev/rate"]))
    for pod in pods["items"]:
        if pod.get("status", {}).get("phase") in ("Failed", "Succeeded"):
            continue
        spec, meta = pod["spec"], pod["metadata"]
        assigned = spec.get("nodeName")
        if assigned and assigned not in by_name:
            continue
        for key in ("initContainers", "overhead", "affinity", "topologySpreadConstraints", "resources"):
            if spec.get(key):
                raise ValueError(f"unsupported pod field {key}")
        cpu = memory = 0
        for container in spec["containers"]:
            req = container["resources"]["requests"]
            if set(req) != {"cpu", "memory"}:
                raise ValueError("only explicit CPU and memory requests supported")
            cpu += units(req["cpu"], True)
            memory += units(req["memory"], False)
        if assigned:
            by_name[assigned]["CPU"] -= cpu
            by_name[assigned]["Memory"] -= memory
        else:
            name = meta.get("namespace", "default") + "/" + meta["name"]
            jobs.append(dict(Name=name, CPU=cpu, Memory=memory, Priority=spec.get("priority", 0),
                             MaxRTT=int(meta["annotations"]["edgepilot.dev/max-ms"]),
                             Selector=spec.get("nodeSelector", {})))
    return dict(Nodes=list(by_name.values()), Jobs=jobs, CostWeight=50)


if __name__ == "__main__":
    with open(sys.argv[1]) as nodes, open(sys.argv[2]) as pods:
        print(json.dumps(build(json.load(nodes), json.load(pods)), indent=2))
