package main

import (
	"fmt"

	nn "github.com/luiztapioca/neuralnetworks-and-deeplearning/neuralnetwork"
)

func main() {
	fmt.Println(nn.NewNetwork([]int{30, 10, 3, 1}).String())
}
