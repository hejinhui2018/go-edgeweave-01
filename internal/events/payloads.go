package events

type ReleaseCreatedData struct {
	Application string `json:"application"`
	Version     string `json:"version"`
	NodeCount   int    `json:"node_count"`
	WaveCount   int    `json:"wave_count"`
}

type StateChangeData struct {
	From string `json:"from"`
	To   string `json:"to"`
	Why  string `json:"why,omitempty"`
}

type NodeResultData struct {
	Attempt int    `json:"attempt"`
	Healthy bool   `json:"healthy"`
	Message string `json:"message"`
}
