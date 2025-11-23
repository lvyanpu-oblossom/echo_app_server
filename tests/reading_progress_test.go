package ai

import (
	"echo_app_golang/util"
	"fmt"
	"testing"
)

func TestReportReadingProgress(t *testing.T) {
	util.NewHttpClient("POST", fmt.Sprintf("%s/stories/%s/reading_progress", BaseURL, "6")).
		SetHeader("Authorization", TestToken).
		SetJSONBody(map[string]interface{}{
			"chapter": 5,
			"offset":  100,
		}).
		PrintCurl().
		SendAndValidate(t).
		ExpectStatusCode(200).
		ExpectNoError().
		PrintBody()
}
