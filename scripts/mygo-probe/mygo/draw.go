package main

import (
	"cmp"
	"log"
	"math"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/sh4869221b/azerlay/internal/layout"
	"github.com/sh4869221b/azerlay/internal/profile"
	"github.com/sh4869221b/azerlay/scripts/mygo-probe/internal/sample"
)

type palette struct {
	background, idle, pressed, unbound, unknown s.Color
	primary, secondary, outline, warning        s.Color
	stroke                                      float32
}

func rgb(value uint32) s.Color {
	return s.RGB(uint8(value>>16), uint8(value>>8), uint8(value))
}

func colors(options sample.Options) palette {
	light, hc := options.Theme == "light", options.HighContrast
	c := palette{
		background: rgb(0x111827), idle: rgb(0x273449), pressed: rgb(0x1d4ed8),
		unbound: rgb(0x1f2937), unknown: rgb(0x374151), primary: rgb(0xf9fafb),
		secondary: rgb(0xd1d5db), outline: rgb(0x9ca3af), warning: rgb(0xfde68a),
		stroke: 2,
	}
	if light {
		c = palette{
			background: rgb(0xf8fafc), idle: rgb(0xe2e8f0), pressed: rgb(0xbfdbfe),
			unbound: rgb(0xf1f5f9), unknown: rgb(0xcbd5e1), primary: rgb(0x111827),
			secondary: rgb(0x374151), outline: rgb(0x475569), warning: rgb(0x854d0e),
			stroke: 2,
		}
	}
	if hc {
		c.stroke = 3
		if light {
			c.background, c.primary, c.pressed = rgb(0xffffff), rgb(0), rgb(0xbae6fd)
		} else {
			c.background, c.primary, c.pressed = rgb(0), rgb(0xffffff), rgb(0x005a9c)
		}
		c.secondary, c.outline = c.primary, c.primary
	}
	return c
}

type lineSpec struct {
	text      string
	size      float32
	secondary bool
}

type labelSpec struct {
	lines                       []lineSpec
	unbound, unknown, ambiguous bool
}

// The synthetic assignments are already ordered by trigger priority.
func fixture(i int, id, mode string) labelSpec {
	assignments := sample.Assignments(i, id)
	primary := assignments[0]
	f := labelSpec{
		unbound:   primary.Kind == profile.BindingUnbound,
		unknown:   primary.Kind == profile.BindingUnknown,
		ambiguous: primary.Ambiguous,
		lines:     []lineSpec{{primary.Label, 14, false}},
	}
	if mode == "compact" {
		return f
	}
	if primary.BindingDisplay != "" {
		f.lines = append(f.lines, lineSpec{primary.BindingDisplay, 12, true})
	}
	if mode != "detailed" {
		return f
	}
	var metadata []string
	switch primary.Trigger {
	case profile.TriggerSingle:
	case profile.TriggerUnknown:
		metadata = append(metadata, "UNKNOWN")
	default:
		metadata = append(metadata, "?")
	}
	switch primary.Kind {
	case profile.BindingMacro:
		metadata = append(metadata, "MACRO")
	case profile.BindingUnbound:
		metadata = append(metadata, "UNBOUND")
	case profile.BindingUnknown:
		metadata = append(metadata, "UNKNOWN")
	}
	if primary.Ambiguous {
		metadata = append(metadata, "AMBIG")
	}
	if len(metadata) > 0 {
		f.lines = append(f.lines, lineSpec{strings.Join(metadata, " · "), 10, true})
	}
	for _, a := range assignments[1:] {
		prefix := "?"
		switch a.Trigger {
		case profile.TriggerLong:
			prefix = "HOLD"
		case profile.TriggerDouble:
			prefix = "DOUBLE"
		}
		f.lines = append(f.lines, lineSpec{prefix + ": " + a.Label + " · " + a.BindingDisplay, 10, true})
	}
	return f
}

type nativeLine struct {
	text  *ui.TextLayout
	x, y  float32
	color s.Color
}

type region struct {
	index                                      int
	stick                                      bool
	box, labelBox                              ui.Rect
	path, dashPath                             *ui.Path
	unbound, unknown, ambiguous                bool
	lines                                      []nativeLine
	physicalDot, physicalQuestion, questionDot *ui.Path
	staticMark, staticDot                      *ui.Path
	ambiguousMark                              *ui.Path
}

