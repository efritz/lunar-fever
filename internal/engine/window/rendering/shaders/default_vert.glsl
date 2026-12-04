#version 410

uniform mat4 u_projView;

in vec2 Position;
in vec2 TexCoord;
in vec4 Color;

// Snap is one for a sprite that is to be taken from the texel it is over (Texture.Pixelated),
// and zero for one that is sampled as the texture is set to.
in float Snap;

out vec2 vTexCoord;
out vec4 vColor;
flat out float vSnap;

void main() {
    gl_Position = u_projView * vec4(Position, 0.0, 1.0);
    vTexCoord = TexCoord;
    vColor = Color;
    vSnap = Snap;
}
