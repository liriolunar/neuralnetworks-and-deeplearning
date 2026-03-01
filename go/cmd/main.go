package main

import (
	nn "github.com/luiztapioca/neuralnetworks-and-deeplearning/neuralnetwork"
)

func main() {
	nn.NewNetwork([]uint64{2, 2}).ToString()
}