func roundedPath(r ui.Rect, rad float32) *ui.Path {
	const k = 0.5522847498
	l, t, x, y := r.X, r.Y, r.X+r.W, r.Y+r.H
	// Start at the same corner and follow the same winding as Cairo.
	p := (&ui.Path{}).MoveTo(x-rad, t).
		CubeTo(x-rad+rad*k, t, x, t+rad-rad*k, x, t+rad).
		LineTo(x, y-rad).
		CubeTo(x, y-rad+rad*k, x-rad+rad*k, y, x-rad, y).
		LineTo(l+rad, y).
		CubeTo(l+rad-rad*k, y, l, y-rad+rad*k, l, y-rad).
		LineTo(l, t+rad).
		CubeTo(l, t+rad-rad*k, l+rad-rad*k, t, l+rad, t).
		Close()
	return p.Cap(ui.ButtCap).Join(ui.MiterJoin).MiterLimit(10)
}

func question(x, y float32) (*ui.Path, *ui.Path) {
	// Upper semicircle and small downward stroke followed by a separate dot.
	r := float32(2.3)
	const k = .5522847498
	p := (&ui.Path{}).MoveTo(x-r, y-1).
		CubeTo(x-r, y-1-r*k, x-r*k, y-1-r, x, y-1-r).
		CubeTo(x+r*k, y-1-r, x+r, y-1-r*k, x+r, y-1).
		LineTo(x, y+2).Cap(ui.ButtCap).Join(ui.MiterJoin)
	return p, (&ui.Path{}).Circle(x, y+4, .8)
}

func (r *region) draw(p *ui.Painter, c palette, step int) {
	known, down := sample.Physical(r.index, step, r.stick)
	fill, stroke := c.idle, c.stroke
	if down {
		fill, stroke = c.pressed, stroke+1
	} else if r.unbound {
		fill = c.unbound
	} else if r.unknown {
		fill = c.unknown
	}
	p.FillPath(r.path, fill)
	outline := r.path
	if !known && !r.stick {
		outline = r.dashPath
	}
	p.StrokePath(outline, stroke, c.outline)
	if !r.stick {
		if !known {
			p.StrokePath(r.physicalQuestion, 1.5, c.primary)
			p.FillPath(r.questionDot, c.primary)
		} else if down {
			p.FillPath(r.physicalDot, c.primary)
		} else {
			p.StrokePath(r.physicalDot, 1.5, c.primary)
		}
	}
	if r.ambiguous {
		p.StrokePath(r.ambiguousMark, 1.2, c.warning)
	}
	if r.staticMark != nil {
		p.StrokePath(r.staticMark, 1.5, c.primary)
	}
	if r.staticDot != nil {
		p.FillPath(r.staticDot, c.primary)
	}
	if len(r.lines) > 0 {
		// Every qualified physical region in the embedded fixture is a
		// rounded rectangle, and this inset excludes its rounded corners.
		p.Clip(r.labelBox, 0, func() {
			for _, line := range r.lines {
				p.Text(line.text, line.x, line.y, line.color)
			}
		})
	}
}

func f64(v float64) float32 { return float32(v) }

func shapeText(ctx *ui.Context, spec lineSpec, width, fontScale float32) *ui.TextLayout {
	return ctx.ShapeText(spec.text, s.Of(s.Font("Noto Sans"), s.FontSize(spec.size*fontScale),
		s.SingleLine(true), s.MaxLines(1), s.TextAlign(s.Center)), width)
}

