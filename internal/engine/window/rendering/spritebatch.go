package rendering

import (
	"image"
	"unsafe"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/go-gl/gl/all-core/gl"
)

const (
	SpriteBatchSize    = 1024
	numVerticesPerRect = int32(4) // the corners of a rectangle
	numIndicesPerRect  = int32(6) // which two triangles of them draw (see quadIndices)
)

type SpriteBatch struct {
	// shader is what draws, which is the default unless SetShader has said otherwise since
	// Begin, and blend is how it blends. Both are put back by End.
	defaultShader    *Shader
	shader           *Shader
	blend            BlendMode
	viewMatrix       math.Matrix4f32
	projectionMatrix math.Matrix4f32
	width, height    float32
	drawing          bool
	vertices         []batchVertex
	textureID        uint32

	// deferred says that End does not send what the batch holds: it is held until something
	// about how it is drawn changes, or it is sent (Flush). A frame of the window is drawn
	// this way, so that a system that follows another with the same state costs nothing.
	deferred bool

	// used is the program GL was last told to use, and blendApplied and appliedBlend how GL was
	// last told to blend. They are what a flush has to change, and nothing else.
	used         *Shader
	appliedBlend BlendMode
	blendApplied bool

	// The vertex array, its buffer, and the buffer of indices are created on the first flush,
	// which is the first point at which a GL context is known to exist, and reused for every
	// flush after. The indices are the same for every flush: they say which corners of a
	// rectangle are the two triangles that draw it, and there are enough for a full buffer.
	vao uint32
	vbo uint32
	ibo uint32

	// white is what FillRect and DrawLine draw with (see whiteTexture).
	white *Texture

	// stats counts what the batch has done since TakeStats last said.
	stats BatchStats

	// lastColor and lastPacked are the color that was last drawn with and its four bytes.
	// Sprites are drawn in runs of one color, so most need no conversion.
	lastColor  Color
	lastPacked uint32
}

// BatchStats is what a batch has done over some time, which says how well it is batching:
// the sprites it was given against the draws that it took to put them on the screen.
type BatchStats struct {
	// Begins is how many times a batch was begun, Flushes how many times the buffer was sent
	// to the graphics card to be drawn, and Sprites how many rectangles were drawn.
	Begins, Flushes, Sprites int
}

// TakeStats returns what the batch has done since it was last asked, and starts counting
// again.
func (sb *SpriteBatch) TakeStats() BatchStats {
	stats := sb.stats
	sb.stats = BatchStats{}

	return stats
}

// NewSpriteBatch returns a batch that draws to a window of the given size, with the given
// shader unless it is told to use another.
func NewSpriteBatch(shader *Shader, width, height float32) *SpriteBatch {
	n := SpriteBatchSize * numVerticesPerRect
	projectionMatrix := math.OrthoMatrix(0, width, 0, height, 1, -1)

	return &SpriteBatch{
		defaultShader:    shader,
		shader:           shader,
		viewMatrix:       math.IdentityMatrix,
		projectionMatrix: projectionMatrix,
		width:            width,
		height:           height,
		vertices:         make([]batchVertex, 0, n),
	}
}

func (sb *SpriteBatch) combinedMatrix() math.Matrix4f32 {
	return sb.projectionMatrix.Transpose().Multiply(sb.viewMatrix)
}

// SetViewMatrix draws what follows through the given matrix. What is held is sent first, with
// the matrix it was drawn with.
func (sb *SpriteBatch) SetViewMatrix(m math.Matrix4f32) {
	if m == sb.viewMatrix {
		return
	}

	sb.flush()
	sb.viewMatrix = m
}

// SetDeferred says whether End holds what was drawn instead of sending it. It is for a frame:
// the window's loop sets it for the views it renders and sends what is held before it swaps
// buffers. Held draws are sent, in the order they were made, when a texture, shader, blend
// mode, or matrix is changed, when the buffer is full, and by Flush, so anything else that
// changes where drawing goes or reads what has been drawn (a target, a read of pixels) sends
// them first.
func (sb *SpriteBatch) SetDeferred(deferred bool) {
	sb.deferred = deferred
}

// Flush sends what the batch holds to the graphics card now.
func (sb *SpriteBatch) Flush() {
	sb.flush()
}

