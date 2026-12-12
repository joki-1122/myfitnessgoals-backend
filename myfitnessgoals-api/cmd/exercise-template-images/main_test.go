package main

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
)

func TestParseNameList(t *testing.T) {
	got := parseNameList(" Ab Scissors,Ab Wheel, ab scissors ,,Škare za trbuh ")
	want := []string{"Ab Scissors", "Ab Wheel", "Škare za trbuh"}

	if len(got) != len(want) {
		t.Fatalf("expected %d names, got %d: %#v", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("name %d: expected %q, got %q", i, want[i], got[i])
		}
	}
}

func TestMissingNamesMatchesEnglishAndCroatian(t *testing.T) {
	templates := []exerciseTemplate{
		{NameEn: "Ab Scissors", NameHr: "Škare za trbuh"},
		{NameEn: "Ab Wheel", NameHr: "Kotač za trbuh"},
	}

	got := missingNames([]string{"ab scissors", "Kotač za trbuh", "Dead Bug"}, templates)
	if len(got) != 1 || got[0] != "Dead Bug" {
		t.Fatalf("expected Dead Bug missing, got %#v", got)
	}
}

func TestBuildPromptUsesTemplateDetailsAndImageConstraints(t *testing.T) {
	prompt := buildPrompt(&exerciseTemplate{
		NameEn:              "Ab Scissors",
		NameHr:              "Škare za trbuh",
		DescriptionEn:       "A core exercise alternating leg movements.",
		Modality:            "Bodyweight Reps",
		PrimaryMuscleGroups: []string{"abdominals"},
		Equipments:          []string{"none"},
	})

	for _, expected := range []string{
		"Exercise: Ab Scissors",
		"Movement category: Bodyweight Reps",
		"Primary muscles engaged: abdominals",
		"Equipment: none",
		"pure white background (#FFFFFF)",
		"#0E5D8F",
		"Same body proportions and same visual scale in every image.",
		"Avoid: text, labels, logos, watermarks",
	} {
		if !strings.Contains(prompt, expected) {
			t.Fatalf("prompt missing %q:\n%s", expected, prompt)
		}
	}
}

func TestParseGeminiImage(t *testing.T) {
	imageData := []byte("png-bytes")
	response := `{
		"candidates": [{
			"content": {
				"parts": [{
					"inlineData": {
						"mimeType": "image/png",
						"data": "` + base64.StdEncoding.EncodeToString(imageData) + `"
					}
				}]
			}
		}]
	}`

	got, err := parseGeminiImage([]byte(response))
	if err != nil {
		t.Fatalf("parseGeminiImage returned error: %v", err)
	}
	if !bytes.Equal(got.Data, imageData) {
		t.Fatalf("expected image bytes %q, got %q", imageData, got.Data)
	}
	if got.MIMEType != "image/png" {
		t.Fatalf("expected image/png, got %q", got.MIMEType)
	}
}

func TestSlugify(t *testing.T) {
	if got := slugify("Ab Wheel / Škare"); got != "ab-wheel-kare" {
		t.Fatalf("expected ab-wheel-kare, got %q", got)
	}
}
