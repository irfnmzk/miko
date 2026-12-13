package bot

import (
	"math/rand/v2"
	"slices"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

var (
	pictureShapes = []string{"circle", "squircle", "hex", "drop", "triangle", "diamond", "pill", "tall", "flower", "shield", "octagon"}
	pictureEyes   = []string{"dot", "happy", "wink", "line", "big", "sleepy", "oval", "spark", "specs"}
	pictureMouths = []string{"smile", "open", "flat", "o", "grin", "cat", "none"}
	pictureColors = []string{"blue", "sky", "teal", "green", "lime", "amber", "orange", "red", "pink", "violet", "indigo", "slate"}
)

func pick(choices []string) string {
	return choices[rand.IntN(len(choices))]
}

func randomPicture() api.BotPicture {
	return api.BotPicture{Shape: pick(pictureShapes), Eyes: pick(pictureEyes), Mouth: pick(pictureMouths), Color: pick(pictureColors)}
}

func checkPicture(picture *api.BotPicture) (api.BotPicture, error) {
	if picture == nil {
		return randomPicture(), nil
	}
	checked := *picture
	parts := []struct {
		value   *string
		choices []string
	}{{&checked.Shape, pictureShapes}, {&checked.Eyes, pictureEyes}, {&checked.Mouth, pictureMouths}, {&checked.Color, pictureColors}}
	for _, part := range parts {
		if *part.value == "" {
			*part.value = pick(part.choices)
			continue
		}
		if !slices.Contains(part.choices, *part.value) {
			return api.BotPicture{}, problem.New("That picture part does not exist.")
		}
	}
	return checked, nil
}

func setPicture(record *store.Bot, picture api.BotPicture) {
	record.PictureShape = picture.Shape
	record.PictureEyes = picture.Eyes
	record.PictureMouth = picture.Mouth
	record.PictureColor = picture.Color
}

func pictureOf(record store.Bot) api.BotPicture {
	return api.BotPicture{Shape: record.PictureShape, Eyes: record.PictureEyes, Mouth: record.PictureMouth, Color: record.PictureColor}
}