// Begin starts a stretch of drawing. It sets nothing in GL: what a draw needs is set when it is
// sent, and only if it is not so already.
func (sb *SpriteBatch) Begin() {
	if sb.drawing {
		panic("already drawing")
	}

	sb.drawing = true
	sb.stats.Begins++
}

// End ends a stretch of drawing, and sends what was drawn unless the batch is deferred.
func (sb *SpriteBatch) End() {
	if !sb.drawing {
		panic("not drawing")
	}

	sb.drawing = false

	// What was set between Begin and End does not outlast it, so that a system that draws
	// next is not drawn with another's shader or blend. What was drawn with them is sent
	// first.
	if sb.shader != sb.defaultShader || sb.blend != BlendAlpha {
		sb.flush()
		sb.shader = sb.defaultShader
		sb.blend = BlendAlpha
	}

	if !sb.deferred {
		sb.flush()
	}
}

// SetShader draws what follows with the given shader, or with the default shader if it is
// nil. What is drawn so far is sent first, with the shader it was drawn with. It is only
// for between Begin and End, and End puts the default back.
//
// The shader is handed the batch's matrix and texture unit, and anything else it reads is
// the caller's to set on the shader (Shader.SetFloat and the others), before this or after.
func (sb *SpriteBatch) SetShader(shader *Shader) {
	if !sb.drawing {
		panic("not drawing")
	}

	if shader == nil {
		shader = sb.defaultShader
	}

	if shader == sb.shader {
		return
	}

	sb.flush()
	sb.shader = shader
}

// SetBlendMode draws what follows with the given blend mode. What is drawn so far is sent
// first. It is only for between Begin and End, and End puts BlendAlpha back.
func (sb *SpriteBatch) SetBlendMode(mode BlendMode) {
	if !sb.drawing {
		panic("not drawing")
	}

	if mode == sb.blend {
		return
	}

	sb.flush()
	sb.blend = mode
}

type DrawOptions struct {
	Color         Color
	Rotation      float32
	OriginX       float32
	OriginY       float32
	ScaleX        float32
	ScaleY        float32
	SpriteEffects SpriteEffects
}

type SpriteEffects uint8

const (
	SpriteEffectFlipHorizontal SpriteEffects = 1 << iota
	SpriteEffectFlipVertical
)

// DrawOptionFunc returns the given options with one of them changed. It takes and returns
// them by value so that they stay on the stack of the draw call: options handed to a
// function value by pointer are moved to the heap, once for every sprite drawn.
type DrawOptionFunc func(o DrawOptions) DrawOptions

func WithColor(color Color) DrawOptionFunc {
	return func(o DrawOptions) DrawOptions { o.Color = color; return o }
}

func WithRotation(rotation float32) DrawOptionFunc {
	return func(o DrawOptions) DrawOptions { o.Rotation = rotation; return o }
}

func WithOrigin(originX, originY float32) DrawOptionFunc {
	return func(o DrawOptions) DrawOptions { o.OriginX = originX; o.OriginY = originY; return o }
}

func WithScale(scaleX, scaleY float32) DrawOptionFunc {
	return func(o DrawOptions) DrawOptions { o.ScaleX = scaleX; o.ScaleY = scaleY; return o }
}

func WithSpriteEffects(spriteEffects SpriteEffects) DrawOptionFunc {
	return func(o DrawOptions) DrawOptions { o.SpriteEffects = spriteEffects; return o }
}

func (sb *SpriteBatch) Draw(texture Texture, x, y, w, h float32, optionFns ...DrawOptionFunc) {
	options := DrawOptions{
		Color:  White,
		ScaleX: 1,
		ScaleY: 1,
	}

	for _, fn := range optionFns {
		options = fn(options)
	}

	sb.DrawWithOptions(texture, x, y, w, h, options)
}

func (sb *SpriteBatch) DrawWithOptions(texture Texture, x, y, w, h float32, options DrawOptions) {
	if !sb.drawing {
		panic("not drawing")
	}

	sb.stats.Sprites++

	// Flush if we're changing textures or buffer is full
	if texture.ID != sb.textureID || len(sb.vertices) == cap(sb.vertices) {
		sb.flush()
	}

	sb.vertices = appendRect(sb.vertices, texture, x, y, w, h, options, sb.packed(options.Color))

	// Keep reference to texture for future flush
	sb.textureID = texture.ID
}

