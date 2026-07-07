package main

import (
	"fmt"
	"math"

	"github.com/gordonklaus/portaudio"
)

const sampleRate float64 = 44100

func convertToNote(freq float64) {
	val := math.Round(69 + 12*math.Log2(freq/440.0))
	notes := []string{
		"C", "C#", "D", "D#", "E", "F",
		"F#", "G", "G#", "A", "A#", "B",
	}

	note := notes[int(val)%12]
	octave := int(val)/12 - 1
	fmt.Printf("%s%d\n", note, octave)
}

func detectPitch(samples []int32, sampleRate float64) float64 {
	return 110.25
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
		convertToNote(freq)
	}
}
