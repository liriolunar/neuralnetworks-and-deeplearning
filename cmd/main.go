package main

import (
	"fmt"

	"github.com/neuralnetworks-and-deeplearning/machinelearning"
)

func main() {
	inputs := []float64{0.0, 2.2, 1.1}
	weights := []float64{0.1, 0.5, 1.0}
	bias := 3.0

	p := machinelearning.NewPerceptron(inputs, weights, bias)

	fmt.Println(p.Activate())
}