// packed returns the four bytes of a color, which are those of the last color it was asked
// for if that is this one.
func (sb *SpriteBatch) packed(color Color) uint32 {
	if color != sb.lastColor {
		sb.lastColor, sb.lastPacked = color, packColor(color)
	}

	return sb.lastPacked
}

// appendRect writes the four corners of a rectangle to the end of a list of vertices, as
// DrawWithOptions draws it: where it is, which part of a texture it is, and in what color, turned
// and scaled as the options say. It is the same for every rectangle whatever it is drawn
// with, and for text that is laid out ahead of the frame it is drawn in.
func appendRect(vertices []batchVertex, texture Texture, x, y, w, h float32, options DrawOptions, color uint32) []batchVertex {
	var (
		x1, y1 float32
		x2, y2 float32
		x3, y3 float32
		x4, y4 float32
		u1, v1 = texture.U1, texture.V1
		u2, v2 = texture.U2, texture.V2
	)

	fx1, fy1 := 0-options.OriginX, 0-options.OriginY
	fx2, fy2 := w-options.OriginX, h-options.OriginY

	if options.ScaleX != 1 || options.ScaleY != 1 {
		fx1 *= options.ScaleX
		fx2 *= options.ScaleX
		fy1 *= options.ScaleY
		fy2 *= options.ScaleY
	}

	if options.Rotation != 0 {
		sin := math.Sin32(options.Rotation)
		cos := math.Cos32(options.Rotation)

		applyRotation := func(x, y float32) (float32, float32) {
			return (cos*x - sin*y), (sin*x + cos*y)
		}

		x1, y1 = applyRotation(fx1, fy1)
		x2, y2 = applyRotation(fx2, fy1)
		x3, y3 = applyRotation(fx2, fy2)
		x4, y4 = applyRotation(fx1, fy2)
	} else {
		x1, y1 = fx1, fy1
		x2, y2 = fx2, fy1
		x3, y3 = fx2, fy2
		x4, y4 = fx1, fy2
	}

	x1, y1 = x1+x+options.OriginX, y1+y+options.OriginY
	x2, y2 = x2+x+options.OriginX, y2+y+options.OriginY
	x3, y3 = x3+x+options.OriginX, y3+y+options.OriginY
	x4, y4 = x4+x+options.OriginX, y4+y+options.OriginY

	if options.SpriteEffects&SpriteEffectFlipHorizontal != 0 {
		u1, u2 = u2, u1
	}
	if options.SpriteEffects&SpriteEffectFlipVertical != 0 {
		v1, v2 = v2, v1
	}

	var snap uint32
	if texture.Pixelated {
		snap = 1
	}

	// The corners, from the top left and clockwise, which are what quadIndices draws
	return append(vertices,
		batchVertex{x: x1, y: y1, u: u1, v: v1, color: color, snap: snap},
		batchVertex{x: x2, y: y2, u: u2, v: v1, color: color, snap: snap},
		batchVertex{x: x3, y: y3, u: u2, v: v2, color: color, snap: snap},
		batchVertex{x: x4, y: y4, u: u1, v: v2, color: color, snap: snap},
	)
}

// DrawFullscreen draws a texture over the whole of the window, or of the target that is being
// drawn into, in the space of the window and whatever the view matrix is: a camera's matrix
// is set aside for it and put back. It is how a target is drawn from, whole, to be shown or
// to be passed through a shader (SetShader). The options are those of Draw.
func (sb *SpriteBatch) DrawFullscreen(texture Texture, optionFns ...DrawOptionFunc) {
	view := sb.viewMatrix
	if view != math.IdentityMatrix {
		sb.SetViewMatrix(math.IdentityMatrix)
		defer sb.SetViewMatrix(view)
	}

	sb.Draw(texture, 0, 0, sb.width, sb.height, optionFns...)
}

// FillRect draws a rectangle of one color. It takes the options Draw does, such as a
// rotation, apart from a color.
func (sb *SpriteBatch) FillRect(x, y, w, h float32, color Color, optionFns ...DrawOptionFunc) {
	options := DrawOptions{
		ScaleX: 1,
		ScaleY: 1,
	}

	for _, fn := range optionFns {
		options = fn(options)
	}

	options.Color = color
	sb.DrawWithOptions(sb.whiteTexture(), x, y, w, h, options)
}

