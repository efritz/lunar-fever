package rendering

import (
	"fmt"
	"strings"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/go-gl/gl/all-core/gl"
)

// Shader is a vertex and a fragment shader linked into a program, which the sprite batch
// can draw with (SpriteBatch.SetShader).
//
// The batch's vertices are fixed, so a shader reads them under the names and in the layout
// that the default shaders do: `in vec2 Position`, `in vec2 TexCoord`, `in vec4 Color`, and
// `in float Snap`, which only the default fragment shader reads (see Texture.Pixelated).
// The two uniforms the batch itself sets are `uniform sampler2D u_texture`, always unit 0,
// and `uniform mat4 u_projView`. A shader that declares neither (a fullscreen pass with a
// vertex shader of its own) is told of neither. Any other uniform is the caller's, set by
// name before or while the shader is in use.
type Shader struct {
	id               uint32
	vertexShaderID   uint32
	fragmentShaderID uint32

	// uniforms holds the location of each uniform that has been asked for, which is -1 for
	// one the program does not have. A lookup is a call into GL, and a setter is called on
	// every frame, so each name is looked up once.
	uniforms map[string]int32

	// The two uniforms of the batch are looked up when the program is linked, since the
	// batch sets them on every Begin. The matrix is handed to GL from a buffer of the
	// shader's own, which is garbage otherwise.
	textureLocation  int32
	projViewLocation int32
	projView         [16]float32

	// What the batch has told the program, so that it is told again only when it changes: the
	// sampler is pointed at unit 0 once, and the matrix is the last one given.
	texturePointed bool
	matrix         math.Matrix4f32
	matrixGiven    bool
}

// NewShader compiles and links a program from the source of its two shaders. It returns the
// log of the compiler or the linker if either fails.
func NewShader(vertexShaderSource, fragmentShaderSource string) (*Shader, error) {
	vertexShader, err := compileShader(gl.VERTEX_SHADER, vertexShaderSource)
	if err != nil {
		return nil, fmt.Errorf("vertex shader: %w", err)
	}

	fragmentShader, err := compileShader(gl.FRAGMENT_SHADER, fragmentShaderSource)
	if err != nil {
		gl.DeleteShader(vertexShader)
		return nil, fmt.Errorf("fragment shader: %w", err)
	}

	program := gl.CreateProgram()
	for _, attrs := range vertexAttributes {
		gl.BindAttribLocation(program, attrs.location, gl.Str(attrs.name))
	}

	gl.AttachShader(program, vertexShader)
	gl.AttachShader(program, fragmentShader)
	gl.LinkProgram(program)

	if log, ok := glTestSuccess(program, gl.LINK_STATUS, glProgramLogFns); !ok {
		gl.DeleteProgram(program)
		gl.DeleteShader(vertexShader)
		gl.DeleteShader(fragmentShader)
		return nil, fmt.Errorf("failed to link program: %s", strings.TrimRight(log, "\x00\n "))
	}

	s := &Shader{
		id:               program,
		vertexShaderID:   vertexShader,
		fragmentShaderID: fragmentShader,
		uniforms:         map[string]int32{},
	}
	s.textureLocation = s.location(uTexture)
	s.projViewLocation = s.location(uProjView)

	return s, nil
}

// NewDefaultShader returns the shader that sprites are drawn with unless the batch is told
// otherwise: each pixel is the texture times the color of the sprite.
func NewDefaultShader() (*Shader, error) {
	return NewShader(vertexShaderSource, fragmentShaderSource)
}

// NewSpriteShader returns a shader with the vertex shader that sprites are drawn with and a
// fragment shader of the caller's. The fragment shader reads `vTexCoord`, the position in
// the sprite's texture, and `vColor`, the sprite's color. A color is held as four bytes, so
// what reaches the fragment shader is each part to the nearest 256th and from zero to one:
// it is no place for a number that is outside of that, or that has to be exact. A shader that
// draws a shape of its own takes what it needs as a uniform (SetVec4 and the others), which
// is read when what the batch holds is sent, so a draw that wants its own is followed by
// SpriteBatch.Flush before the uniform changes.
func NewSpriteShader(fragmentShaderSource string) (*Shader, error) {
	return NewShader(vertexShaderSource, fragmentShaderSource)
}

// Delete frees the program. The shader is not used again.
func (s *Shader) Delete() {
	gl.DeleteProgram(s.id)
	gl.DeleteShader(s.vertexShaderID)
	gl.DeleteShader(s.fragmentShaderID)
}

const (
	uTexture  = "u_texture"
	uProjView = "u_projView"
)

// location returns where a uniform is in the program, or -1 if it has none. A uniform that a
// shader declares and never reads is optimized away, so it has none either.
func (s *Shader) location(name string) int32 {
	if location, ok := s.uniforms[name]; ok {
		return location
	}

	location := gl.GetUniformLocation(s.id, gl.Str(name+null))
	s.uniforms[name] = location
	return location
}

// HasUniform returns true if the program has a uniform of the name and reads it.
func (s *Shader) HasUniform(name string) bool {
	return s.location(name) != -1
}

// Use makes the program the one that draws.
func (s *Shader) Use() {
	gl.UseProgram(s.id)
}

// SetTexture points the shader's sampler at texture unit 0, where the batch binds the
// texture it draws.
func (s *Shader) SetTexture() {
	gl.ProgramUniform1i(s.id, s.textureLocation, 0)
	s.texturePointed = true
}

func (s *Shader) SetProjectionMatrix(m math.Matrix4f32) {
	m.IntoBuffer(s.projView[:0])
	gl.ProgramUniformMatrix4fv(s.id, s.projViewLocation, 1, false, &s.projView[0])
	s.matrix, s.matrixGiven = m, true
}

// prepare gives the program what the batch draws it with, for a draw that is about to be sent:
// the sampler, and the matrix, each only if it is not what the program was last given.
func (s *Shader) prepare(m math.Matrix4f32) {
	if !s.texturePointed {
		s.SetTexture()
	}

	if !s.matrixGiven || s.matrix != m {
		s.SetProjectionMatrix(m)
	}
}

// The setters below set a uniform by name, whether or not the program is the one in use. A
// name the program does not have is ignored, so a shader can be edited without its callers
// being: use HasUniform to find out which.

func (s *Shader) SetInt(name string, value int32) {
	gl.ProgramUniform1i(s.id, s.location(name), value)
}

func (s *Shader) SetFloat(name string, value float32) {
	gl.ProgramUniform1f(s.id, s.location(name), value)
}

func (s *Shader) SetVec2(name string, value math.Vector) {
	gl.ProgramUniform2f(s.id, s.location(name), value.X, value.Y)
}

func (s *Shader) SetColor(name string, value Color) {
	gl.ProgramUniform4f(s.id, s.location(name), value.R, value.G, value.B, value.A)
}

func (s *Shader) SetVec4(name string, x, y, z, w float32) {
	gl.ProgramUniform4f(s.id, s.location(name), x, y, z, w)
}
