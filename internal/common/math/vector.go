package math

type Vector struct {
	X float32
	Y float32
}

func (v Vector) Equal(o Vector) bool {
	return v.X == o.X && v.Y == o.Y
}

func (v Vector) Len() float32          { return Sqrt32(v.X*v.X + v.Y*v.Y) }
func (v Vector) Neg() Vector           { return Vector{-v.X, -v.Y} }
func (v Vector) Orthogonalize() Vector { return Vector{+v.Y, -v.X} }

func (v Vector) Normalize() Vector {
	if len := v.Len(); len != 0 {
		return v.Divs(len)
	}

	return Vector{}
}

func (v Vector) Dot(other Vector) float32   { return v.X*other.X + v.Y*other.Y }
func (v Vector) Cross(other Vector) float32 { return v.X*other.Y - v.Y*other.X }
func (v Vector) Add(other Vector) Vector    { return Vector{v.X + other.X, v.Y + other.Y} }
func (v Vector) Sub(other Vector) Vector    { return Vector{v.X - other.X, v.Y - other.Y} }
func (v Vector) Mul(other Vector) Vector    { return Vector{v.X * other.X, v.Y * other.Y} }

// CrossScalar returns the cross product of the vector with one of length n along the axis
// out of the plane, which is the vector turned a quarter turn and scaled by n. It is how
// far a point at v from the center of a body spinning at n moves: Cross takes two vectors
// in the plane and returns the size of what points out of it, and this goes the other way.
func (v Vector) CrossScalar(n float32) Vector { return Vector{v.Y * -n, v.X * +n} }

func (v Vector) Adds(n float32) Vector { return Vector{v.X + n, v.Y + n} }
func (v Vector) Subs(n float32) Vector { return Vector{v.X - n, v.Y - n} }
func (v Vector) Muls(n float32) Vector { return Vector{v.X * n, v.Y * n} }
func (v Vector) Divs(n float32) Vector { return Vector{v.X / n, v.Y / n} }

// Rotate returns the vector turned by an angle in radians. With y pointing down, as it does
// on screen, a positive angle turns it clockwise.
func (v Vector) Rotate(radians float32) Vector {
	sin, cos := Sin32(radians), Cos32(radians)
	return Vector{X: v.X*cos - v.Y*sin, Y: v.X*sin + v.Y*cos}
}

// UnitVector returns the vector of length one that points along an angle in radians.
func UnitVector(radians float32) Vector {
	return Vector{X: Cos32(radians), Y: Sin32(radians)}
}

// ClampLen returns the vector shortened to a length, or the vector itself if it is no longer
// than that.
func (v Vector) ClampLen(max float32) Vector {
	if v.Len() > max {
		return v.Normalize().Muls(max)
	}

	return v
}
