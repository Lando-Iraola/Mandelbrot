package main

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
)

func main() {
	asd := mand(1080, 1920)
	i := image.NewRGBA(image.Rectangle{Min: image.Point{X: 0, Y: 0}, Max: image.Point{X: 1920, Y: 1080}})
	for r := range len(asd) {
		for c := range len(asd[r]) {
			if asd[r][c] == 1 {
				i.Pix[(r*(len(asd[0]))+c)*4+0] = 255
				i.Pix[(r*(len(asd[0]))+c)*4+1] = 255
				i.Pix[(r*(len(asd[0]))+c)*4+2] = 255
			} else {
				i.Pix[(r*(len(asd[0]))+c)*4+0] = 0
				i.Pix[(r*(len(asd[0]))+c)*4+1] = 0
				i.Pix[(r*(len(asd[0]))+c)*4+2] = 0
			}
			i.Pix[(r*(len(asd[0]))+c)*4+3] = 255
		}
	}
	f, err := os.Create("./black.png")
	if err != nil {
		return
	}
	defer f.Close()
	png.Encode(f, i)

	fmt.Println(asd)

}

func mand(rows, cols int) [][]float64 {
	image := make([][]float64, rows)
	for i := range image {
		image[i] = make([]float64, cols)
	}

	const heightMax float64 = 2.4
	const centerW = -0.5
	const centerV = 0
	const bottom = centerV - (heightMax / 2)
	const top = centerV + (heightMax / 2)
	var aspectRatio float64 = float64(cols) / float64(rows)
	var mathWindowWith float64 = heightMax * aspectRatio
	var left = centerW - (mathWindowWith / 2)
	var right = centerW + (mathWindowWith / 2)

	for r := range rows {
		for c := range cols {
			var horizontal float64 = left + (float64(c)/float64(cols))*(right-left)
			var vertical float64 = bottom + (float64(r)/float64(rows))*(top-bottom)
			var zr float64 = 0
			var zi float64 = 0
			for n := range 200 {
				zrn := math.Pow(zr, 2) - math.Pow(zi, 2) + horizontal
				zi = 2*zr*zi + vertical
				zr = zrn

				if math.Pow(zr, 2)+math.Pow(zi, 2) > 4 {
					image[r][c] = 0
					break
				}
				if n == 199 {
					image[r][c] = 1
					break
				}
			}
		}
	}

	return image
}
