package ui

import (
	"image/color"
	"math"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type TierNameButton struct {
	widget.BaseWidget

	text      string
	editMode  bool
	tierColor string
	onTap     func()

	label      *widget.Label
	bg         *canvas.Rectangle
	labelTheme *CustomTheme
	labelScope *container.ThemeOverride
}

func NewTierNameButton(
	text string,
	editMode bool,
	tierColor string,
	onTap func(),
) *TierNameButton {

	b := &TierNameButton{
		text:      text,
		editMode:  editMode,
		tierColor: tierColor,
		onTap:     onTap,
	}

	b.label = widget.NewLabel(text)
	b.label.Wrapping = fyne.TextWrapWord
	b.label.Alignment = fyne.TextAlignCenter
	b.label.TextStyle = fyne.TextStyle{Bold: true}

	b.bg = canvas.NewRectangle(b.bgColor())
	b.bg.CornerRadius = 6

	b.labelTheme = &CustomTheme{
		Base: fyne.CurrentApp().Settings().Theme(),
		Colors: map[fyne.ThemeColorName]color.Color{
			theme.ColorNameForeground: contrastColor(b.bgColor()),
		},
	}

	b.labelScope = container.NewThemeOverride(
		b.label,
		b.labelTheme,
	)

	b.ExtendBaseWidget(b)

	return b
}

// Преобразование HEX в цвет.
func parseTierColor(hex string) (color.Color, bool) {
	if len(hex) != 7 || hex[0] != '#' {
		return nil, false
	}

	value, err := strconv.ParseUint(hex[1:], 16, 32)
	if err != nil {
		return nil, false
	}

	return color.NRGBA{
		R: uint8(value >> 16),
		G: uint8(value >> 8),
		B: uint8(value),
		A: 255,
	}, true
}

// Цвет фона названия тира.
func (b *TierNameButton) bgColor() color.Color {
	if c, ok := parseTierColor(b.tierColor); ok {
		return c
	}

	if b.editMode {
		return theme.Color(theme.ColorNameWarning)
	}

	return theme.Color(theme.ColorNamePrimary)
}

// Автоматический выбор белого или чёрного текста.
func contrastColor(c color.Color) color.Color {
	r, g, b, _ := c.RGBA()

	linear := func(v uint32) float64 {
		x := float64(v) / 65535

		if x <= 0.04045 {
			return x / 12.92
		}

		return math.Pow((x+0.055)/1.055, 2.4)
	}

	luminance := 0.2126*linear(r) +
		0.7152*linear(g) +
		0.0722*linear(b)

	if luminance > 0.179 {
		return color.Black
	}

	return color.White
}

func (b *TierNameButton) SetData(
	text string,
	editMode bool,
	tierColor string,
) {
	b.text = text
	b.editMode = editMode
	b.tierColor = tierColor

	b.bg.FillColor = b.bgColor()
	b.bg.StrokeWidth = 0
	b.bg.Refresh()

	foreground := contrastColor(b.bgColor())

	if b.labelTheme.Colors[theme.ColorNameForeground] != foreground {
		b.labelTheme.Colors[theme.ColorNameForeground] = foreground
		b.labelScope.Refresh()
	}

	b.label.SetText(text)
}

// Нажатие непосредственно на виджет.
// Никаких перекрывающих текст кнопок.
func (b *TierNameButton) Tapped(_ *fyne.PointEvent) {
	if b.editMode && b.onTap != nil {
		b.onTap()
	}
}

func (b *TierNameButton) CreateRenderer() fyne.WidgetRenderer {
	centered := container.NewVBox(
		layout.NewSpacer(),
		b.labelScope,
		layout.NewSpacer(),
	)

	content := container.NewStack(
		b.bg,
		container.NewPadded(centered),
	)

	return widget.NewSimpleRenderer(content)
}

func (b *TierNameButton) Cursor() desktop.Cursor {
	if b.editMode {
		return desktop.PointerCursor
	}

	return desktop.DefaultCursor
}

func (b *TierNameButton) MouseIn(_ *desktop.MouseEvent) {
	if !b.editMode {
		return
	}

	b.bg.StrokeColor = contrastColor(b.bgColor())
	b.bg.StrokeWidth = 2
	b.bg.Refresh()
}

func (b *TierNameButton) MouseMoved(e *desktop.MouseEvent) {
	if b.editMode && b.bg.StrokeWidth == 0 {
		b.MouseIn(e)
	}
}

func (b *TierNameButton) MouseOut() {
	b.bg.StrokeWidth = 0
	b.bg.Refresh()
}
