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
	screenWidth  = 640
	screenHeight = 480
	speed        = 2
)

type Player struct {
	img   *ebiten.Image
	opt   *ebiten.DrawImageOptions
	score int
}

type Vec struct {
	x float32
	y float32
}

type Rect struct {
	x float32
	y float32
	w float32
	h float32
}

type Ball struct {
	pos   *Vec
	dir   *Vec
	speed float32
}

type Game struct {
	keys  []ebiten.Key
	p1    *Player
	p2    *Player
	ball  *Ball
	field *Rect
}

func (b *Ball) Restart() {
	b.pos.x = screenWidth / 2
	b.pos.y = screenHeight / 2
	b.dir.x = float32(2*rand.Intn(2) - 1)
	b.dir.y = float32(2*rand.Intn(2) - 1)
}

func (p *Player) GetRect() image.Rectangle {
	dxdy := p.img.Bounds().Size()
	x0 := int(p.opt.GeoM.Element(0, 2))
	y0 := int(p.opt.GeoM.Element(1, 2))
	return image.Rect(x0, y0, x0+dxdy.X, y0+dxdy.Y)
}

func (v *Vec) ToPoint() image.Point {
	return image.Point{
		X: int(v.x),
		Y: int(v.y),
	}
}

func (g *Game) Update() error {
	g.keys = inpututil.AppendPressedKeys(g.keys[:0])
	paddle_left := g.p1.GetRect()
	paddle_right := g.p2.GetRect()
	ballPt := g.ball.pos.ToPoint()
	if ballPt.In(paddle_left) {
		g.ball.dir.x = 1
	} else if ballPt.In(paddle_right) {
		g.ball.dir.x = -1
	}

	if g.ball.pos.y < g.field.y {
		g.ball.dir.y = 1
	} else if g.ball.pos.y > g.field.y+g.field.h {
		g.ball.dir.y = -1
	}

	if g.ball.pos.x < g.field.x {
		g.p2.score += 1
		//restart
		g.ball.Restart()
	} else if g.ball.pos.x > g.field.x+g.field.w {
		g.p1.score += 1
		//restart
		g.ball.Restart()
	}

	g.ball.pos.x = g.ball.pos.x + g.ball.speed*g.ball.dir.x
	g.ball.pos.y = g.ball.pos.y + g.ball.speed*g.ball.dir.y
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
	vector.FillCircle(screen, g.ball.pos.x, g.ball.pos.y, 5, color.White, false)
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
	p1.opt.GeoM.Translate(10, 0)
	p2.opt.GeoM.Translate(620, 0)
	p1.img.Fill(color.White)
	p2.img.Fill(color.White)
	ball := &Ball{
		pos:   &Vec{},
		dir:   &Vec{},
		speed: speed,
	}
	ball.Restart()
	return Game{
		p1:    &p1,
		p2:    &p2,
		ball:  ball,
		field: &Rect{0, 0, screenWidth, screenHeight},
	}
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Pong")

	g := NewGame()
	if err := ebiten.RunGame(&g); err != nil {
		log.Fatal(err)
	}
}
