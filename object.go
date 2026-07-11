package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

type PhysicsObject2D struct {
	Collider Collider
	Material Material
	DragCoef float64
	Scale    float64

	Mass         float64  // kg
	Position     Vector2D // m
	Velocity     Vector2D // m/s
	Acceleration Vector2D // m/s^2

	RotationalInertia   float64
	Rotation            Rotation2D
	AngularVelocity     Rotation2D
	AngularAcceleration Rotation2D

	Force  Vector2D // N
	Torque Rotation2D
}

// The cross sectional area of the object in the given direction
func (object PhysicsObject2D) CrossSectionArea(direction Vector2D) float64 {
	return 0.1 // TODO: calculate this for real
}

// Check if the object is colliding with any of the passed objects
func (object PhysicsObject2D) IsColliding(objects []*PhysicsObject2D) bool {
	_, winY := ebiten.WindowSize()
	floorPos := (-winY / 2.0) / int(worldProperties.WorldScale)
	return object.Position.Y <= float64(floorPos)
}

// TODO: Make colliders/collider grouping logic

// A collection of colliders that together form a complex shape
type ColliderGroup []Collider

// Colliders include primitives, groups (parents to primitives or groups)
type Collider interface{}

type ColliderPrimitive2DPoint struct {
	Offset Vector2D
}
type ColliderPrimitive2DRect struct {
	Offset Vector2D
	Width  float64
	Height float64
}

type Material struct {
	Color color.Color
}

// The entire rotation of a 2D object.
// Rotation happens around planes, hence
// Rotation2D has 1 plane of rotation (XY).
type Rotation2D struct {
	RotationXY float64
}

// World Constants
type WorldProperties struct {
	// Acceleration due to gravity in m/s/s
	AccelerationGravity Vector2D
	// The world scale in pixels:meters, aka px/m
	WorldScale float64
	// The mass density of the air fluid in kg/m^3
	Density float64
}
