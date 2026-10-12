package selectable

import (
	"fmt"
	"image/color"
	"mask_of_the_tomb/internal/backend/colors"
	"mask_of_the_tomb/internal/backend/events"
	"mask_of_the_tomb/internal/backend/maths"
	"mask_of_the_tomb/internal/engine"
	"mask_of_the_tomb/internal/engine/actors/UI/cursor"
	"mask_of_the_tomb/internal/engine/actors/UI/textbox"
	"mask_of_the_tomb/internal/engine/commands"
	"mask_of_the_tomb/internal/utils"
)

// This struct marks which Selectable is currently selected. All connected Selectables will
// reference it and hence be able to know when they are selected and not.
type Focus struct {
	Current *Selectable
}

func NewFocus(selected *Selectable) *Focus {
	return &Focus{
		Current: selected,
	}
}

type Selectable struct {
	*textbox.Textbox
	NormalColor     colors.ColorPair
	SelectedColor   colors.ColorPair
	focus           *Focus
	Hovered         bool
	OnHoverStart    *events.Event
	OnHoverEnd      *events.Event
	OnHoverStartBus *events.EventBus
	Callback        func(*commands.Commands)
	Up              *Selectable
	Down            *Selectable
	Left            *Selectable
	Right           *Selectable
	responsive      bool // Don't like this - But for now it seems the only solution..
}

func (s *Selectable) Update(cmd *commands.Commands) {
	s.Textbox.Update(cmd)
	scene, _ := commands.Get[engine.Scene](cmd)

	if cursorNode, ok := engine.GetNodeByType[*cursor.Cursor](scene); ok {
		cursor, _ := engine.As[*cursor.Cursor](cursorNode.GetValue())
		absRect := s.GetAbsRect()
		if absRect.Contains(cursor.Rect.Cx(), cursor.Rect.Cy()) {
			if !s.Hovered {
				s.focus.Current = s
			}
			s.Hovered = true
		} else {
			s.Hovered = false
		}
	}

	if s.Selected() {
		s.SetSelectState(true)
	} else {
		s.SetSelectState(false)
	}

	UIControls := cmd.InputHandler.InputSchemes["UIControls"]
	if UIControls.PollAction("UIConfirm") && s.Selected() {
		s.Callback(cmd)
	}

	if UIControls.PollAction("UIClick") && s.Selected() {
		s.Callback(cmd)
	}

	if !s.responsive {
		s.responsive = true
		return
	}

	if s.Selected() {
		if UIControls.PollAction("UIUp") && s.Up != nil {
			s.focus.Current = s.Up
			s.Up.responsive = false
			fmt.Println("Move Up")
		}

		if UIControls.PollAction("UIDown") && s.Down != nil {
			s.focus.Current = s.Down
			s.Down.responsive = false
			fmt.Println("Move Down")
		}

		if UIControls.PollAction("UILeft") && s.Left != nil {
			s.focus.Current = s.Left
			s.Left.responsive = false
			fmt.Println("Move Left")
		}

		if UIControls.PollAction("UIRight") && s.Right != nil {
			s.focus.Current = s.Right
			s.Right.responsive = false
			fmt.Println("Move Right")
		}
	}
}

func (s *Selectable) SetSelectState(selected bool) {
	if selected {
		s.Color = s.SelectedColor
	} else {
		s.Color = s.NormalColor
	}
}

func (s *Selectable) Selected() bool {
	return s.focus.Current == s
}

func (s *Selectable) SetNext(direction maths.Direction, selectable *Selectable) {
	switch direction {
	case maths.DirUp:
		s.Up = selectable
	case maths.DirDown:
		s.Down = selectable
	case maths.DirLeft:
		s.Left = selectable
	case maths.DirRight:
		s.Right = selectable
	}
}

func LinkFromList(vertical bool, selectables ...*Selectable) {
	if vertical {
		for i := range selectables {
			if i == 0 {
				selectables[i].Up = selectables[len(selectables)-1]
				selectables[i].Down = selectables[i+1]
			} else if i == len(selectables)-1 {
				selectables[i].Up = selectables[i-1]
				selectables[i].Down = selectables[0]
			} else {
				selectables[i].Up = selectables[i-1]
				selectables[i].Down = selectables[i+1]
			}
		}
	} else {
		for i := range selectables {
			if i == 0 {
				selectables[i].Left = selectables[len(selectables)-1]
				selectables[i].Right = selectables[i+1]
			} else if i == len(selectables)-1 {
				selectables[i].Left = selectables[i-1]
				selectables[i].Right = selectables[0]
			} else {
				selectables[i].Left = selectables[i-1]
				selectables[i].Right = selectables[i+1]
			}
		}
	}
}

func defaultSelectable(textbox *textbox.Textbox) *Selectable {
	onHoverStart := events.NewEvent()
	s := &Selectable{
		Textbox: textbox,
		NormalColor: colors.ColorPair{
			BrightColor: color.RGBA{255, 255, 255, 255},
			DarkColor:   color.RGBA{100, 100, 100, 255},
		},
		SelectedColor: colors.ColorPair{
			BrightColor: color.RGBA{255, 0, 0, 255},
			DarkColor:   color.RGBA{150, 50, 50, 255},
		},
		OnHoverStart:    onHoverStart,
		OnHoverEnd:      events.NewEvent(),
		OnHoverStartBus: events.NewBusFrom(onHoverStart),
		Callback:        func(c *commands.Commands) {},
	}

	s.focus = &Focus{Current: s}
	return s
}

func NewSelectable(textbox *textbox.Textbox, options ...utils.Option[Selectable]) *Selectable {
	selectable := defaultSelectable(textbox)

	for _, option := range options {
		option(selectable)
	}

	return selectable
}

func WithNormalColor(color colors.ColorPair) utils.Option[Selectable] {
	return func(s *Selectable) {
		s.NormalColor = color
	}
}

func WithSelectedColor(color colors.ColorPair) utils.Option[Selectable] {
	return func(s *Selectable) {
		s.SelectedColor = color
	}
}

func WithCallback(callback func(cmd *commands.Commands)) utils.Option[Selectable] {
	return func(s *Selectable) {
		s.Callback = callback
	}
}

func WithSelected(selected bool) utils.Option[Selectable] {
	return func(s *Selectable) {
		s.SetSelectState(selected)
	}
}

func WithFocus(focus *Focus) utils.Option[Selectable] {
	return func(s *Selectable) {
		s.focus = focus
	}
}
