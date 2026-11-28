package main

import (
	"image"
	_ "image/jpeg"
	_ "image/png"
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
	startServer()
}
