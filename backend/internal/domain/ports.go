package domain

// MetadataProvider is the extension point for scrapers (TMDB, Bangumi,
// embedded tags, ComicInfo, EXIF...). Registering a provider only requires
// implementing this interface and calling hub.RegisterProvider.
type MetadataProvider interface {
	Name() string
	Kinds() []string
	Enrich(asset *Asset) error
}

// PlaybackProvider is the extension point for third-party playback / open
// integrations. A provider turns an asset into one or more URLs; the hub
// never streams media itself.
type PlaybackProvider interface {
	Name() string
	Kinds() []string
	BuildURL(asset *Asset) (string, error)
}
