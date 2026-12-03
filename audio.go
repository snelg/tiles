package main

import (
	"bytes"
	"io"
	"io/fs"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
	"github.com/yohamta/donburi"

	"snelg.com/games/tiles/assets"
)

type Audio struct {
	audioContext *audio.Context
	click        []*audio.Player
	bounce       []*audio.Player
	land         []*audio.Player
}

func NewAudio(ctx *audio.Context) *Audio {
	clickSounds := loadAudio([]string{"click_01.ogg", "click_02.ogg", "click_03.ogg", "click_04.ogg"})
	landSounds := loadAudio([]string{"bounce_01.ogg", "bounce_02.ogg", "bounce_03.ogg", "bounce_04.ogg", "bounce_05.ogg"})
	bounceSounds := loadAudio([]string{"land_01.ogg", "land_02.ogg", "land_03.ogg", "land_04.ogg", "land_05.ogg"})

	var clickPlayers []*audio.Player
	var bouncePlayers []*audio.Player
	var landPlayers []*audio.Player

	for _, clickSound := range clickSounds {
		clickPlayers = append(clickPlayers, ctx.NewPlayerFromBytes(clickSound))
	}
	for _, bounceSound := range bounceSounds {
		bouncePlayers = append(bouncePlayers, ctx.NewPlayerFromBytes(bounceSound))
	}
	for _, landSound := range landSounds {
		landPlayers = append(landPlayers, ctx.NewPlayerFromBytes(landSound))
	}
	return &Audio{
		audioContext: ctx,
		click:        clickPlayers,
		bounce:       bouncePlayers,
		land:         landPlayers,
	}
}

func loadAudio(names []string) [][]byte {
	var out [][]byte
	for _, name := range names {
		data, err := fs.ReadFile(assets.AssetsFS, name)
		if err != nil {
			panic(err)
		}
		stream, err := vorbis.DecodeWithoutResampling(bytes.NewReader(data))
		if err != nil {
			panic(err)
		}
		b, err := io.ReadAll(stream)
		if err != nil {
			panic(err)
		}
		out = append(out, b)
	}
	return out
}

func (a *Audio) Init(w donburi.World) {
	Clicked.Subscribe(w, a.HandlePlay(a.click))
	Bounced.Subscribe(w, a.HandlePlay(a.bounce))
	Landed.Subscribe(w, a.HandlePlay(a.land))
}

func (a *Audio) Update(world donburi.World) {}

func (a *Audio) HandlePlay(players []*audio.Player) func(donburi.World, struct{}) {
	return func(w donburi.World, s struct{}) {
		player := players[rand.Intn(len(players))]
		_ = player.Rewind()
		player.Play()
	}
}
