package main

import (
	_ "embed"
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/yohamta/donburi"
	"github.com/yohamta/donburi/features/events"
	"github.com/yohamta/donburi/features/math"
	"github.com/yohamta/donburi/filter"
	"snelg.com/games/tiles/assets"
)

const Gravity = float64(0.2)

var Clicked = events.NewEventType[struct{}]()
var Bounced = events.NewEventType[struct{}]()
var Landed = events.NewEventType[struct{}]()

type VelocitySystem struct {
	query *donburi.Query
}

func NewVelocitySystem() *VelocitySystem {
	return &VelocitySystem{
		query: donburi.NewQuery(
			filter.Contains(Velocity),
		),
	}
}

func (v *VelocitySystem) Update(w donburi.World) {
	for entry := range v.query.Iter(w) {
		pos := Position.Get(entry)
		rot := Rotation.Get(entry)
		velocity := Velocity.Get(entry)
		shadowPosition := ShadowPosition.Get(entry)
		shadowVelocity := ShadowVelocity.Get(entry)
		spin := Spin.Get(entry)
		reversing := entry.HasComponent(Reversing)

		pos.X += velocity.X
		pos.Y += velocity.Y
		shadowPosition.X += shadowVelocity.X
		shadowPosition.Y += shadowVelocity.Y
		velocity.Y += Gravity
		shadowVelocity.Y += Gravity
		rot.Angle += spin.Rotation
		if reversing && entry.HasComponent(StartPosition) {
			startPos := StartPosition.Get(entry)
			// freeze when we get back to start
			xdiff := pos.X - startPos.X
			ydiff := pos.Y - startPos.Y
			if xdiff < 0 {
				xdiff = -xdiff
			}
			if ydiff < 0 {
				ydiff = -ydiff
			}
			if xdiff <= 1 && ydiff <= 1 {
				Landed.Publish(w, struct{}{})
				pos.X = startPos.X
				pos.Y = startPos.Y
				rot.Angle = 0
				entry.RemoveComponent(Rotation)
				entry.RemoveComponent(ShadowPosition)
				entry.RemoveComponent(ShadowVelocity)
				entry.RemoveComponent(Velocity)
				entry.RemoveComponent(Reversing)
				entry.AddComponent(Clickable)
			}
		}
		if pos.Y > float64(ScreenHeight) && !reversing {
			Bounced.Publish(w, struct{}{})
			entry.AddComponent(Reversing)
			velocity.X = -velocity.X
			velocity.Y = -velocity.Y
			velocity.Y += Gravity
			shadowVelocity.X = -shadowVelocity.X
			shadowVelocity.Y = -shadowVelocity.Y
			shadowVelocity.Y += Gravity
			spin.Rotation = -spin.Rotation
		}
	}
}

type RenderingSystem struct {
	backgroundQuery *donburi.Query
	movingQuery     *donburi.Query
	tileImage       *ebiten.Image
	waitImage       *ebiten.Image
	fallImage       *ebiten.Image
	shadowImage     *ebiten.Image
}

func NewRenderingSystem() *RenderingSystem {
	waitImage, _, err := ebitenutil.NewImageFromFileSystem(assets.AssetsFS, "robot_wait.png")
	if err != nil {
		panic(err)
	}
	fallImage, _, err := ebitenutil.NewImageFromFileSystem(assets.AssetsFS, "robot_fall.png")
	if err != nil {
		panic(err)
	}
	shadowImage := ebiten.NewImage(TileSize, TileSize)
	op := &ebiten.DrawImageOptions{}
	op.ColorScale.Scale(0, 0, 0, 0.5)
	shadowImage.DrawImage(fallImage, op)

	// A white tile that gets tinted with each tile's color when drawn.
	tileImage := ebiten.NewImage(TileSize-2, TileSize-2)
	tileImage.Fill(color.White)

	return &RenderingSystem{
		// NOT filtering out Velocity from "background", because even moving items include a background non-moving tile
		backgroundQuery: donburi.NewQuery(filter.Contains(Position, Color)),
		movingQuery:     donburi.NewQuery(filter.Contains(Position, Color, Velocity)),
		tileImage:       tileImage,
		waitImage:       waitImage,
		fallImage:       fallImage,
		shadowImage:     shadowImage,
	}
}

