package model

// Config is one file fetched from the forge (or returned to Woodpecker).
type Config struct {
	Name string `json:"name"`
	Data string `json:"data"`
}

// Unknown JSON fields (repo, pipeline, netrc) are deliberately ignored.
type Request struct {
	Configuration []Config `json:"configuration"`
}

type Response struct {
	Configs []Config `json:"configs"`
}
