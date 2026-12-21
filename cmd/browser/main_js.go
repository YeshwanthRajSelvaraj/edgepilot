//go:build js && wasm

package main

import (
	"encoding/json"
	"github.com/YeshwanthRajSelvaraj/edgepilot/planner"
	"syscall/js"
)

func main() {
	js.Global().Set("planBatch", js.FuncOf(func(this js.Value, args []js.Value) any {
		var in planner.Input
		if err := json.Unmarshal([]byte(args[0].String()), &in); err != nil {
			return "null"
		}
		p, err := planner.Solve(in)
		if err != nil {
			return "null"
		}
		b, _ := json.Marshal(p)
		return string(b)
	}))
	select {}
}
