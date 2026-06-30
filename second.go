package main

import (
	"fmt"
	"math"
	"math/rand/v2"
)

func main() {
	experiments := 1000_000
	total := 0
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	for range experiments {
		sum := 0.0
		time := 0

		for sum <= 1.0 {
			sum += rng.Float64()
			time++
		}
		total += time
	}

	e_cal := float64(total) / float64(experiments)
	fmt.Printf("e estimated = %.8f\n", e_cal)
	fmt.Printf("e actual = %.8f\n", math.E)
	e_err := (math.Abs(e_cal-math.E) / math.E) * 100
	fmt.Printf("error %% = %.8f%%\n", e_err)

}
