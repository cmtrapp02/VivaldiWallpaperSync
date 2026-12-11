package unsplash

import (
	"testing"

	"github.com/cmtrapp02/VivaldiWallpaperSync/internal/display"
)

func TestPhotoIDFromVivaldiURL(t *testing.T) {
	cases := map[string]string{
		"https://downloads.vivaldi.com/background/images/EfhCUc_fjrU-full": "EfhCUc_fjrU",
		"https://downloads.vivaldi.com/background/images/a-b-c-regular":    "a-b-c",
		"https://downloads.vivaldi.com/background/images/xyz":              "xyz",
	}
	for in, want := range cases {
		if got, ok := PhotoIDFromVivaldiURL(in); !ok || got != want {
			t.Errorf("%s: got %q %v, want %q", in, got, ok, want)
		}
	}
	if _, ok := PhotoIDFromVivaldiURL("https://example.com/images/abc-full"); ok {
		t.Error("non-Vivaldi URL should not match")
	}
}

func TestImageURL(t *testing.T) {
	p := Photo{Width: 6000, Height: 4000}
	p.URLs.Raw = "https://images.unsplash.com/photo-1?ixid=abc"

	// 2560x1440 with a 3:2 photo: width is the limit.
	if got, want := p.ImageURL(display.Size{W: 2560, H: 1440}), "https://images.unsplash.com/photo-1?ixid=abc&fm=jpg&q=90&fit=max&w=2560"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	// Portrait screen: height is the limit, 2560 tall needs 3840 wide.
	if got, want := p.ImageURL(display.Size{W: 1440, H: 2560}), "https://images.unsplash.com/photo-1?ixid=abc&fm=jpg&q=90&fit=max&w=3840"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	// Never upscale past the original; unknown screen means original.
	if got, want := p.ImageURL(), "https://images.unsplash.com/photo-1?ixid=abc&fm=jpg&q=90&fit=max&w=6000"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestImageURLCoversAllMonitors(t *testing.T) {
	p := Photo{Width: 6000, Height: 4000}
	p.URLs.Raw = "https://images.unsplash.com/photo-1"
	// A 1440p landscape monitor plus a 4K portrait one: the portrait one needs 5760 wide.
	got := p.ImageURL(display.Size{W: 2560, H: 1440}, display.Size{W: 2160, H: 3840})
	if want := "https://images.unsplash.com/photo-1?fm=jpg&q=90&fit=max&w=5760"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestImageURLSmallOriginalUsesLargest(t *testing.T) {
	// Asked for 4K but the photo is only 3000x2000: take the original.
	p := Photo{Width: 3000, Height: 2000}
	p.URLs.Raw = "https://images.unsplash.com/photo-1"
	if got, want := p.ImageURL(display.Size{W: 3840, H: 2160}), "https://images.unsplash.com/photo-1?fm=jpg&q=90&fit=max&w=3000"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
