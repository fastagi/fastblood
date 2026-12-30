package commands

import "strings"

// Templates for `make:module --scope=user`: every record belongs to the person who made it, every
// query names that person, and the generated tests prove it.
//
// Storage and transport are the organization-scoped templates with another owner. Only the service
// differs, because a person needs no role for their own data.

var (
	ownedDomainTemplate         = ownedByUser(scopedDomainTemplate)
	ownedModelTemplate          = ownedByUser(scopedModelTemplate)
	ownedHandlerTemplate        = ownedByUser(scopedHandlerTemplate)
	ownedRepositoryTemplate     = ownedByUser(scopedRepositoryTemplate)
	ownedRepositoryTestTemplate = ownedByUser(scopedRepositoryTestTemplate)
	ownedMigrationTemplate      = ownedByUser(scopedMigrationTemplate)
	ownedOpenAPIFragment        = strings.Replace(openAPIFragmentTemplate,
		"resources owned by no one yet; add ownership before production use.",
		"resources. People see and change only their own.", 1)
)

func ownedByUser(template string) string {
	const (
		activeOrganization = `// activeOrganization returns the membership that the organization_context middleware verified.
// It is the only source of the organization: never read an organization ID from the header, the
// path, the query, or the body.
func activeOrganization(c *gin.Context) (domain.OrganizationContext, bool) {
	organization, ok := domain.OrganizationContextFromContext(c.Request.Context())
	if !ok {
		response.HandleError(c, "Organization context required", domain.ErrOrganizationContextRequired)
		return domain.OrganizationContext{}, false
	}
	return organization, true
}

`
		getUser = "userID, ok := httphandler.GetUserID(c)"
	)
	return strings.NewReplacer(
		activeOrganization, "",
		"organization, ok := activeOrganization(c)", getUser,
		"c.Request.Context(), organization", "c.Request.Context(), userID",
		"\t\"app.local/server/internal/domain\"\n\t\"app.local/server/internal/infra/config\"", "\t\"app.local/server/internal/infra/config\"",
		"// Handler handles organization-scoped HTTP requests for {{.ModelName}}.",
		"// Handler handles HTTP requests for {{.ModelName}}. The person comes from the verified token only:\n// never read a user ID from a header, the path, the query, or the body.",
		"without the organization foreign key, which\n// would need the organization tables in this isolated schema",
		"without the user foreign key, which\n// would need the users table in this isolated schema",
		"REFERENCES organizations (id)", "REFERENCES users (id)",
		"OneOrganization", "OneUser",
		"ErrOrganizationContextRequired", "ErrPermissionDenied",
		"an organization-owned", "a user-owned",
		"organization-owned", "user-owned",
		"one organization", "one user",
		"another organization", "another user",
		"OrganizationID", "UserID",
		"organizationID", "userID",
		"_organization", "_user",
		"organization_id", "user_id",
	).Replace(template)
}

const ownedServiceTemplate = `package {{.PackageName}}

import (
	"context"
	"strings"

	"app.local/server/internal/domain"
)

// Service defines the business interface for {{.ModelName}}. Every method takes the signed-in person,
// who reads and changes only their own records.
type Service interface {
	Create(ctx context.Context, userID uint, req *Create{{.ModelName}}Request) (*domain.{{.ModelName}}, error)
	Update(ctx context.Context, userID, id uint, req *Update{{.ModelName}}Request) (*domain.{{.ModelName}}, error)
	Delete(ctx context.Context, userID, id uint) error
	GetByID(ctx context.Context, userID, id uint) (*domain.{{.ModelName}}, error)
	List(ctx context.Context, userID uint, page, pageSize int) ([]*domain.{{.ModelName}}, int64, error)
}

type service struct {
	repo domain.{{.ModelName}}Repository
}

var _ Service = (*service)(nil)

// NewService creates a new {{.Package}} service.
func NewService(repo domain.{{.ModelName}}Repository) *service {
	return &service{repo: repo}
}

func (s *service) Create(ctx context.Context, userID uint, req *Create{{.ModelName}}Request) (*domain.{{.ModelName}}, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, domain.ErrInvalidInput
	}

	item := &domain.{{.ModelName}}{UserID: userID, Name: name}
	if err := s.repo.Create(ctx, item); err != nil {
		return nil, err
	}

	return item, nil
}

func (s *service) Update(ctx context.Context, userID, id uint, req *Update{{.ModelName}}Request) (*domain.{{.ModelName}}, error) {
	item, err := s.repo.FindByID(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, domain.ErrInvalidInput
		}
		item.Name = name
	}

	if err := s.repo.Update(ctx, item); err != nil {
		return nil, err
	}

	return item, nil
}

func (s *service) Delete(ctx context.Context, userID, id uint) error {
	return s.repo.Delete(ctx, userID, id)
}

func (s *service) GetByID(ctx context.Context, userID, id uint) (*domain.{{.ModelName}}, error) {
	return s.repo.FindByID(ctx, userID, id)
}

func (s *service) List(ctx context.Context, userID uint, page, pageSize int) ([]*domain.{{.ModelName}}, int64, error) {
	return s.repo.FindAll(ctx, userID, page, pageSize)
}
`

// ownedServiceTestTemplate keeps the in-memory repository of the organization-scoped test.
var ownedServiceTestTemplate = ownedByUser(scopedServiceTestTemplate[:strings.Index(scopedServiceTestTemplate, "func membership(")]) +
	`func Test{{.ServiceName}}HidesAnotherPersonsRecords(t *testing.T) {
	svc := NewService(newMemoryRepository())
	ctx := context.Background()
	const me, other = uint(1), uint(2)

	created, err := svc.Create(ctx, me, &Create{{.ModelName}}Request{Name: "Example"})
	require.NoError(t, err)
	assert.Equal(t, me, created.UserID)

	_, err = svc.GetByID(ctx, other, created.ID)
	assert.ErrorIs(t, err, domain.ErrNotFound)

	renamed := "Taken"
	_, err = svc.Update(ctx, other, created.ID, &Update{{.ModelName}}Request{Name: &renamed})
	assert.ErrorIs(t, err, domain.ErrNotFound)
	assert.ErrorIs(t, svc.Delete(ctx, other, created.ID), domain.ErrNotFound)

	items, total, err := svc.List(ctx, other, 1, 15)
	require.NoError(t, err)
	assert.Empty(t, items)
	assert.Zero(t, total)

	unchanged, err := svc.GetByID(ctx, me, created.ID)
	require.NoError(t, err)
	assert.Equal(t, "Example", unchanged.Name)
}
`

// ownedModuleTemplates maps each unscoped module template to its user-owned variant.
var ownedModuleTemplates = map[string]string{
	domainTemplate:      ownedDomainTemplate,
	modelTemplate:       ownedModelTemplate,
	serviceTemplate:     ownedServiceTemplate,
	handlerTemplate:     ownedHandlerTemplate,
	repositoryTemplate:  ownedRepositoryTemplate,
	serviceTestTemplate: ownedServiceTestTemplate,
	migrationTemplate:   ownedMigrationTemplate,
}
