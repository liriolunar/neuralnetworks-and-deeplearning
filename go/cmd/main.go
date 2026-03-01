package main

import (
	"fmt"

	god "github.com/luiztapioca/neuralnetworks-and-deeplearning/data"
)

func main() {
	// nn := nn.NewNetwork([]int{1, 2, 3})

	// for i := range nn.Biases {
	// 	god.Dot(nn.Biases[i], nn.Weights[i])
	// }

	arr := god.Dot([]float64{1, 2, 3}, [][]float64{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}})
	fmt.Println(arr)
}
