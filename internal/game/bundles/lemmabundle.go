package bundles

import (
	"fmt"
	"mask_of_the_tomb/internal/backend/maths"
	"mask_of_the_tomb/internal/backend/renderer"
	"mask_of_the_tomb/internal/engine"
	"mask_of_the_tomb/internal/engine/actors/animatedsprite"
	"mask_of_the_tomb/internal/engine/actors/graphic"
	"mask_of_the_tomb/internal/engine/actors/transform2D"
	"mask_of_the_tomb/internal/engine/commands"
	"mask_of_the_tomb/internal/game/actors/lemma"
	"mask_of_the_tomb/internal/game/actors/speechbubble"
	"mask_of_the_tomb/internal/game/actors/trigger"

	ebitenLDTK "github.com/angrycompany16/ebiten-LDTK"
)

// Dud tbh. Do we even need entities...
func makeLemmaBundle(entity *ebitenLDTK.Entity, level *ebitenLDTK.Level) engine.Bundle {
	return func(cmd *commands.Commands, scene *engine.Scene) *engine.Node {
		interactRegionField, _ := entity.GetFieldByName("InteractRegion")
		regionIid := ebitenLDTK.As[ebitenLDTK.EntityRef](interactRegionField).EntityIid
		interactRegion, _ := level.GetEntityByIid(regionIid)

		relPosX := interactRegion.Px[0] - entity.Px[0]
		relPosY := interactRegion.Px[1] - entity.Px[1]
		triggerActor := trigger.NewTrigger(
			graphic.NewGraphic(
				graphic.WithTransform(
					transform2D.NewTransform2D(
						transform2D.WithPos(relPosX, relPosY),
					),
				),
			),
			trigger.WithRect(maths.NewRect(interactRegion.Px[0], interactRegion.Px[1], interactRegion.Width, interactRegion.Height)),
			trigger.WithName(fmt.Sprintf("Leamma-%s", regionIid)),
		)

		sprite := animatedsprite.NewAnimatedSprite(
			graphic.NewGraphic(),
			map[string]*animatedsprite.Clip{
				"Idle": animatedsprite.NewClip("sprites/NPC/lemma.png", 9, 17, animatedsprite.Loop, 100, ""),
			},
			renderer.TextureTarget("LevelTextureRaw"), 1, 0.5, 0.5, "Idle",
		)

		w, h := 12.0, 12.0
		speechBubbleNode := scene.SpawnBundleV2(cmd, makeSpeechBubbleBundle(nil, w, h, 16, true))
		speecBubbleActor, _ := engine.As[*speechbubble.SpeechBubble](speechBubbleNode.GetValue())

		lemmaActor := lemma.NewLemma(
			transform2D.NewTransform2D(transform2D.WithPos(entity.Px[0], entity.Px[1])), triggerActor, speecBubbleActor,
		)

		lemmaParent := scene.SpawnActor("Lemma", lemmaActor, cmd)

		lemmaParent.AddChild(triggerActor, "Trigger", engine.MakeOnTreeAdd(triggerActor, cmd))

		lemmaParent.AddChild(sprite, "Sprite", engine.MakeOnTreeAdd(sprite, cmd))

		speecBubbleActor.Anchor = sprite.Transform2D
		speecBubbleActor.SetPos(entity.Px[0]+entity.Width, entity.Px[1], cmd.Renderer.GetPixelScale())

		return lemmaParent
	}
}
