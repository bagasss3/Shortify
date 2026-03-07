package service

import (
	"encoding/json"

	custError "github.com/bagasss3/Shortify/internal/error"
	"github.com/bagasss3/Shortify/pkg/model"
)

// convertApiError converts an API error response into a `CustomError`
func convertApiError(resultError string) error {
	var apiError model.JsonResponsError
	if err := json.Unmarshal([]byte(resultError), &apiError); err != nil {
		return custError.New(custError.ErrInternalServer, "failed to parse error response")
	}

	// Get mapped error type based on status code
	errorType := custError.GetErrorByStatusCode(apiError.StatusCode)

	// Use the developer message from the API if available
	developerMessage := apiError.DeveloperMessage
	if developerMessage == nil {
		developerMessage = apiError.ErrorMessage
	}

	return custError.New(errorType, developerMessage.(string))
}
