#version 410

// The composite pass: the picture of the world, moved by what the effects have written into
// the distortion buffer. It is drawn over the whole window in place of the
// scene itself, and with nothing in the buffer it is that picture exactly.

uniform sampler2D u_texture;    // the scene, on unit 0
uniform sampler2D u_distortion; // how far to move what is under each pixel, in world units, on unit 1

uniform vec2 u_screen;  // the size of the window in units
uniform float u_zoom;   // how many units of the window a unit of the world is

in vec2 vTexCoord;
in vec4 vColor;

out vec4 fragColor;

void main() {
    // The distortion has the scene's orientation: a vertical coordinate that grows upward,
    // where the displacement it holds points down the window as y does in the world.
    vec2 displacement = texture(u_distortion, vTexCoord).xy * u_zoom;
    vec2 uv = vTexCoord + vec2(displacement.x, -displacement.y) / u_screen;

    fragColor = texture(u_texture, uv);
}
