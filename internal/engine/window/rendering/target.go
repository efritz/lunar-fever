package rendering

import (
	"fmt"

	"github.com/go-gl/gl/all-core/gl"
)

// TargetFormat is what a target holds in each pixel.
type TargetFormat uint8

const (
	// TargetRGBA8 is four bytes, each from zero to one. It is what the window holds, and
	// what a copy of the scene wants.
	TargetRGBA8 TargetFormat = iota

	// TargetRGBA16F is four half-precision floats, which keep a value above one or below
	// zero. What is summed into a buffer, or is a vector that points either way, wants it.
	TargetRGBA16F
)

// Target is an image that is drawn into instead of the window, and then drawn from as a
// texture: a framebuffer object and the texture that is its color. Nothing is drawn into a
// target until it is made the current one (TargetStack.Push).
//
// A target is cleared to nothing when it is made, and sampled to the nearest pixel and
// clamped at its edge until its texture is told otherwise.
type Target struct {
	fbo    uint32
	color  uint32
	width  int
	height int
}

// NewTarget returns a target of the given size in pixels. The size is the framebuffer's, and
// not the window's, to match what it is drawn over. It fails if the graphics card will not
// draw into an image of that format.
func NewTarget(width, height int, format TargetFormat) (*Target, error) {
	internal, kind := int32(gl.RGBA8), uint32(gl.UNSIGNED_BYTE)
	if format == TargetRGBA16F {
		internal, kind = gl.RGBA16F, gl.HALF_FLOAT
	}

	t := &Target{width: width, height: height}

	gl.GenTextures(1, &t.color)
	gl.BindTexture(gl.TEXTURE_2D, t.color)
	gl.TexImage2D(gl.TEXTURE_2D, 0, internal, int32(width), int32(height), 0, gl.RGBA, kind, nil)

	// A texture whose minification is left as it comes has mipmaps that this one does not,
	// and so is incomplete and samples as black.
	texture := NewTexture(t.color, float32(width), float32(height))
	texture.SetFilter(FilterNearest)
	texture.SetWrap(WrapClamp)

	gl.GenFramebuffers(1, &t.fbo)
	gl.BindFramebuffer(gl.FRAMEBUFFER, t.fbo)
	gl.FramebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0, gl.TEXTURE_2D, t.color, 0)

	status := gl.CheckFramebufferStatus(gl.FRAMEBUFFER)
	gl.BindFramebuffer(gl.FRAMEBUFFER, 0)

	if status != gl.FRAMEBUFFER_COMPLETE {
		t.Delete()
		return nil, fmt.Errorf("a %dx%d target is not complete: status 0x%x", width, height, status)
	}

	return t, nil
}

// Width and Height are the size of the target in pixels.
func (t *Target) Width() int  { return t.width }
func (t *Target) Height() int { return t.height }

// Texture returns what has been drawn into the target, to draw from. It is stored with its
// bottom row first, as every image GL draws into is, so this has its vertical coordinates
// turned over, and drawn through the batch it is the right way up. For that reason it is
// drawn whole: a Region of it counts from the wrong edge.
//
// Drawing it while the target is the current one reads what is being written, which GL does
// not define.
func (t *Target) Texture() Texture {
	texture := NewTexture(t.color, float32(t.width), float32(t.height))
	texture.V1, texture.V2 = 1, 0
	return texture
}

// Delete frees the target and its image. It is not used again.
func (t *Target) Delete() {
	gl.DeleteFramebuffers(1, &t.fbo)
	gl.DeleteTextures(1, &t.color)
}

// TargetStack is where drawing goes: the window, or the target that was pushed last. Passes
// that draw into targets nest, and each puts back what was current when it began.
//
// The batch sends what it holds when it ends, so a target is only pushed or popped between
// a batch's End and its next Begin, which Push and Pop check.
type TargetStack struct {
	batch *SpriteBatch

	// width and height are the size of the window's framebuffer, which is the size of
	// what is drawn into when no target is.
	width, height int

	targets []*Target
}

// NewTargetStack returns a stack that draws to the window of the given framebuffer size
// until a target is pushed. The batch is the one whose drawing it must not interrupt.
func NewTargetStack(batch *SpriteBatch, framebufferWidth, framebufferHeight int) *TargetStack {
	return &TargetStack{batch: batch, width: framebufferWidth, height: framebufferHeight}
}

// Current returns the target that is drawn into, which is nil for the window.
func (s *TargetStack) Current() *Target {
	if len(s.targets) == 0 {
		return nil
	}

	return s.targets[len(s.targets)-1]
}

// Push makes a target the one that is drawn into, with a viewport of its own size.
func (s *TargetStack) Push(target *Target) {
	s.checkNotDrawing()
	s.flush()

	s.targets = append(s.targets, target)
	s.bind()
}

// Pop puts back the target that was current before the last Push, or the window.
func (s *TargetStack) Pop() {
	s.checkNotDrawing()
	s.flush()

	if len(s.targets) == 0 {
		panic("no target to pop")
	}

	s.targets[len(s.targets)-1] = nil
	s.targets = s.targets[:len(s.targets)-1]
	s.bind()
}

// flush sends what the batch holds into the target it was drawn for, before drawing goes to
// another.
func (s *TargetStack) flush() {
	if s.batch != nil {
		s.batch.Flush()
	}
}

func (s *TargetStack) checkNotDrawing() {
	if s.batch != nil && s.batch.drawing {
		panic("targets change between Begin and End of the batch, not within")
	}
}

// bind makes GL draw into the current target, at its size.
func (s *TargetStack) bind() {
	if target := s.Current(); target != nil {
		gl.BindFramebuffer(gl.FRAMEBUFFER, target.fbo)
		gl.Viewport(0, 0, int32(target.width), int32(target.height))
		return
	}

	gl.BindFramebuffer(gl.FRAMEBUFFER, 0)
	gl.Viewport(0, 0, int32(s.width), int32(s.height))
}

// Clear sets every pixel of what is drawn into, the window or the current target, to a
// color, whatever its alpha.
func Clear(color Color) {
	gl.ClearColor(color.R, color.G, color.B, color.A)
	gl.Clear(gl.COLOR_BUFFER_BIT)
}
