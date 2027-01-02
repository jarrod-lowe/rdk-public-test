package front

import (
	"context"
	"os"

	api "github.com/jarrod-lowe/rdk-public-test/rdk-managed/api/front"
)

// GetVersion says which version answers.
func (h *Handler) GetVersion(
	_ context.Context, _ api.GetVersionRequest,
) (api.GetVersionReply, error) {
	return api.GetVersion200{Body: api.Version{Code: code, Version: os.Getenv("AWS_LAMBDA_FUNCTION_VERSION")}}, nil
}
