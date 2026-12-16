package app

import (
	"testing"
	"time"
)

func TestRoleCanAccess(t *testing.T) {
	tests := []struct {
		role Role
		area string
		want bool
	}{
		{RoleSuperAdmin, "applications", true},
		{RoleSuperAdmin, "crm", true},
		{RoleAdmin, "applications", true},
		{RoleAdmin, "crm", false},
		{RoleSales, "crm", true},
		{RoleSales, "applications", false},
	}
	for _, tt := range tests {
		if got := RoleCanAccess(tt.role, tt.area); got != tt.want {
			t.Fatalf("RoleCanAccess(%q, %q) = %v, want %v", tt.role, tt.area, got, tt.want)
		}
	}
}

func TestStageValidation(t *testing.T) {
	for _, stage := range SalesStages {
		if !ValidSalesStage(stage) {
			t.Fatalf("sales stage %q should be valid", stage)
		}
	}
	if ValidSalesStage("signed_contract") {
		t.Fatal("unexpected sales stage should be invalid")
	}
	for _, stage := range ApplicationStages {
		if !ValidApplicationStage(stage) {
			t.Fatalf("application stage %q should be valid", stage)
		}
	}
	if ValidApplicationStage("done") {
		t.Fatal("unexpected application stage should be invalid")
	}
}

func TestChecklistComplete(t *testing.T) {
	status := map[string]bool{}
	if ChecklistComplete(status) {
		t.Fatal("empty checklist should not be complete")
	}
	for _, item := range ChecklistItems {
		status[item.Key] = true
	}
	if !ChecklistComplete(status) {
		t.Fatal("all checklist items marked true should be complete")
	}
	status[ChecklistItems[0].Key] = false
	if ChecklistComplete(status) {
		t.Fatal("missing one checklist item should be incomplete")
	}
}

func TestValidateProfitSharing(t *testing.T) {
	if err := ValidateProfitSharing(""); err != nil {
		t.Fatalf("empty profit sharing should be accepted: %v", err)
	}
	if err := ValidateProfitSharing("50-50"); err != nil {
		t.Fatalf("known profit sharing should be accepted: %v", err)
	}
	if err := ValidateProfitSharing("90-10"); err == nil {
		t.Fatal("unknown profit sharing should fail")
	}
}

func TestCertificateInputForApplication(t *testing.T) {
	issuedAt := time.Date(2026, 6, 2, 12, 0, 0, 0, time.UTC)
	input := CertificateInputForApplication(TestCenterApplication{
		ID:              "8f3bd10a-1111-2222-3333-444444444444",
		InstitutionName: "Oriental University in Tashkent",
		CEEBCode:        "43425",
	}, issuedAt)
	if input.Slug != "oriental-university-in-tashkent-sat-center-43425-8f3bd10a" {
		t.Fatalf("Slug = %q", input.Slug)
	}
	if input.VerificationID != "EL-SAT-43425-2026" {
		t.Fatalf("VerificationID = %q", input.VerificationID)
	}
	if input.IssueDate != "02/06/2026" {
		t.Fatalf("IssueDate = %q", input.IssueDate)
	}
	if input.CountryRegion != "Uzbekistan" {
		t.Fatalf("CountryRegion = %q", input.CountryRegion)
	}
	if got := TestCenterCodeFromVerificationID(input.VerificationID); got != "43425" {
		t.Fatalf("TestCenterCodeFromVerificationID = %q", got)
	}
}

func TestCertificateInputForApplicationLinksTheApplication(t *testing.T) {
	input := CertificateInputForApplication(TestCenterApplication{
		ID:              "8f3bd10a-1111-2222-3333-444444444444",
		InstitutionName: "Oriental University in Tashkent",
		CEEBCode:        " 43425 ",
	}, time.Date(2026, 6, 2, 12, 0, 0, 0, time.UTC))
	if input.ApplicationID != "8f3bd10a-1111-2222-3333-444444444444" {
		t.Fatalf("ApplicationID = %q", input.ApplicationID)
	}
	if input.TestCenterCode != "43425" {
		t.Fatalf("TestCenterCode = %q", input.TestCenterCode)
	}
}

func TestCertificateSlugKeepsOnlySafeCharactersOfTheCode(t *testing.T) {
	input := CertificateInputForApplication(TestCenterApplication{
		ID:              "0f7197c3-1111-2222-3333-444444444444",
		InstitutionName: "Slash School",
		CEEBCode:        "77777 / 88888",
	}, time.Date(2026, 6, 2, 12, 0, 0, 0, time.UTC))
	if input.Slug != "slash-school-sat-center-77777-88888-0f7197c3" {
		t.Fatalf("Slug = %q", input.Slug)
	}
}

func TestCertificateOutdated(t *testing.T) {
	certificate := Certificate{Institution: "Sunrise School", TestCenterCode: "12345"}
	tests := []struct {
		name        string
		institution string
		code        string
		want        bool
	}{
		{"same details", "Sunrise School", "12345", false},
		{"same details with spaces", " Sunrise School ", "12345 ", false},
		{"school renamed", "Sunrise International School", "12345", true},
		{"code corrected", "Sunrise School", "12346", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			application := TestCenterApplication{InstitutionName: tt.institution, CEEBCode: tt.code}
			if got := CertificateOutdated(application, certificate); got != tt.want {
				t.Fatalf("CertificateOutdated = %v, want %v", got, tt.want)
			}
		})
	}
}
