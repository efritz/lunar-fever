package screenshot

import (
	"fmt"
	"sort"
	"strings"

	"github.com/go-gl/glfw/v3.3/glfw"
)

// keyNames are the names that a script gives keys, in lower case.
var keyNames = func() map[string]glfw.Key {
	names := map[string]glfw.Key{
		"escape":    glfw.KeyEscape,
		"esc":       glfw.KeyEscape,
		"enter":     glfw.KeyEnter,
		"return":    glfw.KeyEnter,
		"tab":       glfw.KeyTab,
		"backtick":  glfw.KeyGraveAccent,
		"grave":     glfw.KeyGraveAccent,
		"space":     glfw.KeySpace,
		"backspace": glfw.KeyBackspace,
		"up":        glfw.KeyUp,
		"down":      glfw.KeyDown,
		"left":      glfw.KeyLeft,
		"right":     glfw.KeyRight,
		"shift":     glfw.KeyLeftShift,
		"control":   glfw.KeyLeftControl,
		"ctrl":      glfw.KeyLeftControl,
		"cmd":       glfw.KeyLeftSuper,
		"super":     glfw.KeyLeftSuper,
	}

	for r := 'a'; r <= 'z'; r++ {
		names[string(r)] = glfw.KeyA + glfw.Key(r-'a')
	}
	for r := '0'; r <= '9'; r++ {
		names[string(r)] = glfw.Key0 + glfw.Key(r-'0')
	}

	return names
}()

// lookupKey returns the key with the given name, which is not case sensitive.
func lookupKey(name string) (glfw.Key, error) {
	if key, ok := keyNames[strings.ToLower(name)]; ok {
		return key, nil
	}

	names := make([]string, 0, len(keyNames))
	for name := range keyNames {
		names = append(names, name)
	}
	sort.Strings(names)

	return 0, fmt.Errorf("no key is called %q, and those that are are %s", name, strings.Join(names, " "))
}

// keyName returns what a script calls a key. Where it has more than one name it is the first
// of them in order, so that a message says the same thing each time.
func keyName(key glfw.Key) string {
	var names []string
	for name, k := range keyNames {
		if k == key {
			names = append(names, name)
		}
	}

	if len(names) == 0 {
		return fmt.Sprintf("%d", key)
	}

	sort.Strings(names)
	return names[0]
}
