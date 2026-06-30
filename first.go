package main

import (
	"fmt"
	"math"
	"math/rand/v2"
)

const points = 1000_000

func main() {
	fmt.Printf("Estimating pi with %d points\n\n", points)
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	success := 0
	for range points {
		x, y := randomPoint(rng)
		if x*x+y*y < 1 {
			success++
		}
	}
	pi := 4 * float64(success) / float64(points)
	error_p := math.Abs(math.Pi-pi) / math.Pi * 100
	fmt.Printf("Estimated PI value = %.8f\n", pi)
	fmt.Printf("Actual PI = %.8f\n", math.Pi)
	fmt.Printf("Error :%.8f", error_p)

}

func randomPoint(rng *rand.Rand) (float64, float64) {
	a := rng.Float64()*2 - 1
	b := rng.Float64()*2 - 1
	return a, b
}
