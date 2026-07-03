package domain

// ExtractedEntity represents a piece of text that was classified by an ML model.
type ExtractedEntity struct {
	Text  string  `json:"text"`
	Label string  `json:"label"`
	Start int     `json:"start"`
	End   int     `json:"end"`
	Score float32 `json:"score"`
}
