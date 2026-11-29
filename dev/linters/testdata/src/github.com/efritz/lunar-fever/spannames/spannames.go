package spannames

import (
	"fmt"

	"github.com/efritz/lunar-fever/internal/engine/core/telemetry"
)

const frame = "frame"

type system struct{}

func names(id int, name string) {
	telemetry.Start("update").End()
	telemetry.Start("collision_resolution").End()
	telemetry.Start(frame).End()
	telemetry.Start("frame" + "_tail").End()
	telemetry.StartFor(system{}).End()
	telemetry.StartFor(name).End()

	telemetry.Start(name).End()                      // want `span name is not a constant`
	telemetry.Start(fmt.Sprintf("npc_%d", id)).End() // want `span name is not a constant`
	telemetry.Start("Update").End()                  // want `"Update" is not lower_snake_case`
	telemetry.Start("frame/update").End()            // want `"frame/update" is not lower_snake_case`
	telemetry.Start("gameplay.System").End()         // want `"gameplay.System" is not lower_snake_case`
	telemetry.Start("").End()                        // want `"" is not lower_snake_case`
}
