package audio

type AudioStream struct{}

func DetectPitch(samples []int32, sampleRate float64) float64 {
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
