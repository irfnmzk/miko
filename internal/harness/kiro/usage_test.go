package kiro

import "testing"

func TestUsageIsReadFromKirosUsageCommand(t *testing.T) {
	output := "Estimated Usage | resets on 2027-01-01 | KIRO PRO+\nCredits (1,281.14 of 2,000 covered in plan), 64.1%\nOverages: Disabled\nYour plan is managed by your organization's administrator.\n"

	usage, err := parseUsage(output)

	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if usage.Plan != "KIRO PRO+" || usage.ResetsOn != "2027-01-01" || usage.Used != 1281.14 || usage.Included != 2000 || usage.Percent != 64.1 {
		t.Fatalf("unexpected usage %+v", usage)
	}
	if len(usage.Details) != 2 || usage.Details[0] != "Overages: Disabled" {
		t.Fatalf("expected the other lines kept as details, got %q", usage.Details)
	}
}

func TestUsageWithoutACreditsLineIsAnError(t *testing.T) {
	if _, err := parseUsage("You are not logged in.\n"); err == nil {
		t.Fatal("expected an error")
	}
}
