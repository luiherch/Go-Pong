package main

import (
	"image"
	"image/color"
	"log"
	"math/rand"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  int = 640
	screenHeight int = 480
	speed            = 2
)

type Player struct {
	img   *ebiten.Image
	opt   *ebiten.DrawImageOptions
	score int
}

type Ball struct {
	pos   *image.Point
	dir   *image.Point
	speed int
}

type Game struct {
	keys  []ebiten.Key
	p1    *Player
	p2    *Player
	ball  *Ball
	field *image.Rectangle
}

func (b *Ball) Restart() {
	b.pos.X = screenWidth / 2
	b.pos.Y = screenHeight / 2
	b.dir.X = 2*rand.Intn(2) - 1
	b.dir.Y = 2*rand.Intn(2) - 1
}

func (p *Player) GetRect() image.Rectangle {
	dxdy := p.img.Bounds().Size()
	x0 := int(p.opt.GeoM.Element(0, 2))
	y0 := int(p.opt.GeoM.Element(1, 2))
	return image.Rect(x0, y0, x0+dxdy.X, y0+dxdy.Y)
}

func (g *Game) Update() error {
	g.keys = inpututil.AppendPressedKeys(g.keys[:0])
	paddle_left := g.p1.GetRect()
	paddle_right := g.p2.GetRect()
	if g.ball.pos.In(paddle_left) {
		g.ball.dir.X = 1
	} else if g.ball.pos.In(paddle_right) {
		g.ball.dir.X = -1
	}

	if g.ball.pos.Y < g.field.Min.X {
		g.ball.dir.Y = 1
	} else if g.ball.pos.Y > g.field.Max.Y {
		g.ball.dir.Y = -1
	}

	if g.ball.pos.X < g.field.Min.X {
		g.p2.score += 1
		//restart
		g.ball.Restart()
	} else if g.ball.pos.X > g.field.Max.X {
		g.p1.score += 1
		//restart
		g.ball.Restart()
	}

	g.ball.pos.X = g.ball.pos.X + g.ball.speed*g.ball.dir.X
	g.ball.pos.Y = g.ball.pos.Y + g.ball.speed*g.ball.dir.Y
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	for _, p := range g.keys {
		switch p {
		case ebiten.KeyS:
			if g.p1.opt.GeoM.Element(1, 2) <= 400 {
				g.p1.opt.GeoM.Translate(0, 10)
			}
		case ebiten.KeyW:
			if g.p1.opt.GeoM.Element(1, 2) >= 20 {
				g.p1.opt.GeoM.Translate(0, -10)
			}
		case ebiten.KeyArrowDown:
			if g.p2.opt.GeoM.Element(1, 2) <= 400 {
				g.p2.opt.GeoM.Translate(0, 10)
			}
		case ebiten.KeyArrowUp:
			if g.p2.opt.GeoM.Element(1, 2) >= 20 {
				g.p2.opt.GeoM.Translate(0, -10)
			}
		}
	}
	screen.DrawImage(g.p1.img, g.p1.opt)
	screen.DrawImage(g.p2.img, g.p2.opt)
	vector.FillCircle(screen, float32(g.ball.pos.X), float32(g.ball.pos.Y), 5, color.White, false)
	ebitenutil.DebugPrintAt(screen, strconv.Itoa(g.p1.score), 128, 40)
	ebitenutil.DebugPrintAt(screen, strconv.Itoa(g.p2.score), 512, 40)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func NewGame() Game {
	p1 := Player{
		img:   ebiten.NewImage(10, 60),
		opt:   &ebiten.DrawImageOptions{},
		score: 0,
	}
	p2 := Player{
		img:   ebiten.NewImage(10, 60),
		opt:   &ebiten.DrawImageOptions{},
		score: 0,
	}
	p1.opt.GeoM.Translate(10, 205)
	p2.opt.GeoM.Translate(620, 205)
	p1.img.Fill(color.White)
	p2.img.Fill(color.White)
	ball := &Ball{
		pos:   &image.Point{},
		dir:   &image.Point{},
		speed: speed,
	}
	ball.Restart()
	return Game{
		p1:    &p1,
		p2:    &p2,
		ball:  ball,
		field: &image.Rectangle{image.Pt(0, 0), image.Pt(screenWidth, screenHeight)},
	}
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Pong")
	ebiten.SetTPS(60)

	g := NewGame()
	if err := ebiten.RunGame(&g); err != nil {
		log.Fatal(err)
	}
}
