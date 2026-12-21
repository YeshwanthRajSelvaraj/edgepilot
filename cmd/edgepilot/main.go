package main

import (
	"encoding/json"
	"github.com/YeshwanthRajSelvaraj/edgepilot/planner"
	"io"
	"log"
	"os"
)

func main() {
	dec := json.NewDecoder(os.Stdin)
	dec.DisallowUnknownFields()
	var input planner.Input
	if err := dec.Decode(&input); err != nil {
		log.Fatal(err)
	}
	if dec.Decode(new(any)) != io.EOF {
		log.Fatal("expected a single input")
	}
	p, err := planner.Solve(input)
	if err != nil {
		log.Fatal(err)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err = enc.Encode(p); err != nil {
		log.Fatal(err)
	}
}
