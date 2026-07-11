package main

import "math"

type Vector2D struct {
	X, Y float64
}

// Add vector2 to vector1 and return the resulting vector
func (v1 Vector2D) Add(v2 Vector2D) Vector2D {
	x := v1.X + v2.X
	y := v1.Y + v2.Y
	return Vector2D{x, y}
}

// Subtract vector2 from vector1 and return the resulting vector
func (v1 Vector2D) Subtract(v2 Vector2D) Vector2D {
	x := v1.X - v2.X
	y := v1.Y - v2.Y
	return Vector2D{x, y}
}

// Scale a vector by a factor
func (v Vector2D) Scale(scale float64) Vector2D {
	x := v.X * scale
	y := v.Y * scale
	return Vector2D{x, y}
}

// Scale a vector by each component individually
func (v Vector2D) ScaleComponents(scaleX, scaleY float64) Vector2D {
	x := v.X * scaleX
	y := v.Y * scaleY
	return Vector2D{x, y}
}

// Take the dot product of two vectors and return the resulting value
func (v1 Vector2D) Dot(v2 Vector2D) float64 {
	x := v1.X * v2.X
	y := v1.Y * v2.Y
	return x + y
}

// Rotate a vector by a certain number of radians and return the resulting vector
func (v Vector2D) Rotate(radians float64) Vector2D {
	x := v.X*math.Cos(radians) - v.Y*math.Sin(radians)
	y := v.X*math.Sin(radians) + v.Y*math.Cos(radians)
	return Vector2D{x, y}
}

// Get the magnitude (length) of the vector
func (v Vector2D) Magnitude() float64 {
	mag := math.Hypot(v.X, v.Y)
	if math.IsNaN(mag) {
		return 0
	}
	return mag
}

// Get the unit vector (direction) from the vector
func (v Vector2D) UnitVector() Vector2D {
	magnitude := v.Magnitude()
	if magnitude == 0 {
		return Vector2D{0, 0}
	}
	return v.Scale(1 / magnitude)
}

// Get angle in radians of the vector
func (v Vector2D) Angle() float64 {
	return math.Atan2(v.Y, v.X)
}

// Calculate the sum of given vectors
func SumVectors(slice []Vector2D) Vector2D {
	total := Vector2D{}
	for _, vec := range slice {
		total = total.Add(vec)
	}
	return total
}
