package main

import (
	nn "github.com/luiztapioca/neuralnetworks-and-deeplearning/neuralnetwork"
)

func main() {
	nn.NewNetwork([]int{1, 2, 3}).FeedForward(1.0)
}
