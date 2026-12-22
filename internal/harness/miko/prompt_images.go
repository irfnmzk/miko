package miko

import (
	"strings"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/harness/machinetools"
)

func fitPromptImages(prompt harness.Prompt) harness.Prompt {
	fitted := harness.Prompt{Text: prompt.Text}
	for _, picture := range prompt.Images {
		result := machinetools.FitImage(picture)
		if result.Fits {
			fitted.Images = append(fitted.Images, result.Image)
		} else {
			fitted.Text = strings.TrimSpace(fitted.Text + "\n" + result.Note)
		}
	}
	return fitted
}

func blindModelNotice(modelName string, count int) string {
	if count == 1 {
		return modelName + " can't see images, so the image wasn't sent."
	}
	return modelName + " can't see images, so the images weren't sent."
}
