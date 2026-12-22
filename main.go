package main

import (
	"math"

	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

type Game struct{}

func (g *Game) Update() error {
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	ebitenutil.DebugPrint(screen, "Hello, World!")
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
