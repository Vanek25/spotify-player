package spotify

type Artist struct {
	Name string `json:"name"`
}

type Track struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	DurationMs int      `json:"duration_ms"`
	Artists    []Artist `json:"artists"`
	Album      Album    `json:"album"`
}

type Device struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Type           string `json:"type"`
	VolumePercent  *int   `json:"volume_percent"`
	IsActive       bool   `json:"is_active"`
	SupportsVolume bool   `json:"supports_volume"`
	IsRestricted   bool   `json:"is_restricted"`
}

type PlaybackState struct {
	Device               Device `json:"device"`
	Item                 *Track `json:"item"`
	IsPlaying            bool   `json:"is_playing"`
	ProgressMs           *int   `json:"progress_ms"`
	ShuffleState         bool   `json:"shuffle_state"`
	RepeatState          string `json:"repeat_state"`
	CurrentlyPlayingType string `json:"currently_playing_type"`
}

type Image struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type Album struct {
	Name   string  `json:"name"`
	Images []Image `json:"images"`
}
