package vectorgraphic

import (
	"image/color"
	"mask_of_the_tomb/internal/backend/opgen"
	"mask_of_the_tomb/internal/backend/renderer"
	"mask_of_the_tomb/internal/backend/vector64"
	"mask_of_the_tomb/internal/engine/actors/graphic"
	"mask_of_the_tomb/internal/engine/commands"
	"mask_of_the_tomb/internal/utils"

	"github.com/hajimehoshi/ebiten/v2"
)

type VectorGraphic struct {
	*graphic.Graphic
	DrawFunc       func(*ebiten.Image)
	image          *ebiten.Image
	pivotX, pivotY float64 `debug:"auto"`
	drawOrder      int     `debug:"auto"`
	target         renderer.RenderTarget
	scaling        float64
	Hidden         bool
}

// Note: In some cases this can be optimized by rendering only in init
func (v *VectorGraphic) Update(cmd *commands.Commands) {
	v.Graphic.Update(cmd)
	v.image.Clear()

	if v.Hidden {
		return
	}

	v.DrawFunc(v.image)

	gPosX, gPosY := v.Transform2D.GetPos(false)
	camX, camY := v.GetCamera().WorldToCam(gPosX, gPosY, true)
	gAngle := v.Transform2D.GetAngle(false)
	gScaleX, gScaleY := v.Transform2D.GetScale(false)

	cmd.Renderer.Request(opgen.PosRotScale(
		v.image,
		camX, camY,
		gAngle,
		gScaleX*v.scaling, gScaleY*v.scaling,
		v.pivotX, v.pivotY,
	), v.image, v.target, v.drawOrder)
}

func newDefaultVectorGraphic() *VectorGraphic {
	return &VectorGraphic{
		Graphic:   graphic.NewGraphic(),
		DrawFunc:  func(i *ebiten.Image) { vector64.FillRect(i, 0, 0, 16, 16, color.RGBA{255, 0, 0, 255}, false) },
		image:     ebiten.NewImage(16, 16),
		target:    renderer.ScreenTarget("Playerspace"),
		drawOrder: 0,
		scaling:   1,
		Hidden:    false,
	}
}

func NewVectorGraphic(options ...utils.Option[VectorGraphic]) *VectorGraphic {
	vectorGraphic := newDefaultVectorGraphic()

	for _, option := range options {
		option(vectorGraphic)
	}

	return vectorGraphic
}

func WithGraphic(graphic *graphic.Graphic) utils.Option[VectorGraphic] {
	return func(vg *VectorGraphic) {
		vg.Graphic = graphic
	}
}

func WithDrawFunc(drawFunc func(*ebiten.Image)) utils.Option[VectorGraphic] {
	return func(vg *VectorGraphic) {
		vg.DrawFunc = drawFunc
	}
}

func WithImage(width, height int) utils.Option[VectorGraphic] {
	return func(vg *VectorGraphic) {
		vg.image = ebiten.NewImage(width, height)
	}
}

func WithDrawOrder(drawOrder int) utils.Option[VectorGraphic] {
	return func(vg *VectorGraphic) {
		vg.drawOrder = drawOrder
	}
}

func WithScaling(scaling float64) utils.Option[VectorGraphic] {
	return func(vg *VectorGraphic) {
		vg.scaling = scaling
	}
}

func WithTarget(target renderer.RenderTarget) utils.Option[VectorGraphic] {
	return func(vg *VectorGraphic) {
		vg.target = target
	}
}

func WithPivot(x, y float64) utils.Option[VectorGraphic] {
	return func(vg *VectorGraphic) {
		vg.pivotX = x
		vg.pivotY = y
	}
}

func WithHidden(hidden bool) utils.Option[VectorGraphic] {
	return func(vg *VectorGraphic) {
		vg.Hidden = hidden
	}
}
