package simulation

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"strings"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	imagefont "golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

var (
	simColorBackground = color.RGBA{250, 250, 250, 255}
	simColorMesh       = color.RGBA{205, 215, 230, 255}
	simColorDoorNode   = color.RGBA{150, 210, 150, 255}
	simColorWall       = color.RGBA{40, 40, 40, 255}
	simColorDoor       = color.RGBA{30, 140, 30, 255}
	simColorFixture    = color.RGBA{120, 90, 60, 255}
	simColorPlan       = color.RGBA{0, 170, 190, 255}
	simColorTrail      = color.RGBA{30, 60, 220, 255}
	simColorGhost      = color.RGBA{150, 150, 150, 255}
	simColorContact    = color.RGBA{220, 30, 30, 255}
	simColorBodyTouch  = color.RGBA{110, 40, 200, 255}
	simColorOffMesh    = color.RGBA{240, 150, 0, 255}
	simColorStart      = color.RGBA{0, 150, 0, 255}
	simColorTarget     = color.RGBA{200, 0, 200, 255}
	simColorText       = color.RGBA{0, 0, 0, 255}
	simColorBreach     = color.RGBA{255, 0, 140, 255}

	// The scenario's own npc is drawn in the first color, and the other actors in the rest
	simColorsTrail = []color.RGBA{simColorTrail, {130, 70, 20, 255}, {0, 110, 110, 255}, {90, 90, 120, 255}}
	simColorsGhost = []color.RGBA{simColorGhost, {205, 175, 145, 255}, {140, 195, 195, 255}, {180, 180, 200, 255}}
)

// View is the world-space region drawn by a simulation image.
type View struct {
	MinX, MinY, MaxX, MaxY float32
	Scale                  float32 // pixels per world unit
	GhostEveryMs           int64   // spacing between drawn collider outlines
	LabelEveryMs           int64   // spacing between elapsed time labels along each trajectory; zero means none
	FromMs, ToMs           int64   // time range of frames to draw; zero ToMs means all
}

type canvas struct {
	img  *image.RGBA
	view View
}

const headerHeight = 62

func (c *canvas) px(v math.Vector) (float32, float32) {
	return (v.X - c.view.MinX) * c.view.Scale, (v.Y-c.view.MinY)*c.view.Scale + headerHeight
}

func (c *canvas) set(x, y int, col color.RGBA) {
	if y >= headerHeight && image.Pt(x, y).In(c.img.Rect) {
		c.img.SetRGBA(x, y, col)
	}
}

func (c *canvas) line(from, to math.Vector, col color.RGBA, thickness int) {
	x1, y1 := c.px(from)
	x2, y2 := c.px(to)

	steps := int(max(math.Abs32(x2-x1), math.Abs32(y2-y1))) + 1
	for i := 0; i <= steps; i++ {
		t := float32(i) / float32(steps)
		x, y := int(x1+(x2-x1)*t), int(y1+(y2-y1)*t)

		for dx := range thickness {
			for dy := range thickness {
				c.set(x+dx-thickness/2, y+dy-thickness/2, col)
			}
		}
	}
}

func (c *canvas) polygon(vertices []math.Vector, col color.RGBA, thickness int) {
	for i, v := range vertices {
		c.line(v, vertices[(i+1)%len(vertices)], col, thickness)
	}
}

func (c *canvas) marker(p math.Vector, col color.RGBA) {
	size := 6 / c.view.Scale
	c.line(math.Vector{X: p.X - size, Y: p.Y - size}, math.Vector{X: p.X + size, Y: p.Y + size}, col, 2)
	c.line(math.Vector{X: p.X - size, Y: p.Y + size}, math.Vector{X: p.X + size, Y: p.Y - size}, col, 2)
}

func (c *canvas) text(x, y int, s string) {
	drawer := &imagefont.Drawer{
		Dst:  c.img,
		Src:  image.NewUniform(simColorText),
		Face: basicfont.Face7x13,
		Dot:  fixed.P(x, y),
	}
	drawer.DrawString(s)
}

