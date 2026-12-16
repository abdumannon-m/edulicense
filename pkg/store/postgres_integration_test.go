package store

import (
	"context"
	"database/sql"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"edu-license/pkg/app"
	"edu-license/pkg/auth"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func TestPostgresIntegration(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set TEST_DATABASE_URL to run Postgres integration tests")
	}
	ctx := context.Background()
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
	if err := goose.Up(db, "../../migrations"); err != nil {
		t.Fatal(err)
	}

	st, err := Open(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	suffix := time.Now().UnixNano()
	hash, err := auth.HashPassword("integration-password")
	if err != nil {
		t.Fatal(err)
	}
	user, err := st.CreateUser(ctx, auth.CreateUserInput{
		Name:         "Integration Super Admin",
		Email:        "integration-super-admin-" + strconv.FormatInt(suffix, 10) + "@example.test",
		PasswordHash: hash,
		Role:         app.RoleSuperAdmin,
		Active:       true,
	})
	if err != nil {
		t.Fatal(err)
	}

	deal, err := st.CreateDeal(ctx, app.DealInput{
		SchoolName:       "Integration School",
		Capacity:         240,
		Stage:            "new_lead",
		NegotiationPrice: "12000",
		Currency:         "USD",
		ProfitSharing:    "50-50",
	}, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	deal, err = st.UpdateDealStage(ctx, deal.ID, "won", user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if deal.ConvertedApplicationID == "" {
		t.Fatal("won deal should create a linked application")
	}

	reminder, err := st.CreateReminder(ctx, app.ReminderInput{
		EntityType: "application",
		EntityID:   deal.ConvertedApplicationID,
		Title:      "Integration due reminder",
		DueAt:      time.Now().Add(-time.Hour),
	}, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	due, err := st.ListDueReminders(ctx, time.Now(), 10)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, item := range due {
		if item.ID == reminder.ID {
			found = true
		}
	}
	if !found {
		t.Fatal("created overdue reminder should be returned")
	}
	if err := st.MarkReminderSent(ctx, reminder.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	due, err = st.ListDueReminders(ctx, time.Now(), 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range due {
		if item.ID == reminder.ID {
			t.Fatal("sent reminder should not be returned again")
		}
	}
}

func TestCertificateLinkIntegration(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set TEST_DATABASE_URL to run Postgres integration tests")
	}
	ctx := context.Background()
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
	if err := goose.Up(db, "../../migrations"); err != nil {
		t.Fatal(err)
	}
	st, err := Open(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	suffix := strconv.FormatInt(time.Now().UnixNano(), 10)
	code := suffix[len(suffix)-6:]
	hash, err := auth.HashPassword("integration-password")
	if err != nil {
		t.Fatal(err)
	}
	user, err := st.CreateUser(ctx, auth.CreateUserInput{Name: "Certificate Admin", Email: "certificate-admin-" + suffix + "@example.test", PasswordHash: hash, Role: app.RoleSuperAdmin, Active: true})
	if err != nil {
		t.Fatal(err)
	}
	newApplication := func(name, ceeb string) app.TestCenterApplication {
		t.Helper()
		application, err := st.CreateApplication(ctx, app.ApplicationInput{InstitutionName: name, InstitutionType: "school", PaymentOption: "fixed_amount", PaymentCurrency: "USD", CEEBCode: ceeb, Stage: "in_test_center_list", ChecklistStatus: map[string]bool{}}, user.ID)
		if err != nil {
			t.Fatal(err)
		}
		return application
	}
	issuedAt := time.Date(2026, 6, 2, 12, 0, 0, 0, time.UTC)

	application := newApplication("Link School "+suffix, code)
	created, err := st.CreateCertificate(ctx, app.CertificateInputForApplication(application, issuedAt))
	if err != nil {
		t.Fatal(err)
	}
	if created.ApplicationID != application.ID || created.TestCenterCode != code {
		t.Fatalf("created = (app %q, code %q), want (app %q, code %q)", created.ApplicationID, created.TestCenterCode, application.ID, code)
	}

	// A rename must not lose the license.
	renamed := app.ApplicationInput{InstitutionName: "Link International School " + suffix, InstitutionType: "school", PaymentOption: "fixed_amount", PaymentCurrency: "USD", CEEBCode: code, Stage: "in_test_center_list", ChecklistStatus: map[string]bool{}}
	if _, err := st.UpdateApplication(ctx, application.ID, renamed, user.ID); err != nil {
		t.Fatal(err)
	}
	found, err := st.CertificateByApplicationID(ctx, application.ID)
	if err != nil {
		t.Fatalf("license lost after rename: %v", err)
	}
	if found.ID != created.ID {
		t.Fatalf("found license %q, want %q", found.ID, created.ID)
	}
	byIDs, err := st.CertificatesByApplicationIDs(ctx, []string{application.ID})
	if err != nil {
		t.Fatal(err)
	}
	if byIDs[application.ID].ID != created.ID {
		t.Fatalf("list lookup = %q, want %q", byIDs[application.ID].ID, created.ID)
	}

	// Correcting the name and code changes the page, not its address or number.
	correctedCode := code[:5] + "x"
	updated, err := st.UpdateCertificateDetails(ctx, created.ID, renamed.InstitutionName, correctedCode)
	if err != nil {
		t.Fatal(err)
	}
	page, err := st.CertificateBySlug(ctx, created.Slug)
	if err != nil {
		t.Fatalf("old address stopped working: %v", err)
	}
	if page.Institution != renamed.InstitutionName || page.TestCenterCode != correctedCode {
		t.Fatalf("page shows (%q, %q), want (%q, %q)", page.Institution, page.TestCenterCode, renamed.InstitutionName, correctedCode)
	}
	if updated.Slug != created.Slug || page.VerificationID != created.VerificationID {
		t.Fatalf("address or number changed: slug %q -> %q, id %q -> %q", created.Slug, updated.Slug, created.VerificationID, page.VerificationID)
	}

	// A second school with the same code gets a plain message, not a database error.
	other := newApplication("Other School "+suffix, code)
	_, err = st.CreateCertificate(ctx, app.CertificateInputForApplication(other, issuedAt))
	if err == nil {
		t.Fatal("second license with the same code and year was accepted")
	}
	if strings.Contains(err.Error(), "SQLSTATE") || !strings.Contains(err.Error(), code) {
		t.Fatalf("error = %q, want a plain message naming the code", err)
	}

	// An old license saved before the link existed is adopted, not duplicated.
	legacyApplication := newApplication("Legacy School "+suffix, code[:5]+"y")
	legacyInput := app.CertificateInputForApplication(legacyApplication, issuedAt)
	if _, err := db.ExecContext(ctx, `
		INSERT INTO certificates (slug, institution, designation, sat_administration_date, college_board_screenshot, verification_id, issue_date)
		VALUES ($1, $2, $3, $4, '', $5, $6)
	`, legacyInput.Slug, legacyInput.Institution, legacyInput.Designation, legacyInput.SATAdministrationDate, legacyInput.VerificationID, legacyInput.IssueDate); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CertificateByApplicationID(ctx, legacyApplication.ID); !IsNotFound(err) {
		t.Fatalf("legacy license should start unlinked, got %v", err)
	}
	adopted, err := st.AdoptLegacyCertificate(ctx, legacyApplication.ID)
	if err != nil {
		t.Fatal(err)
	}
	if adopted.Slug != legacyInput.Slug || adopted.ApplicationID != legacyApplication.ID {
		t.Fatalf("adopted = (%q, %q), want (%q, %q)", adopted.Slug, adopted.ApplicationID, legacyInput.Slug, legacyApplication.ID)
	}
	if adopted.TestCenterCode != code[:5]+"y" {
		t.Fatalf("adopted code = %q, want it read from the old number", adopted.TestCenterCode)
	}

	// Deleting the application keeps the public page.
	if err := st.DeleteApplication(ctx, legacyApplication.ID, user.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CertificateBySlug(ctx, legacyInput.Slug); err != nil {
		t.Fatalf("public page gone after the application was deleted: %v", err)
	}

	// The school entered again with the same code gets that certificate back
	// instead of a clash with "another school".
	recreated := newApplication("Legacy School Again "+suffix, code[:5]+"y")
	if _, err := st.AdoptLegacyCertificate(ctx, recreated.ID); !IsNotFound(err) {
		t.Fatalf("the address match should not reach the deleted school's certificate, got %v", err)
	}
	reused, err := st.AdoptOrphanedCertificate(ctx, recreated.ID, code[:5]+"y")
	if err != nil {
		t.Fatalf("deleted school's certificate not reused: %v", err)
	}
	if reused.Slug != legacyInput.Slug || reused.ApplicationID != recreated.ID {
		t.Fatalf("reused = (%q, %q), want (%q, %q)", reused.Slug, reused.ApplicationID, legacyInput.Slug, recreated.ID)
	}

	// An unlinked certificate whose school still exists is never handed to
	// another school with the same code.
	keeper := newApplication("Keeper School "+suffix, code[:5]+"z")
	keeperInput := app.CertificateInputForApplication(keeper, issuedAt)
	if _, err := db.ExecContext(ctx, `
		INSERT INTO certificates (slug, institution, designation, sat_administration_date, college_board_screenshot, verification_id, issue_date)
		VALUES ($1, $2, $3, $4, '', $5, $6)
	`, keeperInput.Slug, keeperInput.Institution, keeperInput.Designation, keeperInput.SATAdministrationDate, keeperInput.VerificationID, keeperInput.IssueDate); err != nil {
		t.Fatal(err)
	}
	lookalike := newApplication("Lookalike School "+suffix, code[:5]+"z")
	if _, err := st.AdoptOrphanedCertificate(ctx, lookalike.ID, code[:5]+"z"); !IsNotFound(err) {
		t.Fatalf("another school's certificate was handed over: %v", err)
	}
}
