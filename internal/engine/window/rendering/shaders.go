package rendering

import (
	"fmt"
	"strings"

	"github.com/go-gl/gl/all-core/gl"
)

// compileShader compiles the source of one shader, and returns the compiler's log if it
// does not compile.
func compileShader(shaderType uint32, source string) (uint32, error) {
	// gl.Strs copies the bytes of a string and puts no terminator after them, whatever its
	// documentation says, so the length is given and nothing depends on one.
	csources, free := gl.Strs(source)
	defer free()
	length := int32(len(source))

	shader := gl.CreateShader(shaderType)
	gl.ShaderSource(shader, 1, csources, &length)
	gl.CompileShader(shader)

	if log, ok := glTestSuccess(shader, gl.COMPILE_STATUS, glShaderLogFns); !ok {
		gl.DeleteShader(shader)
		return 0, fmt.Errorf("failed to compile shader: %s", strings.TrimRight(log, "\x00\n "))
	}

	return shader, nil
}

type glProgramShaderLogFns struct {
	getiv      func(id uint32, pname uint32, params *int32)
	getInfoLog func(id uint32, bufSize int32, length *int32, infoLog *uint8)
}

var (
	glProgramLogFns = glProgramShaderLogFns{gl.GetProgramiv, gl.GetProgramInfoLog}
	glShaderLogFns  = glProgramShaderLogFns{gl.GetShaderiv, gl.GetShaderInfoLog}
)

func glTestSuccess(id uint32, pname uint32, fns glProgramShaderLogFns) (string, bool) {
	var status int32
	fns.getiv(id, pname, &status)

	if status != gl.FALSE {
		return "", true
	}

	var logLength int32
	fns.getiv(id, gl.INFO_LOG_LENGTH, &logLength)
	log := strings.Repeat("\x00", int(logLength)+1)
	fns.getInfoLog(id, logLength, nil, gl.Str(log))

	return log, false
}
