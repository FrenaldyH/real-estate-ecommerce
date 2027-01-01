package dto

type ChatResponse struct {
	Answer string `json:"answer"`
	// Sources are the titles of the retrieved texts. Only the evaluation reads them.
	Sources []string `json:"-"`
}
