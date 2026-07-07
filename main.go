package main

import (
	"fmt"

	"github.com/gordonklaus/portaudio"
)

const sampleRate float64 = 44100

func convertToNote(freq int32) {}

func detectPitch(samples []int32, sampleRate float64) float64 {
	return 0
}

func main() {
	portaudio.Initialize()
	defer portaudio.Terminate()

	buf := make([]int32, 4096)
	stream, err := portaudio.OpenDefaultStream(
		1,
		0,
		sampleRate,
		len(buf),
		&buf,
	)

	if err != nil {
		panic(err)
	}

	stream.Start()
	defer stream.Stop()

	for {
		if err := stream.Read(); err != nil {
			panic(err)
		}

		freq := detectPitch(buf, sampleRate)
		fmt.Println("freq: ", freq)
	}
}
