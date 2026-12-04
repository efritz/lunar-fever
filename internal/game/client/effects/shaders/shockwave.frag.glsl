#version 410

// A ring of displacement, drawn into the distortion buffer with additive blending. The
// sprite is a square that the ring is inside of, and its color says what the ring is:
//   r  the radius of the ring, as a fraction of the distance from the middle to the edge
//   g  how wide the ring is, in the same fraction
//   b  how far the ring moves what is under it at the middle of its width, in world units
// The picture is moved along the way out from the middle, so that it looks pulled in.

in vec2 vTexCoord;
in vec4 vColor;

out vec4 fragColor;

void main() {
    vec2 fromMiddle = vTexCoord - vec2(0.5);
    float distance = length(fromMiddle) * 2.0;
    if (distance < 0.0001) {
        fragColor = vec4(0.0, 0.0, 0.0, 1.0);
        return;
    }

    float across = (distance - vColor.r) / vColor.g;
    float profile = exp(-across * across);
    vec2 outward = fromMiddle / (distance * 0.5);

    fragColor = vec4(outward * profile * vColor.b, 0.0, 1.0);
}
