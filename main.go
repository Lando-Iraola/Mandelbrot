package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"runtime"
	"sync"

	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

type Game struct {
	limit          int
	centerWidth    float64
	centerVertical float64
	heightMax      float64
}

func (g *Game) Update() error {
	if ebiten.IsKeyPressed(ebiten.KeyX) && g.heightMax < 2.4 {
		g.heightMax += 0.01
	}
	if ebiten.IsKeyPressed(ebiten.KeyC) && g.heightMax > 0.01 {
		g.heightMax -= 0.01
	}

	if ebiten.IsKeyPressed(ebiten.KeyA) && g.centerWidth > -3 {
		g.centerWidth -= 0.01
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) && g.centerWidth < 3 {
		g.centerWidth += 0.01
	}

	if ebiten.IsKeyPressed(ebiten.KeyW) && g.centerVertical > -3 {
		g.centerVertical -= 0.01
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) && g.centerVertical < 3 {
		g.centerVertical += 0.01
	}

	if ebiten.IsKeyPressed(ebiten.KeyArrowUp) && g.limit < 1000 {
		g.limit++
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowDown) && g.limit > 0 {
		g.limit--
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0xff, 0, 0, 0xff})
	width := screen.Bounds().Dx()
	height := screen.Bounds().Dy()

	mandelbrot := mand(width, height, g.limit, g.heightMax, g.centerWidth, g.centerVertical)
	i := image.NewRGBA(image.Rectangle{Min: image.Point{X: 0, Y: 0}, Max: image.Point{X: width, Y: height}})
	for r := range height {
		for c := range width {
			if mandelbrot[r*width+c] != 0 {
				i.Pix[(r*width+c)*4+0] = uint8(mandelbrot[r*width+c])
				i.Pix[(r*width+c)*4+1] = uint8(mandelbrot[r*width+c] / 2)
				i.Pix[(r*width+c)*4+2] = uint8(mandelbrot[r*width+c] * 3)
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
	msg := fmt.Sprintf("FPS: %0.2f\nTPS: %0.2f\n", ebiten.ActualFPS(), ebiten.ActualTPS())
	msg += fmt.Sprintf("Window: %0.2f\nHorizontal Center: %0.2f\nVertical Center:%0.2f\nLimit:%v", g.heightMax, g.centerWidth, g.centerVertical, g.limit)
	ebitenutil.DebugPrint(screen, msg)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 320, 240
}

func main() {
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Hello, World!")
	if err := ebiten.RunGame(&Game{limit: 200,
		centerWidth:    -0.5,
		centerVertical: 0,
		heightMax:      2.4}); err != nil {
		log.Fatal(err)
	}
}

func mand(width, height, limit int, heightMax, centerW, centerV float64) []int {
	mset := make([]int, width*height)
	bottom := centerV - (heightMax / 2)
	top := centerV + (heightMax / 2)
	var aspectRatio float64 = float64(width) / float64(height)
	var mathWindowWith float64 = heightMax * aspectRatio
	var left = centerW - (mathWindowWith / 2)
	var right = centerW + (mathWindowWith / 2)

	workers := runtime.NumCPU()
	var wg sync.WaitGroup
	fractionHeight := height / workers
	for i := range workers {
		wg.Add(1)
		heightToWork := (fractionHeight * i) + fractionHeight
		if heightToWork > height {
			heightToWork = height
		}

		go func(id, fH int) {
			defer wg.Done()

			vstart := (fractionHeight * (id - 1)) + fractionHeight
			if vstart < 0 {
				vstart = 0
			}
			if vstart > height {
				vstart = height
			}

			for row := vstart; row < fH; row++ {
				for col := range width {

					var horizontal float64 = left + (float64(col)/float64(width-1))*(right-left)
					var vertical float64 = bottom + (float64(row)/float64(height-1))*(top-bottom)
					var zr float64 = 0
					var zi float64 = 0

					for n := range limit {
						zrn := math.Pow(zr, 2) - math.Pow(zi, 2) + horizontal
						zi = 2*zr*zi + vertical
						zr = zrn
						if math.Pow(zr, 2)+math.Pow(zi, 2) > 4 {
							mset[row*width+col] = 0
							break
						}

						if n == limit-1 {
							color := math.Mod(zr, 255)
							if color < 0 {
								color *= -1
							}

							color *= 255

							mset[row*width+col] = int(color)
							break
						}
					}
				}
			}

		}(i, heightToWork)
	}
	wg.Wait()

	return mset
}
