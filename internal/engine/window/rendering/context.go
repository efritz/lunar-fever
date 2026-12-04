package rendering

import (
	_ "embed"
	"fmt"
	"image"

	"github.com/go-gl/gl/all-core/gl"
	"github.com/go-gl/glfw/v3.3/glfw"
)

// Config is what a game tells the engine about its window and its art. The engine has no
// title, size, font, or texture of its own.
type Config struct {
	// Title is the title of the window, and Width and Height its size in pixels.
	Title  string
	Width  int
	Height int

	// Font is the name of the font that all text is drawn in.
	Font string

	// Hidden makes the window without showing it. It is drawn into and read back as any is,
	// and a program that takes screenshots of the game does not put a window on a screen.
	Hidden bool

	// Assets is where textures and fonts are loaded from by name.
	Assets Assets
}

// Assets is where a game keeps its art.
type Assets interface {
	LoadTexture(name string) (*image.RGBA, error)
	LoadFont(name string) ([]byte, error)

	// LoadManifest returns manifest.json of the atlas, and LoadAtlasImage an image that it
	// names by file. They are what dev/atlaspack wrote.
	LoadManifest() ([]byte, error)
	LoadAtlasImage(file string) (*image.RGBA, error)
}

// The sprites that the engine itself asks of an atlas: the space kept for the glyphs of the
// font, and a pixel of white that rectangles and lines are drawn from.
const (
	atlasGlyphs = "glyphs"
	atlasWhite  = "white"
)

// The shaders are the engine's own: a sprite batch draws every sprite with them.
var (
	//go:embed shaders/default_vert.glsl
	vertexShaderSource string

	//go:embed shaders/default_frag.glsl
	fragmentShaderSource string
)

type Context struct {
	Window *glfw.Window

	// Width and Height are the size of the window, which is also what a camera shows at a
	// zoom of one.
	Width  float32
	Height float32

	// FramebufferWidth and FramebufferHeight are the size of the window's framebuffer in
	// pixels, which is what a viewport or a target the size of the window has to be. It is
	// the size of the window on most displays and twice that on a retina one.
	FramebufferWidth  int
	FramebufferHeight int

	TextureLoader *TextureLoader
	SpriteBatch   *SpriteBatch

	// Atlas holds the sprites of the game and their groups. It is loaded once, with the
	// window, and no frame loads anything.
	Atlas *Atlas

	// Targets is where drawing goes: the window, or the target that a pass has pushed.
	Targets *TargetStack

	// Font is the font that all text is drawn in, through the sprite batch. It is loaded once:
	// every load draws each of its glyphs into an image.
	Font *Font
}

func InitContext(config Config) (Context, error) {
	window, err := initGlfw(config)
	if err != nil {
		return Context{}, err
	}

	framebufferWidth, framebufferHeight := window.GetFramebufferSize()

	if err := initOpenGL(framebufferWidth, framebufferHeight); err != nil {
		return Context{}, err
	}

	defaultShader, err := NewDefaultShader()
	if err != nil {
		return Context{}, fmt.Errorf("default shader: %w", err)
	}

	font, err := LoadFont(config.Assets, config.Font)
	if err != nil {
		return Context{}, err
	}

	atlas, err := LoadAtlas(config.Assets)
	if err != nil {
		return Context{}, err
	}

	// The glyphs of the font are written into the space the atlas kept for them, so that text
	// is drawn from the image that sprites are, and a rectangle from its white pixel, without
	// a change of texture between them.
	if err := font.atlas.placeIn(atlas, atlasGlyphs); err != nil {
		return Context{}, fmt.Errorf("font: %w", err)
	}

	spriteBatch := NewSpriteBatch(defaultShader, float32(config.Width), float32(config.Height))
	spriteBatch.SetWhite(atlas.Sprite(atlasWhite))

	return Context{
		Window: window,
		Width:  float32(config.Width),
		Height: float32(config.Height),

		FramebufferWidth:  framebufferWidth,
		FramebufferHeight: framebufferHeight,

		TextureLoader: NewTextureLoader(config.Assets),
		SpriteBatch:   spriteBatch,
		Atlas:         atlas,
		Targets:       NewTargetStack(spriteBatch, framebufferWidth, framebufferHeight),
		Font:          font,
	}, nil
}

func initGlfw(config Config) (*glfw.Window, error) {
	if err := glfw.Init(); err != nil {
		return nil, err
	}

	glfw.WindowHint(glfw.Resizable, glfw.False)
	if config.Hidden {
		glfw.WindowHint(glfw.Visible, glfw.False)
	}
	glfw.WindowHint(glfw.ContextVersionMajor, 4)
	glfw.WindowHint(glfw.ContextVersionMinor, 1)
	glfw.WindowHint(glfw.OpenGLProfile, glfw.OpenGLCoreProfile)
	glfw.WindowHint(glfw.OpenGLForwardCompatible, glfw.True)

	window, err := glfw.CreateWindow(config.Width, config.Height, config.Title, nil, nil)
	if err != nil {
		return nil, err
	}

	window.MakeContextCurrent()

	// The game loop paces frames itself. Left to the platform default, the swap waits for the
	// display, which holds the loop to the display's refresh rate.
	glfw.SwapInterval(0)

	return window, nil
}

func initOpenGL(framebufferWidth, framebufferHeight int) error {
	if err := gl.Init(); err != nil {
		return err
	}

	gl.Enable(gl.BLEND)
	gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)

	// The viewport is in pixels of the framebuffer and not in units of the window. What is
	// drawn is placed by the batch's own matrices, so nothing else is set up here.
	gl.Viewport(0, 0, int32(framebufferWidth), int32(framebufferHeight))
	return nil
}
