package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
)

func testsample(matrix [][]uint8, minFrequency, maxFrequency, columnDuration float64) []byte {
	sampleRate := 44100
	width := len(matrix[0])
	height := len(matrix)

	maxWidth := 256
	maxHeight := 128

	scale := math.Min(
		float64(maxWidth)/float64(width),
		float64(maxHeight)/float64(height),
	)

	width = int(float64(width) * scale)
	height = int(float64(height) * scale)

	samplesPerColumn := int(float64(sampleRate) * columnDuration)
	totalSamples := width * samplesPerColumn

	var file bytes.Buffer

	dataSize := uint32(totalSamples * 2)

	file.Write([]byte("RIFF"))
	binary.Write(&file, binary.LittleEndian, uint32(36)+dataSize)
	file.Write([]byte("WAVE"))

	file.Write([]byte("fmt "))
	binary.Write(&file, binary.LittleEndian, uint32(16))
	binary.Write(&file, binary.LittleEndian, uint16(1))
	binary.Write(&file, binary.LittleEndian, uint16(1))
	binary.Write(&file, binary.LittleEndian, uint32(sampleRate))
	binary.Write(&file, binary.LittleEndian, uint32(sampleRate*2))
	binary.Write(&file, binary.LittleEndian, uint16(2))
	binary.Write(&file, binary.LittleEndian, uint16(16))

	file.Write([]byte("data"))
	binary.Write(&file, binary.LittleEndian, dataSize)

	for x := 0; x < width; x++ {
		for i := 0; i < samplesPerColumn; i++ {
			t := float64(x*samplesPerColumn+i) / float64(sampleRate)
			sample := 0.0

			for y := 0; y < height; y++ {
				sourceX := x * len(matrix[0]) / width
				sourceY := y * len(matrix) / height

				brightness := float64(matrix[sourceY][sourceX]) / 255.0
				if brightness < 0.1 {
					brightness = 0
				}

				frequency := maxFrequency - float64(y)*(maxFrequency-minFrequency)/float64(height-1)

				sample += brightness * math.Sin(2*math.Pi*frequency*t)
			}

			sample /= float64(height)
			value := int16(sample * 32767)

			binary.Write(&file, binary.LittleEndian, value)
		}
	}

	fmt.Println("Audio generated in memory!")

	return file.Bytes()
}
