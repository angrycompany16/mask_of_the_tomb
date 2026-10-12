package speechbubble

import (
	"image/color"
	"mask_of_the_tomb/internal/backend/maths"
	"mask_of_the_tomb/internal/backend/renderer"
	"mask_of_the_tomb/internal/backend/vector64"
	"mask_of_the_tomb/internal/engine/actors/sprite"
	"mask_of_the_tomb/internal/engine/actors/transform2D"
	"mask_of_the_tomb/internal/engine/actors/vectorgraphic"
	"mask_of_the_tomb/internal/engine/commands"

	"github.com/hajimehoshi/ebiten/v2"
)

// How we might organize this: Speechbubble itself is a vector graphic containing the dynamically resizing box
// Then inside that we have the text, interacting with the player input and all that
// Then we also have the tick mark pointing to where the character / speaker is

// So a possible way to organize this is as follows:
// Parent ((inherits from) Vectorgraphic)
// |> Text ((inherits from) Textbox from UI?) I think that might work, which is pretty nice
// |>	Tick (inherits from sprite, has custom movement) (It's possible that we can get away with just making this a normal sprite and controlling it
//				  using the SpeechBubble)
// |> Vocalizer (inherits from soundplayer, but has five sounds I guess: One for each vowel)

const BOUNDARY_OFFSET = 16.0 // This is really annoying but if we don't use it the vector graphic doesn't render properly :(

type SpeechBubble struct {
	*vectorgraphic.VectorGraphic
	rect                      *maths.Rect
	targetWidth, targetHeight float64                  // Determine the target width and height for the SpeechBubble
	Anchor                    *transform2D.Transform2D // A transform representing the position of the SpeechBubble
	interactPadding           float64                  // Determines the padding between the anchor position and the textbox
	borderColor               *color.RGBA
	fillColor                 *color.RGBA
	tickSprite                *sprite.Sprite
	Hidden                    bool
	// textbox                   *textbox.Textbox // For now
}

func (s *SpeechBubble) Init(cmd *commands.Commands) {
	s.VectorGraphic.Init(cmd)
	pixelScale := cmd.Renderer.GetPixelScale()
	s.VectorGraphic.DrawFunc = func(img *ebiten.Image) {
		w := s.rect.Width * pixelScale
		h := s.rect.Height * pixelScale

		vector64.StrokeLine(img, BOUNDARY_OFFSET+pixelScale/2, BOUNDARY_OFFSET, BOUNDARY_OFFSET+w-pixelScale/2, BOUNDARY_OFFSET, pixelScale, s.borderColor, false)
		vector64.StrokeLine(img, BOUNDARY_OFFSET, BOUNDARY_OFFSET+pixelScale/2, BOUNDARY_OFFSET, BOUNDARY_OFFSET+h-pixelScale/2, pixelScale, s.borderColor, false)
		vector64.StrokeLine(img, BOUNDARY_OFFSET+pixelScale/2, BOUNDARY_OFFSET+h, BOUNDARY_OFFSET+w-pixelScale/2, BOUNDARY_OFFSET+h, pixelScale, s.borderColor, false)
		vector64.StrokeLine(img, BOUNDARY_OFFSET+w, BOUNDARY_OFFSET+pixelScale/2, BOUNDARY_OFFSET+w, BOUNDARY_OFFSET+h-pixelScale/2, pixelScale, s.borderColor, false)

		vector64.FillRect(img, BOUNDARY_OFFSET+pixelScale/2, BOUNDARY_OFFSET+pixelScale/2, w-pixelScale, h-pixelScale, s.fillColor, false)
	}
	s.VectorGraphic.Hidden = s.Hidden
	s.tickSprite.Hidden = s.Hidden
}

