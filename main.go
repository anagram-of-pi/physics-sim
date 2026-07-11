package main

import (
	"fmt"
	"image/color"
	_ "image/png"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

var img *ebiten.Image
var imgOptions *ebiten.DrawImageOptions
var frameNumber int

func init() {
	var err error
	img, _, err = ebitenutil.NewImageFromFile("image.png")
	if err != nil {
		log.Fatal(err)
	}
}

type Sim struct{}

var worldProperties WorldProperties
var worldObjects []*PhysicsObject2D

// Convert vector from world space to screen space
func WorldToScreen(pos Vector2D, screenSize Vector2D, scale float64) Vector2D {
	// World space (0, 0) maps to center of screen (width/2, height/2)
	// 1. Scale world vector by scale
	// 2. Flip over X axis (negate y component)
	// 3. Add half of screen size to world vector
	center := screenSize.Scale(0.5)
	pos = pos.ScaleComponents(scale, -scale)
	pos = pos.Add(center)
	return pos
}

// Convert vector from screen space to world space
func ScreenToWorld(pos Vector2D, screenSize Vector2D, scale float64) Vector2D {
	// World space (0, 0) maps to center of screen (width/2, height/2)
	// 3. Add half of screen size to world vector
	// 2. Flip over X axis (negate y component)
	// 1. Scale world vector by scale
	center := screenSize.Scale(0.5)
	pos = pos.Subtract(center)
	pos = pos.ScaleComponents(1/scale, -1/scale)
	return pos
}

func (sim *Sim) Update() error {
	frameNumber += 1
	dt := 1.0 / 60.0

	err := StepPhysics(dt, worldObjects, worldProperties)

	return err
}

func (sim *Sim) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0x12, 0x12, 0x12, 0xff})
	for _, obj := range worldObjects {
		// Every object is a point (temporarily)
		pointSize := 20
		point := ebiten.NewImage(pointSize, pointSize)
		point.Fill(color.RGBA{0xff, 0, 0, 0xff})

		sx, sy := ebiten.WindowSize()
		onScreenPos := WorldToScreen(
			obj.Position,
			Vector2D{float64(sx), float64(sy)},
			worldProperties.WorldScale,
		)

		translation := ebiten.GeoM{}
		translation.Translate(
			onScreenPos.X,
			onScreenPos.Y,
		)

		screen.DrawImage(
			point,
			&ebiten.DrawImageOptions{GeoM: translation},
		)
	}

	ebitenutil.DebugPrint(screen, fmt.Sprintf("Speed: %v", worldObjects[0].Velocity.Magnitude()))
	// ebitenutil.DebugPrint(screen, strconv.Itoa(frameNumber/60))
	// fps := strconv.FormatFloat(ebiten.ActualFPS(), 'f', 2, 64)
	// ebitenutil.DebugPrint(screen, fmt.Sprintf("FPS: %v\n", fps))
}

func (sim *Sim) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 640, 480
}

func main() {
	worldProperties = WorldProperties{
		AccelerationGravity: Vector2D{0, -9.81},
		WorldScale:          200,
		Density:             1.225,
	}
	object := PhysicsObject2D{
		Collider: ColliderPrimitive2DPoint{},
		Mass:     1, // kg
		DragCoef: 0.47,
	}

	object.Position = Vector2D{0, 0} // Center of world

	worldObjects = []*PhysicsObject2D{&object}

	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Hello, World!")

	if err := ebiten.RunGame(&Sim{}); err != nil {
		log.Fatal(err)
	}
}
