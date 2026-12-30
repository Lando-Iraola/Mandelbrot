package main

import (
	"fmt"
	"image"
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

type MyColor struct {
	R uint8
	G uint8
	B uint8
}

var (
	mainColor MyColor = MyColor{
		R: 22,
		G: 34,
		B: 118,
	}
	complementary1 MyColor = MyColor{
		R: 218,
		G: 224,
		B: 240,
	}
	complementary2 MyColor = MyColor{
		R: 179,
		G: 138,
		B: 86,
	}
	complementary3 MyColor = MyColor{
		R: 48,
		G: 152,
		B: 148,
	}
	complementary4 MyColor = MyColor{
		R: 43,
		G: 86,
		B: 194,
	}
	complementary5 MyColor = MyColor{
		R: 41,
		G: 90,
		B: 185,
	}

	background MyColor = MyColor{
		R: 178,
		G: 187,
		B: 228,
	}
)

func (g *Game) Update() error {
	if ebiten.IsKeyPressed(ebiten.KeyX) && g.heightMax < 0.8 {
		g.heightMax *= 1.01
	} else if ebiten.IsKeyPressed(ebiten.KeyX) && g.heightMax < 2.4 {
		g.heightMax *= 1.15
	}
	if ebiten.IsKeyPressed(ebiten.KeyC) && g.heightMax < 0.8 && g.heightMax > 0.00000000000001 {
		g.heightMax *= 0.98
	} else if ebiten.IsKeyPressed(ebiten.KeyC) && g.heightMax >= 0 && g.heightMax > 0.00000000000001 {
		g.heightMax *= 0.85
	}

	if ebiten.IsKeyPressed(ebiten.KeyA) && g.centerWidth > -1.8 {
		if g.heightMax < 1 {
			g.centerWidth -= 0.1 * g.heightMax
		} else {
			g.centerWidth -= 0.01
		}
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) && g.centerWidth < 1.8 {
		if g.heightMax < 1 {
			g.centerWidth += 0.1 * g.heightMax
		} else {
			g.centerWidth += 0.01
		}
	}

	if ebiten.IsKeyPressed(ebiten.KeyW) && g.centerVertical > -1.8 {
		if g.heightMax < 1 {
			g.centerVertical -= 0.1 * g.heightMax
		} else {
			g.centerVertical -= 0.01
		}
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) && g.centerVertical < 1.8 {
		if g.heightMax < 1 {
			g.centerVertical += 0.1 * g.heightMax
		} else {
			g.centerVertical += 0.01
		}
	}

	if ebiten.IsKeyPressed(ebiten.KeyArrowUp) && g.limit < 600 {
		g.limit++
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowDown) && g.limit > 1 {
		g.limit--
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	width := screen.Bounds().Dx()
	height := screen.Bounds().Dy()

	mandelbrot := mand(width, height, g.limit, g.heightMax, g.centerWidth, g.centerVertical)
	i := image.NewRGBA(image.Rectangle{Min: image.Point{X: 0, Y: 0}, Max: image.Point{X: width, Y: height}})
	for r := range height {
		for c := range width {
			if mandelbrot[r*width+c] != 0 {

				var color MyColor
				//fmt.Printf("v: %v\n", mandelbrot[r*width+c])
				val := mandelbrot[r*width+c]

				if val >= 100 {
					color = complementary1
				} else if val >= 50 {
					color = mainColor
				} else if val >= 30 {
					color = complementary3
				} else if val >= 10 {
					color = complementary4
				} else if val > 0 {
					color = complementary5
				} else if val <= -100 {
					color = complementary4
				} else if val <= -70 {
					color = complementary3
				} else if val <= -20 {
					color = mainColor
				} else if val <= -10 {
					color = complementary1
				} else {
					color = complementary2
				}

				i.Pix[(r*width+c)*4+0] = color.R
				i.Pix[(r*width+c)*4+1] = color.G
				i.Pix[(r*width+c)*4+2] = color.B
			} else {
				i.Pix[(r*width+c)*4+0] = background.R
				i.Pix[(r*width+c)*4+1] = background.G
				i.Pix[(r*width+c)*4+2] = background.B
			}
			i.Pix[(r*width+c)*4+3] = 255
		}
	}

	ei := ebiten.NewImageFromImage(i)

	screen.DrawImage(ei, nil)
	msg := fmt.Sprintf("FPS: %0.2f\nTPS: %0.2f\n", ebiten.ActualFPS(), ebiten.ActualTPS())
	msg += fmt.Sprintf("Window: %0.5f\nHorizontal Center: %0.2f\nVertical Center:%0.2f\nLimit:%v", g.heightMax, g.centerWidth, g.centerVertical, g.limit)
	ebitenutil.DebugPrint(screen, msg)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 1280, 720
}

func main() {
	ebiten.SetWindowSize(1280, 720)
	ebiten.SetWindowTitle("Hello, World!")
	if err := ebiten.RunGame(&Game{limit: 15,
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
						zrn := (zr * zr) - (zi * zi) + horizontal
						zi = 2*zr*zi + vertical
						zr = zrn
						if (zr*zr)+(zi*zi) > 4 {
							mset[row*width+col] = 0
							break
						}

						if n == limit-1 {
							mset[row*width+col] = int(zr * 100)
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
