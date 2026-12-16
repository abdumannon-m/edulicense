package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"edu-license/pkg/app"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// certificateStore stands in for Postgres: it holds one application and the
// licenses saved so far, keyed by the application they belong to.
type certificateStore struct {
	Store
	application app.TestCenterApplication
	linked      map[string]app.Certificate // by application ID
	legacy      *app.Certificate           // an old license with no link yet
	orphan      *app.Certificate           // a license whose application was deleted
	created     []app.CertificateInput
	updatedID   string
	updatedName string
	updatedCode string
}

func (s *certificateStore) ApplicationByID(ctx context.Context, id string) (app.TestCenterApplication, error) {
	return s.application, nil
}

func (s *certificateStore) CertificateByApplicationID(ctx context.Context, applicationID string) (app.Certificate, error) {
	if certificate, ok := s.linked[applicationID]; ok {
		return certificate, nil
	}
	return app.Certificate{}, pgx.ErrNoRows
}

func (s *certificateStore) AdoptLegacyCertificate(ctx context.Context, applicationID string) (app.Certificate, error) {
	if s.legacy == nil {
		return app.Certificate{}, pgx.ErrNoRows
	}
	certificate := *s.legacy
	certificate.ApplicationID = applicationID
	s.legacy = nil
	s.linked[applicationID] = certificate
	return certificate, nil
}

func (s *certificateStore) AdoptOrphanedCertificate(ctx context.Context, applicationID, testCenterCode string) (app.Certificate, error) {
	if s.orphan == nil || s.orphan.TestCenterCode != testCenterCode {
		return app.Certificate{}, pgx.ErrNoRows
	}
	certificate := *s.orphan
	certificate.ApplicationID = applicationID
	s.orphan = nil
	s.linked[applicationID] = certificate
	return certificate, nil
}

func (s *certificateStore) CreateCertificate(ctx context.Context, input app.CertificateInput) (app.Certificate, error) {
	s.created = append(s.created, input)
	certificate := app.Certificate{ID: "cert-new", Slug: input.Slug, ApplicationID: input.ApplicationID, Institution: input.Institution, TestCenterCode: input.TestCenterCode}
	s.linked[input.ApplicationID] = certificate
	return certificate, nil
}

func (s *certificateStore) UpdateCertificateDetails(ctx context.Context, id, institution, testCenterCode string) (app.Certificate, error) {
	s.updatedID, s.updatedName, s.updatedCode = id, institution, testCenterCode
	return app.Certificate{ID: id, Institution: institution, TestCenterCode: testCenterCode}, nil
}

func (s *certificateStore) LogActivity(ctx context.Context, userID, action, entityType, entityID, summary string) error {
	return nil
}

func listedApplication(name, code string) app.TestCenterApplication {
	return app.TestCenterApplication{ID: "8cb8f81c-1111-2222-3333-444444444444", InstitutionName: name, CEEBCode: code, Stage: "in_test_center_list"}
}

func generateLicense(t *testing.T, store *certificateStore) string {
	t.Helper()
	server := newCRMServer(store)
	rec := httptest.NewRecorder()
	target := "/admin/applications/" + store.application.ID + "/certificate"
	req := crmRequest(server, target, url.Values{}, app.User{ID: "admin-1", Role: app.RoleSuperAdmin})
	route := chi.NewRouteContext()
	route.URLParams.Add("id", store.application.ID)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, route))
	server.applicationGenerateCertificate(rec, req)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d (body %q)", rec.Code, http.StatusSeeOther, rec.Body.String())
	}
	location, err := url.QueryUnescape(rec.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	return location
}

func TestGenerateLicenseLinksTheNewLicenseToItsApplication(t *testing.T) {
	store := &certificateStore{application: listedApplication("Sunrise School", "12345"), linked: map[string]app.Certificate{}}

	location := generateLicense(t, store)

	if len(store.created) != 1 {
		t.Fatalf("licenses created = %d, want 1", len(store.created))
	}
	if got := store.created[0].ApplicationID; got != "8cb8f81c-1111-2222-3333-444444444444" {
		t.Errorf("license linked to %q, want the application", got)
	}
	if !strings.Contains(location, "success=License generated") {
		t.Errorf("redirect = %q", location)
	}
}

