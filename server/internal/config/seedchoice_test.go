package config

import (
	"testing"

	"qinqin/internal/seedchoice"
)

// The image's languages stand in while QINQIN_SEED_LANGUAGES is empty (the
// compose file passes it empty); a value of its own wins.
func TestLoadSeedChoiceFallsBackToTheImage(t *testing.T) {
	env := map[string]string{"QINQIN_DATA_LANGUAGES": "zh", "QINQIN_DATA_MEANINGS": "de", "QINQIN_SEED_LANGUAGES": ""}
	get := func(k string) string { return env[k] }
	c, ok, err := LoadSeedChoice(get)
	if err != nil || !ok || c.Languages[0] != "zh" || c.Meanings[0] != "de" {
		t.Fatalf("image fallback: %+v %v %v", c, ok, err)
	}
	env["QINQIN_SEED_LANGUAGES"] = "ja"
	if c, ok, _ = LoadSeedChoice(get); !ok || c.Languages[0] != "ja" || len(c.Meanings) != 0 {
		t.Errorf("own value: %+v", c)
	}
	env = map[string]string{}
	if c, ok, err = LoadSeedChoice(get); ok || err != nil || c.All != (seedchoice.Choice{}).All {
		t.Errorf("nothing set: %+v %v %v", c, ok, err)
	}
	env = map[string]string{"QINQIN_DATA_LANGUAGES": "z;h"}
	if _, _, err = LoadSeedChoice(get); err == nil {
		t.Error("a bad image value passed")
	}
}
