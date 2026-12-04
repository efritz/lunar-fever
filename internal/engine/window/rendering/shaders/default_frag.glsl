#version 410

uniform sampler2D u_texture;

in vec2 vTexCoord;
in vec4 vColor;
flat in float vSnap;

out vec4 fragColor;

void main() {
    vec2 uv = vTexCoord;

    // A sprite of an atlas is drawn as if it were not smoothed: from the middle of the texel
    // that the point is in, where a linear filter gives that texel and nothing of its
    // neighbors, which is what a nearest filter gives.
    if (vSnap > 0.5) {
        vec2 size = vec2(textureSize(u_texture, 0));
        uv = (floor(uv * size) + 0.5) / size;
    }

    fragColor = vColor * texture(u_texture, uv);
}
