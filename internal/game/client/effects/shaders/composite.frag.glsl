#version 410

// The composite pass: the picture of the world, moved by what the effects have written into
// the distortion buffer and crossed by the white streaks of the wind. It is drawn over the whole window in place of the
// scene itself, and with nothing in the buffer and no wind it is that picture exactly.

uniform sampler2D u_texture;    // the scene, on unit 0
uniform sampler2D u_distortion; // how far to move what is under each pixel, in world units, on unit 1
uniform sampler2D u_flow;       // the way the air goes on each tile of the map, on unit 2

uniform vec2 u_screen;  // the size of the window in units
uniform float u_zoom;   // how many units of the window a unit of the world is
uniform vec4 u_view;    // the part of the world the window shows: x, y, width, height
uniform vec2 u_mapSize; // the size of the map, which the flow covers, in units of the world
uniform float u_time;   // seconds, for what moves

in vec2 vTexCoord;
in vec4 vColor;

out vec4 fragColor;

float hash(vec2 p) {
    p = fract(p * vec2(123.34, 456.21));
    p += dot(p, p + 45.32);
    return fract(p.x * p.y);
}

// value noise: smooth, from zero to one, with a feature about a unit across
float noise(vec2 p) {
    vec2 cell = floor(p);
    vec2 f = fract(p);
    f = f * f * (3.0 - 2.0 * f);

    return mix(
        mix(hash(cell), hash(cell + vec2(1.0, 0.0)), f.x),
        mix(hash(cell + vec2(0.0, 1.0)), hash(cell + vec2(1.0, 1.0)), f.x),
        f.y
    );
}

// whiteStreaks is the brightness of thin lines that go along the flow, from zero to one.
// The lines move at speeds that are the same everywhere and at every time, so that they go
// along the flow, from where the air is to where it goes, whatever the strength of the wind
// at each point: a speed that changed with the strength would, multiplied by the time, shear
// the pattern and run it backwards where the wind falls.
float whiteStreaks(vec2 world, vec2 along) {
    vec2 across = vec2(-along.y, along.x);
    float a = dot(world, along);
    float b = dot(world, across);
    float total = 0.0;
    // four lanes of lines, each at its own speed, thin across and long along
    for (int i = 0; i < 4; i++) {
        float speed = 500.0 + 200.0 * float(i);
        float n = noise(vec2((a - u_time * speed) / (150.0 + 50.0 * float(i)), b / (3.0 + 1.2 * float(i)) + 31.0 * float(i)));
        total += smoothstep(0.66, 0.84, n) * 0.8;
    }
    return clamp(total, 0.0, 1.0);
}

void main() {
    vec2 screenUV = vec2(vTexCoord.x, 1.0 - vTexCoord.y);
    vec2 world = u_view.xy + screenUV * u_view.zw;

    // The distortion has the scene's orientation: a vertical coordinate that grows upward,
    // where the displacement it holds points down the window as y does in the world.
    vec2 displacement = texture(u_distortion, vTexCoord).xy * u_zoom;
    vec2 uv = vTexCoord + vec2(displacement.x, -displacement.y) / u_screen;

    vec4 color = texture(u_texture, uv);

    vec2 uvw = world / u_mapSize;
    if (uvw.x >= 0.0 && uvw.y >= 0.0 && uvw.x <= 1.0 && uvw.y <= 1.0) {
        vec2 flow = texture(u_flow, uvw).xy;
        float magnitude = length(flow);
        if (magnitude > 0.0001) {
            // a square root, so that the faint air far from the hole is still seen, and a
            // fade that is zero where the wind is, so that the streaks end in nothing
            float strength = sqrt(clamp(magnitude / 2.0, 0.0, 1.0));
            float fade = smoothstep(0.0, 0.6, strength);

            // and one that is zero at the edge of the map, where the flow ends
            vec2 toEdge = min(uvw, 1.0 - uvw) * u_mapSize;
            fade *= smoothstep(0.0, 256.0, min(toEdge.x, toEdge.y));

            float w = whiteStreaks(world, flow / magnitude);
            color.rgb = mix(color.rgb, vec3(1.0), w * 0.65 * fade);
        }
    }

    fragColor = color;
}
