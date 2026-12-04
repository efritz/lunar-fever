#version 410

// A ring of displacement, drawn into the distortion buffer with additive blending. The
// sprite is a square that the ring is inside of, and u_ring says what the ring is:
//   x  the radius of the ring, as a fraction of the distance from the middle to the edge
//   y  how wide the ring is, in the same fraction
//   z  how far the ring moves what is under it at the middle of its width, in world units
// The picture is moved along the way out from the middle, so that it looks pulled in. It is
// a uniform and not the color of the sprite, which is four bytes from zero to one and cannot
// hold how far a ring moves what is under it. One ring is drawn at a time, then.

uniform vec4 u_ring;

in vec2 vTexCoord;

out vec4 fragColor;

void main() {
    vec2 fromMiddle = vTexCoord - vec2(0.5);
    float distance = length(fromMiddle) * 2.0;
    if (distance < 0.0001) {
        fragColor = vec4(0.0, 0.0, 0.0, 1.0);
        return;
    }

    float across = (distance - u_ring.x) / u_ring.y;
    float profile = exp(-across * across);
    vec2 outward = fromMiddle / (distance * 0.5);

    fragColor = vec4(outward * profile * u_ring.z, 0.0, 1.0);
}