// Render writes a PNG showing the map, navigation mesh, planned paths, and the
// trajectory of every body's collider over the given view of a simulation result. A run
// with a breach is drawn over the mesh and the walls as the run left them, with each edge
// that went marked.
func Render(path string, sim *Simulation, result Result, view View, title, subtitle string) error {
	width := int((view.MaxX - view.MinX) * view.Scale)
	height := int((view.MaxY-view.MinY)*view.Scale) + headerHeight

	canvas := &canvas{img: image.NewRGBA(image.Rect(0, 0, width, height)), view: view}
	draw.Draw(canvas.img, canvas.img.Rect, image.NewUniform(simColorBackground), image.Point{}, draw.Src)

	// The simulation given still has every wall, and the mesh from before any breach
	if result.world != nil {
		sim = result.world
	}

	// Navigation mesh
	for _, node := range sim.Base().NavigationGraph.Nodes {
		col := simColorMesh
		if node.Door {
			col = simColorDoorNode
		}
		canvas.polygon(node.Bound.Vertices, col, 1)
	}

	// Physical obstacles
	outlines, names := sim.ObstacleOutlines()
	for i, outline := range outlines {
		col := simColorWall
		switch names[i] {
		case constants.KindDoor:
			col = simColorDoor
		case constants.KindBench:
			col = simColorFixture
		}
		canvas.polygon(outline, col, 2)
	}

	for _, record := range result.Breaches {
		if record.Applied {
			from, to := breachEdge(record.Breach)
			canvas.line(math.Vector{X: from[0], Y: from[1]}, math.Vector{X: to[0], Y: to[1]}, simColorBreach, 4)
		}
	}

	inView := func(frame Frame) bool {
		return frame.TimeMs >= view.FromMs && (view.ToMs == 0 || frame.TimeMs <= view.ToMs)
	}

	// First planned path after each new target
	for _, track := range result.Tracks {
		var lastTarget *math.Vector
		for _, frame := range track.Frames {
			if frame.Target != nil && (lastTarget == nil || !lastTarget.Equal(*frame.Target)) {
				from := frame.Position
				for _, waypoint := range frame.Waypoints {
					canvas.line(from, waypoint, simColorPlan, 1)
					canvas.marker(waypoint, simColorPlan)
					from = waypoint
				}
				canvas.marker(*frame.Target, simColorTarget)
			}
			lastTarget = frame.Target
		}
	}

	// Collider outlines at a fixed interval, plus every frame that is touching something.
	// The scenario's own npc is drawn last so that it stays on top.
	for i := len(result.Tracks) - 1; i >= 0; i-- {
		nextGhostMs := int64(0)
		for _, frame := range result.Tracks[i].Frames {
			if !inView(frame) {
				continue
			}

			// Two bodies can stay pressed together for a long time, so unlike a scrape along
			// an obstacle that contact is drawn only as often as any other outline
			if len(frame.Touching) > 0 {
				canvas.polygon(frame.Outline, simColorContact, 1)
			} else if frame.TimeMs >= nextGhostMs {
				col := simColorsGhost[i%len(simColorsGhost)]
				if len(frame.TouchingBodies) > 0 {
					col = simColorBodyTouch
				}
				canvas.polygon(frame.Outline, col, 1)
			}
			if frame.TimeMs >= nextGhostMs {
				nextGhostMs = frame.TimeMs + view.GhostEveryMs
			}
		}
	}

	// Trajectory of each body's center, drawn after the outlines so it stays visible
	for i := len(result.Tracks) - 1; i >= 0; i-- {
		track := result.Tracks[i]

		prev := track.Actor.Start
		for _, frame := range track.Frames {
			col := simColorsTrail[i%len(simColorsTrail)]
			if frame.OffMeshDist > 0.5 && !track.Actor.Scripted {
				col = simColorOffMesh
			}
			if inView(frame) {
				canvas.line(prev, frame.Position, col, 2)
			}
			prev = frame.Position
		}
		canvas.marker(track.Actor.Start, simColorStart)

		// Letter each npc with its behavior where it starts
		if !track.Actor.Scripted && inView(Frame{TimeMs: view.FromMs}) {
			x, y := canvas.px(track.Actor.Start)
			canvas.text(int(x)-14, int(y)-6, track.Actor.Behavior.Letter())
		}
	}

	// Elapsed time along each trajectory, to show where the bodies were relative to one
	// another. A body that has barely moved since its last label is not labeled again.
	if view.LabelEveryMs > 0 {
		for _, track := range result.Tracks {
			nextLabelMs := view.LabelEveryMs
			lastLabel := track.Actor.Start

			for _, frame := range track.Frames {
				if frame.TimeMs < nextLabelMs {
					continue
				}
				nextLabelMs += view.LabelEveryMs

				if inView(frame) && frame.Position.Sub(lastLabel).Len()*view.Scale >= 20 {
					x, y := canvas.px(frame.Position)
					canvas.text(int(x)+5, int(y)-5, fmt.Sprintf("%.4gs", float32(frame.TimeMs/100)/10))
					lastLabel = frame.Position
				}
			}
		}
	}

	// The summary is a list of fields that is usually too long for one line
	lines := []string{""}
	for i, field := range strings.Split(subtitle, " | ") {
		if i > 0 {
			field = " | " + field
		}
		if n := len(lines) - 1; (len(lines[n])+len(field))*7+12 > width && lines[n] != "" {
			lines = append(lines, strings.TrimPrefix(field, " | "))
		} else {
			lines[n] += field
		}
	}

	canvas.text(6, 14, title)
	for i, line := range lines {
		if i < 2 {
			canvas.text(6, 28+14*i, line)
		}
	}
	legend := "outline: red=on obstacle violet=on body | blue=npc orange=off mesh brown/teal=others | cyan=first plan | R/W/H/S=reroute/wait/hold/shove"
	if result.Breached() {
		// The legend is wider than the image of a small map, so what is new goes first
		legend = "pink=breach, mesh as the run left it | " + legend
	}
	canvas.text(6, 56, legend)

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	return png.Encode(f, canvas.img)
}

