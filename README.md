# EdgePilot

**[Run the placement lab](https://yeshwanthrajselvaraj.github.io/edgepilot/)** | [Go planner](planner/planner.go) | [Kubernetes adapter](snapshot.py) | [Benchmarks](bench.txt)

An offline planner for answering a deployment question: which workloads still meet their latency budgets if a nearby node becomes unavailable? A Python adapter converts annotated Kubernetes JSON into a capacity snapshot. A deterministic Go scheduler evaluates it locally or in the browser using WebAssembly.

**Experiment:** Keep all three sample nodes online and switch from low latency to low cost. Both policies place eight jobs. Modeled hourly CPU cost falls from $0.4800 to $0.2725. Disable the edge node and inspect the jobs left pending. Prices and network delays are illustrative inputs.

## Preview from a fresh clone

Use Git and Python 3.8+ for this local preview. Substitute `python3` or `py` if needed.

```sh
git clone https://github.com/YeshwanthRajSelvaraj/edgepilot.git
cd edgepilot
python -m http.server 8791 --bind 127.0.0.1 --directory docs
```

Open [localhost:8791](http://127.0.0.1:8791/). Disable the edge node and check which workloads become pending. The included `plan.wasm` runs the Go planner over `input.json` with no cluster access. Stop the preview with Ctrl+C.

## Architecture

```mermaid
flowchart LR
    N[Annotated Node list] --> A[Python snapshot adapter]
    P[Pod list] --> A
    A --> S[Available resources and jobs]
    S --> G[Go placement engine]
    G --> J[CLI JSON plan]
    G --> W[WebAssembly lab]
```

Jobs run in descending priority order, then by the tightest latency limit and finally name. The planner checks a node's labels, RTT, CPU and memory in that order. Rejection counts record the first failed check for each node.

```mermaid
flowchart TD
    A[Next job] --> B[Filter feasible nodes]
    B --> C{Any fit?}
    C -->|No| D[Pending with rejection counts]
    C -->|Yes| E[Minimize weighted score]
    E --> F[Reserve CPU and memory]
    D --> G[Record decision]
    F --> G
```

A feasible node's score is `weight * rate + (100 - weight) * RTT`. The lowest score wins, with ties broken by name. Rate is in thousandths of a dollar per core-hour and RTT in milliseconds. This is a linear preference over the supplied units. Change the units and the trade-off changes. CPU in millicores multiplied by rate yields millionths of a dollar per hour.

## Run without a cluster

Go 1.26.4 and Python 3.10+ are sufficient. No third-party packages or cluster credentials are required.

```sh
python snapshot.py examples/nodes.json examples/pods.json > input.json
go run ./cmd/edgepilot < input.json
python -m unittest
go test ./...
go test ./planner -bench=Benchmark -benchmem -count=3
```

The adapter accepts Kubernetes-style lists like [nodes.json](examples/nodes.json) and [pods.json](examples/pods.json). Annotate nodes with `edgepilot.dev/rtt-ms` and `edgepilot.dev/rate`, and unscheduled pods with `edgepilot.dev/max-ms`. It subtracts assigned, nonterminal pod requests from ready, untainted, schedulable nodes. CPU must be integer cores or millicores and memory must be integer Mi or Gi.

To rebuild the lab in a POSIX shell:

```sh
python snapshot.py examples/nodes.json examples/pods.json > docs/input.json
GOOS=js GOARCH=wasm go build -trimpath -o docs/plan.wasm ./cmd/browser
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" docs/
python -m http.server 8791 --bind 127.0.0.1 --directory docs
```

Open [localhost:8791](http://127.0.0.1:8791). The runtime helper uses the [Go license](docs/GO-LICENSE.txt).

## Benchmark

Median of three Go benchmark runs per cluster size on Windows amd64, Intel Core i5-1135G7. One operation places a batch of 1,000 synthetic jobs, including sorting, feasibility checks, scoring and allocation of result records. JSON parsing, the Python adapter and network requests are excluded.

| Nodes | Median per batch | Range |
| ---: | ---: | ---: |
| 10 | 2.07 ms | 1.84-2.34 ms |
| 100 | 6.09 ms | 4.10-8.35 ms |
| 500 | 18.31 ms | 12.70-18.63 ms |

See the [benchmark fixture](planner/planner_test.go) and [raw output](bench.txt). With bounded label counts the planner takes O(J log J + JN) time for J jobs and N nodes.

## Limits

This is a read-only what-if tool. It never binds pods, reads a kubeconfig or contacts a cluster. It models a subset of Kubernetes scheduling, skips tainted nodes and rejects several unsupported constraints such as affinity and init containers. It does not model storage topology, preemption, live contention or all admission rules. Greedy decisions can leave a later job pending even when another arrangement would fit. Review placements before using them to inform operational decisions.

---

If you find this project useful, please consider giving it a ⭐ star!
