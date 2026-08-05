package player

type Episode struct{}

type Podcast struct{}

type SearchResult struct{}

type Player interface {
	Name() string

	Search(query string) (*SearchResult, error)
}
