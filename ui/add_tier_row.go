package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type AddTierRow struct {
	widget.BaseWidget
	onTap func()
}

func NewAddTierRow(onTap func()) *AddTierRow {
	row := &AddTierRow{onTap: onTap}
	row.ExtendBaseWidget(row)
	return row
}

func (r *AddTierRow) Tapped(_ *fyne.PointEvent) {
	if r.onTap != nil {
		r.onTap()
	}
}

func (r *AddTierRow) CreateRenderer() fyne.WidgetRenderer {
	renderer := &addTierRowRenderer{}
	renderer.Layout(r.Size())
	return renderer
}

type addTierRowRenderer struct {
	objects []fyne.CanvasObject
}

func (r *addTierRowRenderer) MinSize() fyne.Size {
	return fyne.NewSize(720+theme.Padding(), 100)
}

func (r *addTierRowRenderer) Layout(size fyne.Size) {
	r.objects = nil

	const dash float32 = 10
	const gap float32 = 6
	const stroke float32 = 2

	w := size.Width
	h := size.Height

	borderColor := theme.Color(theme.ColorNameDisabled)

	addLine := func(x1, y1, x2, y2 float32) {
		line := canvas.NewLine(borderColor)
		line.StrokeWidth = stroke
		line.Position1 = fyne.NewPos(x1, y1)
		line.Position2 = fyne.NewPos(x2, y2)
		r.objects = append(r.objects, line)
	}

	// Верхняя и нижняя стороны.
	for x := float32(1); x < w-1; x += dash + gap {
		end := x + dash
		if end > w-1 {
			end = w - 1
		}

		addLine(x, 1, end, 1)
		addLine(x, h-1, end, h-1)
	}

	// Левая и правая стороны.
	for y := float32(1); y < h-1; y += dash + gap {
		end := y + dash
		if end > h-1 {
			end = h - 1
		}

		addLine(1, y, 1, end)
		addLine(w-1, y, w-1, end)
	}

	// Плюс по центру.
	plus := canvas.NewText("+",
		theme.Color(theme.ColorNameForeground))

	plus.TextSize = 40
	plus.TextStyle = fyne.TextStyle{Bold: true}
	plus.Alignment = fyne.TextAlignCenter

	plusSize := plus.MinSize()
	plus.Resize(plusSize)
	plus.Move(fyne.NewPos(
		(w-plusSize.Width)/2,
		(h-plusSize.Height)/2,
	))

	r.objects = append(r.objects, plus)
}

func (r *addTierRowRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *addTierRowRenderer) Refresh() {
	for _, obj := range r.objects {
		obj.Refresh()
	}
}

func (r *addTierRowRenderer) Destroy() {}
