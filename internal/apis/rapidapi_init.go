package apis

import "os"

var (
	rapidApiKey string
)

// init function to initialize the RapidAPI API Key
func init() {
	rapidApiKey = os.Getenv("RAPIDAPI_API_KEY")
}
