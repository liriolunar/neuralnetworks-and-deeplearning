package main

import (
	god "github.com/luiztapioca/neuralnetworks-and-deeplearning/data"
)

func main() {
	god.Dot([]float64{1, 1, 1, 1},
		[][]float64{{1, 1, 1, 1},
			{1, 1, 1, 1},
			{1, 1, 1, 1},
			{1, 1, 1, 1}})
}