func (s *SpeechBubble) Update(cmd *commands.Commands) {
	s.VectorGraphic.Update(cmd)

	s.VectorGraphic.Hidden = s.Hidden
	s.tickSprite.Hidden = s.Hidden

	pixelScale := cmd.Renderer.GetPixelScale()

	paddedRect := maths.NewRect(
		s.rect.Left()-s.interactPadding,
		s.rect.Top()-s.interactPadding,
		s.rect.Width+s.interactPadding*2,
		s.rect.Height+s.interactPadding*2,
	)

	anchorX, anchorY := s.Anchor.GetPos(false)
	var targetRect maths.Rect
	targetRect.SetSize(s.targetWidth, s.targetHeight)
	if !paddedRect.Contains(anchorX, anchorY) {
		newPaddedRect := paddedRect.Reach(anchorX, anchorY)
		targetRect.SetPos(newPaddedRect.Left()+s.interactPadding, newPaddedRect.Top()+s.interactPadding)
	} else if s.rect.Contains(anchorX, anchorY) {
		reachRect := s.rect.Reach(anchorX, anchorY)
		targetRect.SetPos(reachRect.Left(), reachRect.Top())
	} else {
		targetRect.SetPos(s.rect.Left(), s.rect.Top())
	}
	newRect := s.rect.Lerp(&targetRect, 0.05)
	s.rect = &newRect
	s.Transform2D.SetPos(newRect.X*pixelScale-BOUNDARY_OFFSET/pixelScale, newRect.Y*pixelScale-BOUNDARY_OFFSET/pixelScale)

	closestX, closestY := s.rect.FindClosestPointOnEdge(anchorX, anchorY)

	tickX, tickY := closestX, closestY
	tickDirection := maths.DirDown
	tickW, tickH := s.tickSprite.GetSize()

	// This ended up being very illogical
	if s.rect.Contains(anchorX, anchorY) {
		switch s.rect.GetInteriorSection(anchorX, anchorY) {
		case maths.TOP:
			tickDirection = maths.DirDown
			tickX = maths.Clamp(tickX, s.rect.Left()+tickW, s.rect.Right())
		case maths.LEFT:
			tickDirection = maths.DirRight
			tickY = maths.Clamp(tickY, s.rect.Top()+tickH, s.rect.Bottom())
		case maths.RIGHT:
			tickDirection = maths.DirLeft
			tickY = maths.Clamp(tickY, s.rect.Top()+tickH, s.rect.Bottom())
			tickX += tickH
		case maths.BOTTOM:
			tickDirection = maths.DirUp
			tickX = maths.Clamp(tickX, s.rect.Left()+tickW, s.rect.Right())
			tickY += tickW
		}
	} else {
		switch s.rect.GetExteriorSection(anchorX, anchorY) {
		case maths.TOP_LEFT, maths.TOP_MIDDLE, maths.TOP_RIGHT:
			tickDirection = maths.DirDown
			tickX = maths.Clamp(tickX, s.rect.Left()+tickW, s.rect.Right())
		case maths.MIDDLE_LEFT:
			tickDirection = maths.DirRight
			tickY = maths.Clamp(tickY, s.rect.Top()+tickH, s.rect.Bottom())
		case maths.MIDDLE_RIGHT:
			tickDirection = maths.DirLeft
			tickY = maths.Clamp(tickY, s.rect.Top()+tickH, s.rect.Bottom())
			tickX += tickH
		case maths.BOTTOM_LEFT, maths.BOTTOM_MIDDLE, maths.BOTTOM_RIGHT:
			tickDirection = maths.DirUp
			tickX = maths.Clamp(tickX, s.rect.Left()+tickW, s.rect.Right())
			tickY += tickW
		}
	}

	s.tickSprite.SetPos(tickX*pixelScale, tickY*pixelScale)
	s.tickSprite.SetAngle(maths.DirToRadians(tickDirection))
}

func (s *SpeechBubble) SetPosAbsolute(x, y, pixelScale float64) {
	s.rect.SetPos(x, y)
	s.Transform2D.SetPos(x*pixelScale-BOUNDARY_OFFSET/pixelScale, y*pixelScale-BOUNDARY_OFFSET/pixelScale)
}

func (s *SpeechBubble) SetPos(x, y, pixelScale float64) {
	paddedRect := maths.NewRect(
		s.rect.Left()-s.interactPadding,
		s.rect.Top()-s.interactPadding,
		s.rect.Width+s.interactPadding*2,
		s.rect.Height+s.interactPadding*2,
	)

	targetX, targetY := 0.0, 0.0
	reachRect := paddedRect.Reach(x, y)
	if !paddedRect.Contains(x, y) {
		targetX = reachRect.X + s.interactPadding
		targetY = reachRect.Y + s.interactPadding
	} else if s.rect.Contains(x, y) {
		targetX, targetY = reachRect.TopLeft()
	} else {
		targetX, targetY = s.rect.TopLeft()
	}
	s.rect.SetPos(targetX, targetY)
	s.Transform2D.SetPos(targetX*pixelScale-BOUNDARY_OFFSET/pixelScale, targetY*pixelScale-BOUNDARY_OFFSET/pixelScale)
}

func NewSpeechBubble(anchor *transform2D.Transform2D, tickSprite *sprite.Sprite, width, height, interactPadding float64, hidden bool) *SpeechBubble {
	anchorX, anchorY := 0.0, 0.0
	if anchor != nil {
		anchorX, anchorY = anchor.GetPos(false)
	}
	return &SpeechBubble{
		VectorGraphic: vectorgraphic.NewVectorGraphic(
			vectorgraphic.WithTarget(renderer.ScreenTarget("WorldUI")),
			vectorgraphic.WithImage(600, 400),
		),
		Anchor:          anchor,
		tickSprite:      tickSprite,
		rect:            maths.NewRect(anchorX, anchorY, width, height),
		targetWidth:     width,
		targetHeight:    height,
		interactPadding: interactPadding,
		fillColor:       &color.RGBA{21, 10, 31, 255},
		borderColor:     &color.RGBA{255, 253, 240, 255},
		Hidden:          hidden,
	}
}
