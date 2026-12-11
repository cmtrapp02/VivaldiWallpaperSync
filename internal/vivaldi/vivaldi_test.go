package vivaldi

import (
	"errors"
	"testing"
)

func TestParseDailyImage(t *testing.T) {
	data := []byte(`{"vivaldi":{"themes":{"system":[
		{"id":"Vivaldi1","name":"Vivaldi","backgroundSource":"","backgroundImage":"/resources/bg.webp"},
		{"id":"Vivaldi2","name":"Dark","backgroundSource":"UNSPLASH_DAILY_IMAGE","backgroundImage":"https://downloads.vivaldi.com/background/images/old-full"}],
		"unsplash_cache":{"authorName":"Andrew Small","timestamp":1.796942514852e+12,"url":"https://downloads.vivaldi.com/background/images/EfhCUc_fjrU-full"}}}}`)
	img, err := parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if img.URL != "https://downloads.vivaldi.com/background/images/EfhCUc_fjrU-full" {
		t.Errorf("URL = %q", img.URL)
	}
	if img.AuthorName != "Andrew Small" || img.ThemeName != "Dark" || img.FetchedAt.IsZero() {
		t.Errorf("got %+v", img)
	}
}

func TestParseFallsBackToThemeURL(t *testing.T) {
	data := []byte(`{"vivaldi":{"themes":{"system":[
		{"name":"Dark","backgroundSource":"UNSPLASH_DAILY_IMAGE","backgroundImage":"https://example.com/a-full"}]}}}`)
	img, err := parse(data)
	if err != nil || img.URL != "https://example.com/a-full" {
		t.Fatalf("img=%+v err=%v", img, err)
	}
}

func TestParseDailyImageOff(t *testing.T) {
	data := []byte(`{"vivaldi":{"themes":{"system":[{"backgroundSource":"","backgroundImage":"/resources/bg.webp"}]}}}`)
	if _, err := parse(data); !errors.Is(err, ErrDailyImageOff) {
		t.Fatalf("err = %v, want ErrDailyImageOff", err)
	}
}

func TestParseBadJSON(t *testing.T) {
	if _, err := parse([]byte(`{"vivaldi":`)); err == nil || errors.Is(err, ErrDailyImageOff) {
		t.Fatalf("err = %v, want parse error", err)
	}
}
