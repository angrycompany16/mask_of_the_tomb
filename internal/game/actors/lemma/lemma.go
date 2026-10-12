package lemma

import (
	"mask_of_the_tomb/internal/backend/events"
	"mask_of_the_tomb/internal/engine/actors/transform2D"
	"mask_of_the_tomb/internal/engine/commands"
	"mask_of_the_tomb/internal/game/actors/speechbubble"
	"mask_of_the_tomb/internal/game/actors/trigger"
)

type Lemma struct {
	*transform2D.Transform2D
	trigger      *trigger.Trigger
	canInteract  bool
	onCollision  *events.EventBus
	Speechbubble *speechbubble.SpeechBubble
}

func (l *Lemma) Update(cmd *commands.Commands) {
	l.Transform2D.Update(cmd)
	// 1. Show a button prompt whenever we interact with the player
	// 2. When button is pressed, play some audio and show some dialogue.
	//    For the moment something like "Here are a couple of hints" should work
	// 3. Disappear or something when the hint is over?
	// 4. Optional idea: Zoom in on the characters whenever dialogue is happening
	// 5. Add something like looking at the player when he moves past (i.e. flip axis). Should be easy.

	l.Speechbubble.Hidden = !l.canInteract

	if value, raised := l.onCollision.Poll(); raised && value["otherName"] == "Player" {
		l.canInteract = true
	} else {
		l.canInteract = false
	}
}

func NewLemma(transform *transform2D.Transform2D, trigger *trigger.Trigger, speechbubble *speechbubble.SpeechBubble) *Lemma {
	return &Lemma{
		Transform2D:  transform,
		trigger:      trigger,
		Speechbubble: speechbubble,
		onCollision:  events.NewBusFrom(trigger.OnCollision),
	}
}
