package main

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
)

func StepPhysics(dt float64, objects []*PhysicsObject2D, properties WorldProperties) error {
	// 1. Check what forces are being applied on each object. For now that is only gravity, and maybe air. Update the object.
	// 2. Apply the forces with Velocity Verlet integration
	updateForces(dt, objects, properties)
	applyForces(dt, objects, properties)
	return nil
}

func updateForces(dt float64, objects []*PhysicsObject2D, properties WorldProperties) error {
	for i, obj := range objects {
		// Weight: F = ma
		// force = AccGrav * obj.Mass
		forceGravity := properties.AccelerationGravity.Scale(obj.Mass)
		if ebiten.IsMouseButtonPressed(ebiten.MouseButton0) {
			forceGravity = forceGravity.Scale(-1)
		}

		// Drag: F = 0.5p * (u^2) * c * A
		// force = 0.5massDensity * (flowVelocity^2) * dragCoef * area
		// flowVelocity is relative (?), so assuming the fluid is not moving, flowVelocity = |obj.Velocity|
		// N = ? * (m/s)^2 * m^2 -> kg * m/s^2 = ? * (m^4 / s^2) -> ? = kg / m^3
		flowVelocity := obj.Velocity.Magnitude()
		dragDirection := obj.Velocity.UnitVector()
		dragMagnitude := (0.5 * worldProperties.Density *
			(flowVelocity * flowVelocity) *
			obj.DragCoef * obj.CrossSectionArea(obj.Velocity.UnitVector()))
		forceDrag := dragDirection.Scale(-dragMagnitude)
		// fmt.Printf("dragMagnitude: %v\ndragDirection: %v\n0.5 * worldProperties.Density: %v\n(flowVelocity * flowVelocity): %v\nobj.DragCoef: %v\nobj.CrossSectionArea(obj.Velocity.UnitVector()): %v\n\n", dragMagnitude, dragDirection, 0.5*worldProperties.Density, flowVelocity*flowVelocity, obj.DragCoef, obj.CrossSectionArea(obj.Velocity.UnitVector()))

		forceImpulse := Vector2D{}
		if FindCollidingObjects() {
			forceImpulse = obj.Force.Scale(-1.5)
			obj.Position = obj.Position.Add(Vector2D{0, 0.1})
			fmt.Println(forceImpulse)
		}

		forceTotal := SumVectors([]Vector2D{
			forceGravity,
			forceDrag,
			forceImpulse,
		})

		obj.Force = forceTotal
	}

	return nil
}

func applyForces(dt float64, objects []*PhysicsObject2D, properties WorldProperties) error {
	for _, obj := range objects {
		// Velocity Verlet integration (complicated/messy math)
		//
		// last_acceleration = acceleration
		// position += velocity * time_step + ( 0.5 * last_acceleration * time_step^2 )
		// new_acceleration = force / mass
		// avg_acceleration = ( last_acceleration + new_acceleration ) / 2
		// velocity += avg_acceleration * time_step

		last_acceleration := obj.Acceleration

		obj.Position = obj.Position.Add(
			obj.Velocity.Scale(dt).
				Add(last_acceleration.Scale(0.5).Scale(dt))) // Small correction term

		new_acceleration := obj.Force.Scale(1 / obj.Mass) // Divide by mass

		avg_acceleration := last_acceleration.Add(new_acceleration).Scale(0.5) // Average the acceleration

		obj.Velocity = obj.Velocity.Add(avg_acceleration.Scale(dt)) // Update velocity

	}

	return nil
}

type CollisionGroup struct {
	Object1 PhysicsObject2D
	Object2 PhysicsObject2D
}

func FindCollidingObjects(objects PhysicsObject2D) []CollisionGroup {
	return nil
}
