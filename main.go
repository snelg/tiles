package main

import (
	"image/color"
	"math"
	"math/rand"
	"runtime"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/yohamta/donburi"
	"github.com/yohamta/donburi/features/events"
)

var (
	ScreenWidth  = 1024
	ScreenHeight = 960
)

const (
	TileSize = 64
)

type Game struct {
	world        donburi.World
	systems      []System
	drawers      []Drawer
	layoutInit   bool
	audioStarted bool
}

type System interface {
	Update(w donburi.World)
}

type Drawer interface {
	Draw(w donburi.World, screen *ebiten.Image)
}

func main() {
	g := NewGame()

	// No effect in WASM, so we delay initializing the tiles until the first call to game.Layout
	ebiten.SetWindowSize(ScreenWidth, ScreenHeight)

	err := ebiten.RunGame(g)
	if err != nil {
		panic(err)
	}
}

func NewGame() *Game {
	g := &Game{}

	g.systems = []System{
		NewClickSystem(),
		NewVelocitySystem(),
	}
	g.drawers = []Drawer{
		NewRenderingSystem(),
	}

	g.world = donburi.NewWorld()

	if runtime.GOARCH != "wasm" {
		g.initAudio()
	}

	return g
}

func (g *Game) populateWorld() {
	for x := range int(math.Ceil(float64(ScreenWidth) / float64(TileSize))) {
		for y := range int(math.Ceil(float64(ScreenHeight) / float64(TileSize))) {
			newTile(g.world, float64(x*TileSize), float64(y*TileSize))
		}
	}
}

var tileColors = []color.Color{
	color.RGBA{R: 0x00, G: 0x81, B: 0xa7, A: 0xff},
	color.RGBA{R: 0x00, G: 0xaf, B: 0xb9, A: 0xff},
	color.RGBA{R: 0xfd, G: 0xfc, B: 0xdc, A: 0xff},
	color.RGBA{R: 0xfe, G: 0xd9, B: 0xb7, A: 0xff},
	color.RGBA{R: 0xf0, G: 0x71, B: 0x67, A: 0xff},
}

func newTile(w donburi.World, x, y float64) {
	tile := w.Create(StartPosition, Position, Color, Clickable)
	entry := w.Entry(tile)

	Position.SetValue(entry, PositionData{
		X: x,
		Y: y,
	})
	StartPosition.SetValue(entry, PositionData{X: x, Y: y})

	Color.SetValue(entry, ColorData{
		Color: tileColors[rand.Intn(len(tileColors))],
	})
}

func (g *Game) Update() error {
	// For WASM, delay audio initialization until user has touched or clicked the screen, due to iOS audio restrictions
	if !g.audioStarted && (len(inpututil.AppendJustPressedTouchIDs(nil)) > 0 || inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)) {
		g.initAudio()
	}

	for _, s := range g.systems {
		s.Update(g.world)
	}

	events.ProcessAllEvents(g.world)
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	//screen.Fill(color.White)
	for _, d := range g.drawers {
		d.Draw(g.world, screen)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	if !g.layoutInit {
		g.layoutInit = true
		ScreenWidth = outsideWidth
		ScreenHeight = outsideHeight
		g.populateWorld()
	}

	return ScreenWidth, ScreenHeight
}

func (g *Game) initAudio() {
	g.audioStarted = true
	audioContext := audio.NewContext(48000)
	aud := NewAudio(audioContext)
	aud.Init(g.world)
}
