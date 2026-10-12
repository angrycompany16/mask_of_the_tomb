package slider

import (
	"fmt"
	"mask_of_the_tomb/internal/backend/events"
	"mask_of_the_tomb/internal/backend/maths"
	"mask_of_the_tomb/internal/engine/actors/UI/selectable"
	"mask_of_the_tomb/internal/engine/commands"
)

type Slider struct {
	*selectable.Selectable
	Description string
	Min         float64
	Max         float64
	Step        float64
	Default     float64
	val         float64
	OnChangeEv  *events.Event
}

func (s *Slider) Init(cmd *commands.Commands) {
	s.Selectable.Init(cmd)
	s.Text = fmt.Sprintf("%s: < %d%% >", s.Description, int(s.val))
}

func (s *Slider) Update(cmd *commands.Commands) {
	s.Selectable.Update(cmd)

	if !s.Selected() {
		return
	}

	UIControls := cmd.InputHandler.InputSchemes["UIControls"]
	if UIControls.PollAction("UILeft") {
		s.OnChangeEv.Raise()
		s.val -= s.Step
	}

	if UIControls.PollAction("UIRight") {
		s.OnChangeEv.Raise()
		s.val += s.Step
	}

	// lovely
	s.val = maths.Clamp(s.val, s.Min, s.Max)
	s.Text = fmt.Sprintf("%s: < %d%% >", s.Description, int(s.val))
}

func NewSlider(selectable *selectable.Selectable, min, max, step, _default float64, description string) *Slider {
	return &Slider{
		Selectable:  selectable,
		Description: description,
		Min:         min,
		Max:         max,
		Step:        step,
		Default:     _default,
		val:         _default,
		OnChangeEv:  events.NewEvent(),
	}
}
