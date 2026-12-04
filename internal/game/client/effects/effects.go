// Package effects changes the picture of the world as a picture, after it is drawn and
// before what is laid over it is: the wind that a burst of air makes, and the shockwave of a
// breach.
//
// The world is drawn into a target of its own. The effects draw into a second, the
// distortion buffer, how far each pixel of the first is to be moved, and the composite pass
// draws the first over the window moved by the second. The effects are all in world units,
// drawn with the camera's matrix like anything else in the world, and so follow it.
package effects
