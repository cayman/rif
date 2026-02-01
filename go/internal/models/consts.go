package models

// Database IDs
const (
	ClassifierHeadID    = 1
	ClassifierTagID     = 4
	ClassifierPublishID = 9

	NodeTypeVerse   = 1
	NodeTypeArticle = 2
	NodeTypeNotice  = 3
)

// Classifier Codes
const (
	CodeHead = "head"
	CodeTag  = "tag"
)

// Config
var (
	// MainPageTerms - list of term IDs to show on main page
	MainPageTerms = []int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13}
)
