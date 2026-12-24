#version 410

// The composite pass: the picture of the world, moved by what the effects have written into
// the distortion buffer and by the wind. It is drawn over the whole window in place of the
// scene itself, and with nothing in the buffer and no wind it is that picture exactly.

uniform sampler2D u_texture;    // the scene, on unit 0
uniform sampler2D u_distortion; // how far to move what is under each pixel, in world units, on unit 1
uniform sampler2D u_flow;       // the way the air goes on each tile of the map, on unit 2

uniform vec2 u_screen;  // the size of the window in units
uniform float u_zoom;   // how many units of the window a unit of the world is
uniform vec4 u_view;    // the part of the world the window shows: x, y, width, height
uniform vec2 u_mapSize; // the size of the map, which the flow covers, in units of the world
uniform float u_time;   // seconds, for what moves
uniform int u_style;    // PROTOTYPE: 0 heat shimmer (today), 1 white streaks, 2 streaks and a push along the flow, 3 motion smear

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

// streaks is the strength of the wind at a point, which is the sum of two layers of streaks
// that are long along the way the air goes and short across it, and move along it. A layer
// is moved by taking its noise from further back along the flow as time goes on, and is
// begun again when it has gone a cycle, so it has to be faded out as it begins again: two
// layers half a cycle apart fade into each other, so one is always at full.
float streaks(vec2 world, vec2 along, float speed) {
    vec2 across = vec2(-along.y, along.x);
    float a = dot(world, along);
    float b = dot(world, across);

    float cycle = fract(u_time * speed);
    float other = fract(u_time * speed + 0.5);
    float weight = 1.0 - abs(2.0 * cycle - 1.0);

    float first = noise(vec2(a / 70.0 - cycle * 2.0, b / 11.0));
    float second = noise(vec2(a / 70.0 - other * 2.0, b / 11.0) + 17.3);

    return mix(second, first, weight);
}

// wind returns how far the wind moves the picture at a point of the world, in units of it.
vec2 wind(vec2 world) {
    vec2 uv = world / u_mapSize;
    if (uv.x < 0.0 || uv.y < 0.0 || uv.x > 1.0 || uv.y > 1.0) {
        return vec2(0.0);
    }

    vec2 flow = texture(u_flow, uv).xy;
    float magnitude = length(flow);
    if (magnitude < 0.02) {
        return vec2(0.0);
    }

    vec2 along = flow / magnitude;
    vec2 across = vec2(-along.y, along.x);
    float strength = clamp(magnitude / 2.0, 0.0, 1.0);

    // Faster where it blows harder: a cycle is two cells of the noise, about 140 units
    float n = streaks(world, along, 0.9 + 1.6 * strength);

    // Mostly across the streaks, so that they shimmer, and a little along them
    return (across * (n - 0.5) * 2.0 + along * (n - 0.5) * 0.6) * 9.0 * strength;
}

// whiteStreaks is the brightness of thin lines that go along the flow, from zero to one.
float whiteStreaks(vec2 world, vec2 along, float strength) {
    vec2 across = vec2(-along.y, along.x);
    float a = dot(world, along);
    float b = dot(world, across);
    float total = 0.0;
    // three lanes of lines, each at its own speed, thin across and long along
    for (int i = 0; i < 3; i++) {
        float speed = (260.0 + 140.0 * float(i)) * (0.5 + strength);
        float n = noise(vec2((a - u_time * speed) / (110.0 + 40.0 * float(i)), b / (5.0 + 2.0 * float(i)) + 31.0 * float(i)));
        total += smoothstep(0.72, 0.9, n);
    }
    return clamp(total, 0.0, 1.0);
}

void main() {
    vec2 screenUV = vec2(vTexCoord.x, 1.0 - vTexCoord.y);
    vec2 world = u_view.xy + screenUV * u_view.zw;

    // The distortion has the scene's orientation: a vertical coordinate that grows upward,
    // where the displacement it holds points down the window as y does in the world.
    vec2 shimmer = u_style == 0 ? wind(world) : vec2(0.0);
    vec2 flow = vec2(0.0);
    float magnitude = 0.0;
    vec2 uvw = world / u_mapSize;
    if (u_style != 0 && uvw.x >= 0.0 && uvw.y >= 0.0 && uvw.x <= 1.0 && uvw.y <= 1.0) {
        flow = texture(u_flow, uvw).xy;
        magnitude = length(flow);
    }
    vec2 along = magnitude > 0.02 ? flow / magnitude : vec2(1.0, 0.0);
    float strength = magnitude > 0.02 ? clamp(magnitude / 2.0, 0.0, 1.0) : 0.0;
    if (u_style == 2) {
        shimmer = along * 3.0 * strength * (noise(world / 40.0 - along * u_time * 3.0) - 0.5);
    }

    vec2 displacement = (texture(u_distortion, vTexCoord).xy + shimmer) * u_zoom;
    vec2 uv = vTexCoord + vec2(displacement.x, -displacement.y) / u_screen;

    vec4 color = texture(u_texture, uv);

    if (u_style == 3 && strength > 0.0) {
        // smear: average the picture along the flow, further where it blows harder
        vec2 step = vec2(along.x, -along.y) * (10.0 * strength * u_zoom) / u_screen;
        vec4 sum = color;
        for (int i = 1; i <= 4; i++) {
            sum += texture(u_texture, uv + step * float(i)) + texture(u_texture, uv - step * float(i));
        }
        color = sum / 9.0;
    }

    if (u_style == 1 || u_style == 2) {
        float w = whiteStreaks(world, along, strength) * smoothstep(0.03, 0.4, strength);
        color.rgb = mix(color.rgb, vec3(1.0), w * 0.55 * min(1.0, strength * 1.5 + 0.2));
    }
    if (u_style == 3 && strength > 0.0) {
        float w = whiteStreaks(world, along, strength) * smoothstep(0.03, 0.4, strength);
        color.rgb = mix(color.rgb, vec3(1.0), w * 0.3);
    }

    fragColor = color;
}