// ContactEpisode is a contiguous run of frames in which the collider touches an
// obstacle or another body.
type ContactEpisode struct {
	FromMs, ToMs int64
	Center       math.Vector
}

func (t Track) ContactEpisodes() []ContactEpisode {
	var episodes []ContactEpisode
	var current *ContactEpisode

	for _, frame := range t.Frames {
		if len(frame.Touching) == 0 && len(frame.TouchingBodies) == 0 {
			// Merge episodes separated by brief gaps so one scrape is one closeup
			if current != nil && frame.TimeMs-current.ToMs > 250 {
				episodes = append(episodes, *current)
				current = nil
			}
			continue
		}

		if current == nil {
			current = &ContactEpisode{FromMs: frame.TimeMs, Center: frame.Position}
		}
		current.ToMs = frame.TimeMs
	}
	if current != nil {
		episodes = append(episodes, *current)
	}

	return episodes
}

func (m Metrics) String() string {
	arrived := fmt.Sprintf("never arrived (ended %.0f away)", m.RemainingDist)
	if m.ArrivedAtMs >= 0 {
		arrived = fmt.Sprintf("arrived %dms", m.ArrivedAtMs)
	}

	contactFrames, bodyContactFrames := 0, 0
	for _, count := range m.ContactFrames {
		contactFrames += count
	}
	for _, count := range m.BodyContactFrames {
		bodyContactFrames += count
	}

	return fmt.Sprintf(
		"%s | obstacle contact %d frames in %d episodes | body contact %d frames in %d episodes | stuck %dms | blocked up to %dms, rerouted %d times | %d off-mesh frames (max %.1f) | traveled %.0f, planned %.0f",
		arrived, contactFrames, m.ContactEpisodes, bodyContactFrames, m.BodyContactEpisodes, m.StuckMs, m.MaxBlockedMs, m.Reroutes, m.OffMeshFrames, m.MaxOffMeshDist, m.DistanceTraveled, m.PlannedDistance,
	)
}

// ScriptedString summarizes a scripted body, which plans no path and is not kept on the mesh.
func (m Metrics) ScriptedString() string {
	status := "standing"
	if !m.Stationary {
		status = fmt.Sprintf("never arrived (ended %.0f away)", m.RemainingDist)
		if m.ArrivedAtMs >= 0 {
			status = fmt.Sprintf("arrived %dms", m.ArrivedAtMs)
		}
	}

	return fmt.Sprintf("%s | pushed up to %.0f off its route | stuck %dms | traveled %.0f", status, m.Displacement, m.StuckMs, m.DistanceTraveled)
}