func prepare(ctx *ui.Context, def layout.Definition, c palette, options sample.Options) []region {
	regions := make([]region, 0, len(def.Controls))
	for i, control := range def.Controls {
		shape := control.Shape
		if shape.Type != "rounded_rect" {
			log.Fatalf("unsupported fixture region shape: %s", shape.Type)
		}
		box := ui.Rect{X: f64(shape.X), Y: f64(shape.Y), W: f64(shape.Width), H: f64(shape.Height)}
		spec := fixture(i, control.ID, options.Mode)
		r := region{index: i, stick: control.ID == "stick.main", box: box,
			path: roundedPath(box, f64(shape.Radius)), dashPath: roundedPath(box, f64(shape.Radius)).Dash(0, 3, 2),
			unbound: spec.unbound, unknown: spec.unknown, ambiguous: spec.ambiguous}
		x, y := box.X+6, box.Y+6
		r.physicalDot = (&ui.Path{}).Circle(x, y, 2.4)
		r.physicalQuestion, r.questionDot = question(x, y)
		x = box.X + box.W - 6
		if spec.ambiguous {
			r.ambiguousMark = (&ui.Path{}).MoveTo(x-3, y+3).LineTo(x, y-4).LineTo(x+3, y+3).
				MoveTo(x-2, y+1).LineTo(x+2, y+1).Cap(ui.ButtCap).Join(ui.MiterJoin)
			x -= 8
		}
		if spec.unbound {
			r.staticMark = (&ui.Path{}).MoveTo(x-2, y).LineTo(x+2, y).Cap(ui.ButtCap)
		}
		if spec.unknown {
			r.staticMark, r.staticDot = question(x, y)
		}
		left, right, top, bottom := box.X+6, box.X+box.W-6, box.Y+14, box.Y+box.H-6
		ax, ay := f64(control.LabelAnchor.X), f64(control.LabelAnchor.Y)
		width := 2 * min(ax-left, right-ax)
		r.labelBox = ui.Rect{X: ax - width/2, Y: top, W: width, H: bottom - top}
		var total float32
		if width >= 4 && bottom-top >= 1 {
			for _, item := range spec.lines {
				text := shapeText(ctx, item, width, options.FontScale)
				height := float32(math.Ceil(float64(text.Height)))
				if height <= 0 || total+height > bottom-top {
					break
				}
				ink := c.primary
				if item.secondary {
					ink = c.secondary
				}
				r.lines = append(r.lines, nativeLine{text: text, x: r.labelBox.X + (width-text.Width)/2, color: ink})
				total += height
			}
			y := max(top, min(ay-total/2, bottom-total))
			for i := range r.lines {
				r.lines[i].y = y
				y += float32(math.Ceil(float64(r.lines[i].text.Height)))
			}
		}
		regions = append(regions, r)
	}
	slices.SortFunc(regions, func(a, b region) int {
		ac, bc := def.Controls[a.index], def.Controls[b.index]
		if order := cmp.Compare(ac.ZIndex, bc.ZIndex); order != 0 {
			return order
		}
		return cmp.Compare(ac.ID, bc.ID)
	})
	return regions
}

var drawElement ui.Element
var stepNow int

func update(step int) {
	if step == stepNow {
		return
	}
	stepNow = step
	drawElement.Repaint()
}

func view(options sample.Options, painted func()) {
	def := sample.Layout()
	ctx := ui.Current()
	ctx.Root().Style(s.Background(s.Transparent))
	c := colors(options)
	regions := prepare(ctx, def, c, options)
	v := def.ViewBox
	width, height := f64(v.Width), f64(v.Height)
	title := shapeText(ctx, lineSpec{sample.ProfileName, 14, false}, width-8, options.FontScale)
	titleBand := float32(28)
	if options.FontScale == 4 {
		titleBand = 85
	}
	message := options.Message
	var status *ui.TextLayout
	var band float32
	ink := c.warning
	if message != "" {
		status = shapeText(ctx, lineSpec{message, 12, false}, width-22, options.FontScale)
		band = 25
		if options.FontScale == 4 {
			band = 75
		}
		if message == "Reload failed" {
			ink = rgb(0xfca5a5)
		}
	}
	naturalW, naturalH := width+16, height+16+titleBand+band
	drawElement = ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
		scale := min(r.W/naturalW, r.H/naturalH)
		if scale <= 0 {
			return
		}
		x := (r.W-naturalW*scale)/2 + r.X
		y := (r.H-naturalH*scale)/2 + r.Y
		p.Transform(ui.Matrix{A: scale, D: scale, X: x, Y: y}, func() {
			p.Fill(ui.Rect{W: naturalW, H: naturalH}, c.background, 0)
			p.Transform(ui.Matrix{A: 1, D: 1, X: 8 - f64(v.X), Y: 8 + titleBand - f64(v.Y)}, func() {
				if status != nil {
					x, y := float32(9), height+band/2
					p.StrokePath((&ui.Path{}).MoveTo(x, y-4).LineTo(x, y+1), 1.5, ink)
					p.FillPath((&ui.Path{}).Circle(x, y+4, .8), ink)
					p.Text(status, 18+(width-22-status.Width)/2, height+4, ink)
				}
				for _, region := range regions {
					region.draw(p, c, stepNow)
				}
				p.Clip(ui.Rect{X: f64(v.X), Y: f64(v.Y) - titleBand, W: width, H: titleBand}, 0, func() {
					p.Text(title, f64(v.X)+(width-title.Width)/2, f64(v.Y)-titleBand+4, c.primary)
				})
			})
		})
		painted()
	})
}