func (r *RenderingSystem) Draw(w donburi.World, screen *ebiten.Image) {
	// Looping twice: draw all background tiles and non-moving entries first
	for entry := range r.backgroundQuery.Iter(w) {
		pos := StartPosition.Get(entry)
		c := Color.Get(entry)

		op := ebiten.DrawImageOptions{}
		op.GeoM.Translate(pos.X, pos.Y)
		tileOp := op
		// background tiles have an extra 1-pixel border
		tileOp.GeoM.Translate(1, 1)
		tileOp.ColorScale.ScaleWithColor(c.Color)

		screen.DrawImage(r.tileImage, &tileOp)
		if !entry.HasComponent(Velocity) {
			screen.DrawImage(r.waitImage, &op)
		}
	}
	for entry := range r.movingQuery.Iter(w) {
		if !entry.HasComponent(Velocity) {
			continue
		}
		pos := Position.Get(entry)
		shadowPos := ShadowPosition.Get(entry)
		rot := Rotation.Get(entry)

		op := ebiten.DrawImageOptions{}

		halfSize := float64(TileSize) / 2
		op.GeoM.Translate(-halfSize, -halfSize)
		op.GeoM.Rotate(rot.Angle)
		op.GeoM.Translate(halfSize, halfSize)

		shadowOp := op
		shadowOp.GeoM.Translate(shadowPos.X, shadowPos.Y)
		screen.DrawImage(r.shadowImage, &shadowOp)

		op.GeoM.Translate(pos.X, pos.Y)

		screen.DrawImage(r.fallImage, &op)
	}
}

type ClickSystem struct {
	query *donburi.Query
}

func NewClickSystem() *ClickSystem {
	return &ClickSystem{
		query: donburi.NewQuery(
			filter.Contains(Clickable),
		),
	}
}

func (c *ClickSystem) Update(w donburi.World) {
	p, ok := pressedPoint()
	if !ok {
		return
	}

	for entry := range c.query.Iter(w) {
		pos := Position.Get(entry)

		if p.X >= pos.X && p.X <= pos.X+TileSize &&
			p.Y >= pos.Y && p.Y <= pos.Y+TileSize {

			Clicked.Publish(w, struct{}{})
			entry.AddComponent(ShadowPosition)
			entry.AddComponent(Velocity)
			entry.AddComponent(ShadowVelocity)
			entry.AddComponent(Rotation)
			entry.AddComponent(Spin)

			ShadowPosition.SetValue(entry, PositionData{
				X: pos.X,
				Y: pos.Y,
			})

			mainY := randomRange(-1.5, -5.5)
			Velocity.SetValue(entry, VelocityData{
				X: randomRange(-1, 1),
				Y: mainY,
			})

			ShadowVelocity.SetValue(entry, VelocityData{
				X: randomRange(-1, 1),
				Y: randomRange(-1.5, mainY),
			})

			Spin.SetValue(entry, SpinData{Rotation: randomRange(-0.1, 0.1)})

			entry.RemoveComponent(Clickable)
		}
	}
}

// pressedPoint returns the position of the pressed left mouse button or the first active touch.
func pressedPoint() (math.Vec2, bool) {
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		return math.NewVec2(float64(x), float64(y)), true
	}

	if ids := ebiten.AppendTouchIDs(nil); len(ids) > 0 {
		x, y := ebiten.TouchPosition(ids[0])
		return math.NewVec2(float64(x), float64(y)), true
	}

	return math.Vec2{}, false
}

func randomRange(min, max float64) float64 {
	return min + rand.Float64()*(max-min)
}
