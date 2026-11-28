package main

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
)

func getBrightness(img image.Image, x, y int) uint8 {
	r, g, b, _ := img.At(x, y).RGBA()
	gray := (299*r + 587*g + 114*b) / 1000
	return uint8(gray >> 8)
}

func imageToMatrix(img image.Image) [][]uint8 {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	matrix := make([][]uint8, height)

	for y := 0; y < height; y++ {
		matrix[y] = make([]uint8, width)

		for x := 0; x < width; x++ {
			px := bounds.Min.X + x
			py := bounds.Min.Y + y

			matrix[y][x] = getBrightness(img, px, py)
		}
	}

	return matrix
}

func main() {
	file, err := os.Open("ajit.jpg")
	if err != nil {
		fmt.Println("Error opening the image:", err)
		return
	}
	defer file.Close()

	img, format, err := image.Decode(file)
	if err != nil {
		fmt.Println("Error decoding the image:", err)
		return
	}

	fmt.Println("Image format:", format)

	matrix := imageToMatrix(img)

	width := len(matrix[0])
	height := len(matrix)

	fmt.Println("Matrix created successfully!")
	fmt.Println("Total pixels stored:", width*height)

	ramp := " .:-=+*#%@"
	previewWidth := 40
	previewHeight := 20

	fmt.Println("\nASCII Preview:")

	for y := 0; y < previewHeight; y++ {
		for x := 0; x < previewWidth; x++ {
			sampleX := x * width / previewWidth
			sampleY := y * height / previewHeight

			brightness := matrix[sampleY][sampleX]
			index := int(brightness) * (len(ramp) - 1) / 255

			fmt.Printf("%c", ramp[index])
		}
		fmt.Println()
	}

	//testsample(matrix, 10000, 20000, 0.05)
	startServer()
}