func TestGenerateLicenseAfterRenameUpdatesTheSameLicense(t *testing.T) {
	store := &certificateStore{
		application: listedApplication("Sunrise International School", "12345"),
		linked: map[string]app.Certificate{
			"8cb8f81c-1111-2222-3333-444444444444": {ID: "cert-1", Slug: "sunrise-school-sat-center-12345-8cb8f81c", Institution: "Sunrise School", TestCenterCode: "12345"},
		},
	}

	location := generateLicense(t, store)

	if len(store.created) != 0 {
		t.Fatalf("licenses created = %d, want 0: a second license must not be made", len(store.created))
	}
	if store.updatedID != "cert-1" || store.updatedName != "Sunrise International School" || store.updatedCode != "12345" {
		t.Errorf("update = (%q, %q, %q), want cert-1 with the new name", store.updatedID, store.updatedName, store.updatedCode)
	}
	if !strings.Contains(location, "success=License updated") {
		t.Errorf("redirect = %q", location)
	}
}

func TestGenerateLicenseAfterCodeCorrectionUpdatesTheSameLicense(t *testing.T) {
	store := &certificateStore{
		application: listedApplication("Sunrise School", "12346"),
		linked: map[string]app.Certificate{
			"8cb8f81c-1111-2222-3333-444444444444": {ID: "cert-1", Institution: "Sunrise School", TestCenterCode: "12345"},
		},
	}

	generateLicense(t, store)

	if len(store.created) != 0 {
		t.Fatalf("licenses created = %d, want 0", len(store.created))
	}
	if store.updatedID != "cert-1" || store.updatedCode != "12346" {
		t.Errorf("update = (%q, code %q), want cert-1 with code 12346", store.updatedID, store.updatedCode)
	}
}

func TestGenerateLicenseWhenNothingChangedSaysAlreadyGenerated(t *testing.T) {
	store := &certificateStore{
		application: listedApplication("Sunrise School", "12345"),
		linked: map[string]app.Certificate{
			"8cb8f81c-1111-2222-3333-444444444444": {ID: "cert-1", Institution: "Sunrise School", TestCenterCode: "12345"},
		},
	}

	location := generateLicense(t, store)

	if len(store.created) != 0 || store.updatedID != "" {
		t.Fatalf("created %d, updated %q; want neither", len(store.created), store.updatedID)
	}
	if !strings.Contains(location, "success=License already generated") {
		t.Errorf("redirect = %q", location)
	}
}

func TestGenerateLicenseAdoptsAnOldUnlinkedLicense(t *testing.T) {
	store := &certificateStore{
		application: listedApplication("Sunrise School", "12345"),
		linked:      map[string]app.Certificate{},
		legacy:      &app.Certificate{ID: "cert-old", Slug: "sunrise-school-sat-center-12345-8cb8f81c", Institution: "Sunrise School", TestCenterCode: "12345"},
	}

	location := generateLicense(t, store)

	if len(store.created) != 0 {
		t.Fatalf("licenses created = %d, want 0: the old license should be reused", len(store.created))
	}
	if _, ok := store.linked["8cb8f81c-1111-2222-3333-444444444444"]; !ok {
		t.Error("old license was not linked to the application")
	}
	if !strings.Contains(location, "success=License already generated") {
		t.Errorf("redirect = %q", location)
	}
}

func TestAdminFindsTheLicenseAfterRenameAndFlagsIt(t *testing.T) {
	application := listedApplication("Sunrise International School", "12345")
	store := &certificateStore{
		application: application,
		linked: map[string]app.Certificate{
			application.ID: {ID: "cert-1", Slug: "sunrise-school-sat-center-12345-8cb8f81c", VerificationID: "EL-SAT-12345-2026", Institution: "Sunrise School", TestCenterCode: "12345"},
		},
	}
	server := newCRMServer(store)

	if err := server.attachApplicationCertificate(context.Background(), &application); err != nil {
		t.Fatal(err)
	}

	if application.CertificateSlug != "sunrise-school-sat-center-12345-8cb8f81c" {
		t.Errorf("CertificateSlug = %q, want the issued license", application.CertificateSlug)
	}
	if !application.CertificateOutdated {
		t.Error("CertificateOutdated = false, want true after the rename")
	}
}

func TestGenerateLicenseForARecreatedSchoolReusesItsOldLicense(t *testing.T) {
	store := &certificateStore{
		application: listedApplication("Gorizont Modern School", "45414"),
		linked:      map[string]app.Certificate{},
		orphan:      &app.Certificate{ID: "cert-gorizont", Slug: "gorizont-school-sat-center-45414-1a2b3c4d", Institution: "Gorizont school", TestCenterCode: "45414"},
	}

	location := generateLicense(t, store)

	if len(store.created) != 0 {
		t.Fatalf("licenses created = %d, want 0: the deleted application's license should be reused", len(store.created))
	}
	if store.updatedID != "cert-gorizont" || store.updatedName != "Gorizont Modern School" {
		t.Errorf("update = (%q, %q), want the old license with the new name", store.updatedID, store.updatedName)
	}
	if !strings.Contains(location, "success=License updated") {
		t.Errorf("redirect = %q", location)
	}
}
