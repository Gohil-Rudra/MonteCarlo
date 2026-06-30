package main

import (
	"fmt"
	"math"
	"math/rand"
)

func main() {
	a := -20.0
	b := 20.0
	fmt.Printf("Integration of gaussian between %.8f and %.8f is %.8f", a, b, MonteCarloIntegrator(gaussian, a, b, 1_000_000))
}

func gaussian(x float64) float64 {
	return math.Exp(-x * x)
}

func MonteCarloIntegrator(f func(float64) float64, a float64, b float64, n int) float64 {
	s := 0.0
	for range n {
		ui := rand.Float64()
		xi := a + (b-a)*ui
		s += f(xi)
	}
	return s * (b - a) / float64(n)
}
