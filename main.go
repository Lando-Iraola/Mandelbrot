package main

import (
	"fmt"
	"math"
	"os"

	term "golang.org/x/term"
)

func main() {
	width, height, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return
	}
	asd := mand(height, width)
	for r := range len(asd) {
		text := ""
		for c := range len(asd[0]) {
			if asd[r][c] == 0 {
				text += " "
			} else {
				text += "#"
			}
		}
		fmt.Println(text)
	}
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
	var aspectRatio float64 = (float64(cols) / float64(rows)) * 2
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
