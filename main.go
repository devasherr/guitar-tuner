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
	minLag := int(sampleRate) / 1000
	maxLag := int(sampleRate) / 82 //  lowerst note around E2

	bestLag := minLag
	maxCorrelation := 0.0

	for lag := minLag; lag < maxLag; lag++ {
		correlation := 0.0

		for i := 0; i < len(samples)-lag; i++ {
			correlation += float64(samples[i]) * float64(samples[i+lag])
		}

		if correlation > maxCorrelation {
			bestLag = lag
			maxCorrelation = correlation
		}
	}

	return sampleRate / float64(bestLag)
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
