// Package still is the module that never tells: what every other module has to beat.
package still

// Module scores every text 0.
type Module struct{}

func (Module) Name() string { return "still" }

func (Module) Score(string) float64 { return 0 }
