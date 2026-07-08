package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/devasherr/tunner/audio"
	"github.com/devasherr/tunner/visual"
	"github.com/gordonklaus/portaudio"
)

const sampleRate float64 = 44100

func processInput() <-chan float64 {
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

	freqChannel := make(chan float64)

	go func() {
		stream.Start()
		defer stream.Stop()
		defer close(freqChannel)

		for {
			if err := stream.Read(); err != nil {
				panic(err)
			}

			freq := audio.DetectPitch(buf, sampleRate)
			freqChannel <- freq
		}
	}()

	return freqChannel
}

func main() {
	portaudio.Initialize()
	defer portaudio.Terminate()

	processInput()

	p := tea.NewProgram(visual.InitialModel(), tea.WithAltScreen())

	go func() {
		for reading := range processInput() {
			// only display guitar range frequencies (don't display noise)
			// checking after processing audio isn't really a good idea
			// TODO: check for noise before processing
			if reading < 50 || reading > 500 {
				continue
			}

			p.Send(visual.TuneMsg{
				Cents: reading,
			})
		}
	}()

	if _, err := p.Run(); err != nil {
		fmt.Println("error running tuner:", err)
		os.Exit(1)
	}
}
