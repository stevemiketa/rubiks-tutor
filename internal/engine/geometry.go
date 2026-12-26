package engine

import "math"

// Vec is a point or direction in the Puzzle's space, with its center at the
// origin. A Puzzle chooses its own axes; the Cubes use x toward R, y toward U
// and z toward F, as three.js does with the camera in front of F.
type Vec [3]float64

// Add returns a+b.
func (a Vec) Add(b Vec) Vec { return Vec{a[0] + b[0], a[1] + b[1], a[2] + b[2]} }

// Scale returns a scaled by k.
func (a Vec) Scale(k float64) Vec { return Vec{a[0] * k, a[1] * k, a[2] * k} }

// Dot returns the dot product of a and b.
func (a Vec) Dot(b Vec) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

func (a Vec) cross(b Vec) Vec {
	return Vec{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

// tolerance is how close two computed coordinates must be to count as the
// same. Coordinates come from trigonometry, so they are rarely exact.
const tolerance = 1e-6

func (a Vec) near(b Vec) bool {
	return math.Abs(a[0]-b[0]) < tolerance && math.Abs(a[1]-b[1]) < tolerance && math.Abs(a[2]-b[2]) < tolerance
}

// rotate turns v about the unit axis by degrees, clockwise as seen looking at
// the origin from the tip of the axis: Rodrigues' formula for an angle of
// -degrees.
func rotate(v, axis Vec, degrees int) Vec {
	theta := float64(degrees) * math.Pi / 180
	cos, sin := math.Cos(theta), math.Sin(theta)
	return v.Scale(cos).Add(axis.cross(v).Scale(-sin)).Add(axis.Scale(axis.Dot(v) * (1 - cos)))
}
