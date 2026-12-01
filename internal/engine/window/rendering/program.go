package rendering

import (
	"fmt"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/go-gl/gl/all-core/gl"
)

type ShaderProgram struct {
	id               uint32
	vertexShaderID   uint32
	fragmentShaderID uint32

	// The uniforms are looked up once, when the program is linked, and the matrix is
	// handed to GL from a buffer of the program's own: both happen on every Begin of a
	// batch, where a lookup is a call into GL and a new buffer is garbage.
	textureLocation  int32
	projViewLocation int32
	projView         [16]float32
}

func NewShaderProgram(vertexShaderSource, fragmentShaderSource string) *ShaderProgram {
	program := gl.CreateProgram()
	vertexShader := compileShader(gl.VERTEX_SHADER, vertexShaderSource)
	fragmentShader := compileShader(gl.FRAGMENT_SHADER, fragmentShaderSource)

	for _, attrs := range vertexAttributes {
		gl.BindAttribLocation(program, attrs.location, gl.Str(attrs.name))
	}

	gl.AttachShader(program, vertexShader)
	gl.AttachShader(program, fragmentShader)
	gl.LinkProgram(program)

	if log, ok := glTestSuccess(program, gl.LINK_STATUS, glProgramLogFns); !ok {
		panic(fmt.Errorf("failed to link program: %s", log))
	}

	return &ShaderProgram{
		id:               program,
		vertexShaderID:   vertexShader,
		fragmentShaderID: fragmentShader,
		textureLocation:  uniformLocation(program, uTexture),
		projViewLocation: uniformLocation(program, uProjView),
	}
}

const (
	uTexture  = "u_texture" + null
	uProjView = "u_projView" + null
)

func uniformLocation(program uint32, name string) int32 {
	location := gl.GetUniformLocation(program, gl.Str(name))
	if location == -1 {
		panic(fmt.Errorf("unknown uniform variable %q", name))
	}

	return location
}

func (p *ShaderProgram) Use() {
	gl.UseProgram(p.id)
}

func (p *ShaderProgram) SetTexture() {
	gl.Uniform1i(p.textureLocation, 0)
}

func (p *ShaderProgram) SetProjectionMatrix(m math.Matrix4f32) {
	m.IntoBuffer(p.projView[:0])
	gl.UniformMatrix4fv(p.projViewLocation, 1, false, &p.projView[0])
}
