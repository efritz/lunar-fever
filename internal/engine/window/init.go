package window

import "runtime"

func init() {
	runtime.LockOSThread()
}
