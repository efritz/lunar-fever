package effects

import (
	_ "embed"
	"fmt"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/core/telemetry"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
)

//go:embed shaders/composite.frag.glsl
var compositeSource string

// distortionDivisor is how many times smaller than the window the distortion buffer is on
// each side. What it holds is smooth, so a quarter of the pixels do, and it is the cost of
// every pass the effects make.
const distortionDivisor = 2

// Composite draws a frame of the world: the world into the scene target, the effects into the
// distortion buffer, and the first over the window, moved by the second. Its targets and
// shader are made on the first frame, which is on the game's thread with a window, and
// freed by Exit.
type Composite struct {
	*client.GameContext

	scene      *rendering.Target
	distortion *rendering.Target
	shader     *rendering.Shader
}

func NewComposite(ctx *client.GameContext) *Composite {
	return &Composite{GameContext: ctx}
}

// Exit frees what was made.
func (c *Composite) Exit() {
	if c.scene != nil {
		c.scene.Delete()
		c.distortion.Delete()
		c.shader.Delete()
		c.scene, c.distortion, c.shader = nil, nil, nil
	}
}

// Render draws a frame: the systems of the scene into the scene target, those of the effects
// into the distortion buffer, and then the first over the window, moved by the second. Both
// are drawn with the camera's matrix, and the batch is left with the matrix of the window.
//
// A frame in which nothing moves the picture (calm is true: no effect is writing to the
// distortion buffer) is the scene drawn over the window itself, which is
// the picture the composite pass would copy to it unchanged, without the target, the buffer, or
// the pass.
func (c *Composite) Render(elapsedMs int64, scene, distortion *system.Manager, calm bool) error {
	if c.scene == nil {
		if err := c.build(); err != nil {
			return err
		}
	}

	if calm {
		drawing := telemetry.Start("scene")
		rendering.Clear(rendering.Black)
		c.SpriteBatch.SetViewMatrix(c.Camera.ViewMatrix())
		scene.Process(elapsedMs)
		c.SpriteBatch.SetViewMatrix(math.IdentityMatrix)
		drawing.End()

		return nil
	}

	drawing := telemetry.Start("scene")
	c.drawInto(c.scene, rendering.Color{}, elapsedMs, scene)
	drawing.End()

	distorting := telemetry.Start("distortion")
	c.drawInto(c.distortion, rendering.Color{}, elapsedMs, distortion)
	distorting.End()

	compositing := telemetry.Start("composite")
	defer compositing.End()

	bounds := c.Camera.Bounds()
	drawComposite(c.SpriteBatch, c.shader, compositeInputs{
		scene:      c.scene.Texture(),
		distortion: c.distortion.Texture(),
		screen:     math.Vector{X: c.Width, Y: c.Height},
		zoom:       c.Width / bounds.Width(),
	})

	return nil
}

// drawInto clears a target to a color and draws the systems of a manager into it through the
// camera.
func (c *Composite) drawInto(target *rendering.Target, clear rendering.Color, elapsedMs int64, systems *system.Manager) {
	c.Targets.Push(target)
	rendering.Clear(clear)
	c.SpriteBatch.SetViewMatrix(c.Camera.ViewMatrix())
	systems.Process(elapsedMs)
	c.SpriteBatch.SetViewMatrix(math.IdentityMatrix)
	c.Targets.Pop()
}

func (c *Composite) build() (err error) {
	defer func() {
		if err != nil {
			c.Exit()
		}
	}()

	if c.scene, err = rendering.NewTarget(c.FramebufferWidth, c.FramebufferHeight, rendering.TargetRGBA8); err != nil {
		return fmt.Errorf("scene target: %w", err)
	}

	// What is in the buffer points either way and may be more than one, so it is floats, and
	// it is smooth, so it is blended from its pixels where the scene is not.
	width, height := max(1, c.FramebufferWidth/distortionDivisor), max(1, c.FramebufferHeight/distortionDivisor)
	if c.distortion, err = rendering.NewTarget(width, height, rendering.TargetRGBA16F); err != nil {
		return fmt.Errorf("distortion target: %w", err)
	}
	c.distortion.Texture().SetFilter(rendering.FilterLinear)

	if c.shader, err = rendering.NewSpriteShader(compositeSource); err != nil {
		return fmt.Errorf("composite shader: %w", err)
	}

	return nil
}

// compositeInputs is what the composite pass draws from.
type compositeInputs struct {
	// scene is the picture of the world, and distortion how far to move each part of it.
	scene, distortion rendering.Texture

	// screen is the size of the window in units, zoom how many of them a unit of the world
	// is.
	screen math.Vector
	zoom   float32
}

// drawComposite draws the scene over the whole of what is drawn into, moved by the
// distortion.
func drawComposite(batch *rendering.SpriteBatch, shader *rendering.Shader, in compositeInputs) {
	shader.SetVec2("u_screen", in.screen)
	shader.SetFloat("u_zoom", in.zoom)

	shader.SetInt("u_distortion", 1)
	rendering.BindTexture(1, in.distortion)

	batch.Begin()
	batch.SetBlendMode(rendering.BlendOpaque)
	batch.SetShader(shader)
	batch.DrawFullscreen(in.scene)
	batch.End()
}
