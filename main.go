package main

import (
	"image"
	"image/color"
	"math"

	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

type Game struct{}

func (g *Game) Update() error {
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0xff, 0, 0, 0xff})
	width := screen.Bounds().Dx()
	height := screen.Bounds().Dy()
	mandelbrot := mand(width, height)
	i := image.NewRGBA(image.Rectangle{Min: image.Point{X: 0, Y: 0}, Max: image.Point{X: width, Y: height}})
	for r := range height {
		for c := range width {
			if mandelbrot[r*width+c] == 1 {
				i.Pix[(r*width+c)*4+0] = 255
				i.Pix[(r*width+c)*4+1] = 255
				i.Pix[(r*width+c)*4+2] = 255
			} else {
				i.Pix[(r*width+c)*4+0] = 0
				i.Pix[(r*width+c)*4+1] = 0
				i.Pix[(r*width+c)*4+2] = 0
			}
			i.Pix[(r*width+c)*4+3] = 255
		}
	}

	ei := ebiten.NewImageFromImage(i)
	screen.DrawImage(ei, nil)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 320, 240
}

func main() {
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Hello, World!")
	if err := ebiten.RunGame(&Game{}); err != nil {
		log.Fatal(err)
	}
}

func mand(width, height int) []int {
	mset := make([]int, width*height)

	const heightMax float64 = 2.4
	const centerW = -0.5
	const centerV = 0
	const bottom = centerV - (heightMax / 2)
	const top = centerV + (heightMax / 2)
	var aspectRatio float64 = float64(width) / float64(height)
	var mathWindowWith float64 = heightMax * aspectRatio
	var left = centerW - (mathWindowWith / 2)
	var right = centerW + (mathWindowWith / 2)

	for row := range height {
		for col := range width {
			var horizontal float64 = left + (float64(col)/float64(width-1))*(right-left)
			var vertical float64 = bottom + (float64(row)/float64(height-1))*(top-bottom)
			var zr float64 = 0
			var zi float64 = 0

			for n := range 200 {
				zrn := math.Pow(zr, 2) - math.Pow(zi, 2) + horizontal
				zi = 2*zr*zi + vertical
				zr = zrn
				if math.Pow(zr, 2)+math.Pow(zi, 2) > 4 {
					mset[row*width+col] = 0
					break
				}

				if n == 199 {
					mset[row*width+col] = 1
					break
				}
			}
		}
	}

	return mset
}
