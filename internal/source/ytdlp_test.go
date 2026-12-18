package source

import "testing"

func TestDecodeVideoMetadataUsesFirstSearchResult(t *testing.T) {
	data := []byte(`{
		"title": "ayake",
		"webpage_url": "ytsearch1:ayake",
		"entries": [{
			"id": "video-id",
			"title": "Azhake",
			"duration": 186,
			"webpage_url": "https://example.com/watch",
			"url": "https://example.com/audio"
		}]
	}`)

	video, err := decodeVideoMetadata(data)
	if err != nil {
		t.Fatal(err)
	}
	if video.ID != "video-id" || video.Title != "Azhake" {
		t.Fatalf("got video %q (%q), want first search result", video.ID, video.Title)
	}
	if video.Webpage != "https://example.com/watch" || video.URL != "https://example.com/audio" {
		t.Fatalf("got webpage %q and audio URL %q", video.Webpage, video.URL)
	}
}

func TestDecodeVideoMetadataRejectsMissingAudioURL(t *testing.T) {
	_, err := decodeVideoMetadata([]byte(`{"title":"ayake","webpage_url":"ytsearch1:ayake"}`))
	if err == nil {
		t.Fatal("expected an error when yt-dlp returns no playable audio URL")
	}
}
