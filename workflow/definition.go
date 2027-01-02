package workflow

import "slices"

type stage struct {
	name     string
	parallel bool
	steps    []Step
}

// Definition describes the ordered stages (sequential and parallel) of a workflow.
// A constructed Definition is safe for concurrent reuse across Engine.Execute calls
// as long as no further Step or Parallel calls mutate it.
type Definition struct {
	name   string
	stages []stage
}

// New creates a new workflow Definition with the given name.
func New(name string) *Definition {
	return &Definition{name: name}
}

// Name returns the workflow name.
func (d *Definition) Name() string {
	return d.name
}

// Step appends a sequential step to the workflow definition and returns the receiver
// for fluent chaining.
func (d *Definition) Step(s Step) *Definition {
	d.stages = append(d.stages, stage{
		name:     s.Name,
		parallel: false,
		steps:    []Step{s},
	})
	return d
}

// Parallel appends a parallel stage containing sub-steps that execute concurrently
// and returns the receiver for fluent chaining.
func (d *Definition) Parallel(name string, steps ...Step) *Definition {
	d.stages = append(d.stages, stage{
		name:     name,
		parallel: true,
		steps:    slices.Clone(steps),
	})
	return d
}