// DrawLine draws a line of one color from one point to another. The points are on the
// middle of its width, whatever its thickness.
func (sb *SpriteBatch) DrawLine(from, to math.Vector, thickness float32, color Color) {
	along := to.Sub(from)

	sb.FillRect(
		from.X, from.Y-thickness/2, along.Len(), thickness, color,
		WithRotation(math.Atan232(along.Y, along.X)),
		WithOrigin(0, thickness/2),
	)
}

// SetWhite says what rectangles and lines are drawn from: a texture of a single white pixel,
// which a sprite of an atlas is. Drawn from the atlas that sprites are, a rectangle between
// two of them is not a change of texture. Without it the batch makes a pixel of its own.
func (sb *SpriteBatch) SetWhite(white Texture) {
	sb.white = &white
}

// whiteTexture returns a texture of a single white pixel, which tinted with a color gives a
// shape of that color. It is made the first time something is filled, which is the first
// point at which a GL context is known to exist.
func (sb *SpriteBatch) whiteTexture() Texture {
	if sb.white == nil {
		pixel := image.NewRGBA(image.Rect(0, 0, 1, 1))
		pixel.Pix = []uint8{0xff, 0xff, 0xff, 0xff}

		texture := uploadTexture(pixel)
		sb.white = &texture
	}

	return *sb.white
}

func (sb *SpriteBatch) flush() {
	if len(sb.vertices) == 0 {
		return
	}

	sb.render()
	sb.vertices = sb.vertices[:0]
	sb.stats.Flushes++
}

// bind sets in GL what a draw of what the batch holds needs and is not set already: the
// program, what the program is told, and how it blends.
func (sb *SpriteBatch) bind() {
	if sb.used != sb.shader {
		sb.shader.Use()
		sb.used = sb.shader
	}

	sb.shader.prepare(sb.combinedMatrix())

	if !sb.blendApplied || sb.appliedBlend != sb.blend {
		sb.blend.apply()
		sb.appliedBlend, sb.blendApplied = sb.blend, true
	}
}

func (sb *SpriteBatch) render() {
	if sb.textureID == 0 {
		panic("texture is not set")
	}

	sb.bind()

	var (
		bufferSize = len(sb.vertices) * int(vertexSize)
		numRects   = int32(len(sb.vertices)) / numVerticesPerRect
	)

	if sb.vao == 0 {
		gl.GenVertexArrays(1, &sb.vao)
		gl.BindVertexArray(sb.vao)
		gl.GenBuffers(1, &sb.vbo)
		gl.BindBuffer(gl.ARRAY_BUFFER, sb.vbo)

		// The buffer of indices is recorded in the vertex array, and never changes
		indices := quadIndices(SpriteBatchSize)
		gl.GenBuffers(1, &sb.ibo)
		gl.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, sb.ibo)
		gl.BufferData(gl.ELEMENT_ARRAY_BUFFER, len(indices)*2, gl.Ptr(&indices[0]), gl.STATIC_DRAW)

		// The attribute layout is recorded in the vertex array, so it is set up only once
		for _, attr := range vertexAttributes {
			gl.EnableVertexAttribArray(attr.location)
			gl.VertexAttribPointerWithOffset(attr.location, attr.numValues, attr.kind, attr.normalized, vertexSize, attr.offset)
		}
	}

	gl.BindVertexArray(sb.vao)
	gl.BindBuffer(gl.ARRAY_BUFFER, sb.vbo)
	// A pointer to the first vertex and not the slice, which would be moved to the heap on
	// every flush to be handed over as an interface. flush never renders an empty batch.
	gl.BufferData(gl.ARRAY_BUFFER, bufferSize, unsafe.Pointer(&sb.vertices[0]), gl.STREAM_DRAW)

	gl.BindTexture(gl.TEXTURE_2D, sb.textureID)
	gl.DrawElements(gl.TRIANGLES, numRects*numIndicesPerRect, gl.UNSIGNED_SHORT, nil)
}

// quadIndices returns the indices that draw n rectangles of four corners each, in the order
// that Draw writes them (top left, top right, bottom right, bottom left): the triangle of the
// first, second, and fourth corner, and that of the second, third, and fourth. They are 16 bits,
// which holds the corners of a full buffer many times over.
func quadIndices(n int) []uint16 {
	indices := make([]uint16, 0, n*int(numIndicesPerRect))

	for i := range n {
		first := uint16(i * int(numVerticesPerRect))
		indices = append(indices, first, first+1, first+3, first+1, first+2, first+3)
	}

	return indices
}
