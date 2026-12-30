package feature

import (
	"net/http"

	"app.local/server/internal/domain"
	"app.local/server/pkg/response"
)

// RegisterErrorMappings maps this starter's domain errors to public status codes and error codes.
func (h *Handler) RegisterErrorMappings(mapper *response.ErrorMapper) {
	mapper.Register(domain.ErrFeatureFlagNotFound, http.StatusNotFound, domain.CodeFeatureFlagNotFound)
	mapper.Register(domain.ErrFeatureOverrideNotFound, http.StatusNotFound, domain.CodeFeatureOverrideNotFound)
	mapper.Register(domain.ErrFeatureOverrideVersionConflict, http.StatusPreconditionFailed,
		domain.CodeFeatureOverrideVersionConflict)
	mapper.Register(domain.ErrFeatureOverridePreconditionRequired, http.StatusPreconditionRequired,
		domain.CodeFeatureOverridePreconditionRequired)
}
