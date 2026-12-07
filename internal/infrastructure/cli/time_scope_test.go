package cli_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/LucasLaurens/todo-activity-report/internal/domain"
	"github.com/LucasLaurens/todo-activity-report/internal/infrastructure/cli"
	"github.com/LucasLaurens/todo-activity-report/internal/testsupport"
)

// Time logged on someone else's ticket is review: the overview says how the
// day splits between the selection's own tickets and the ones they reviewed.
func TestRenderSplitsTheLoggedTimeBetweenDevelopmentAndReview(t *testing.T) {
	t.Parallel()
	// Arrange
	report := buildReport(t,
		testsupport.NewTask().WithKey("HT-1").WithTimeSpentHours(3).Build(),
		testsupport.NewTask().WithKey("HT-2").WithAssignee("Grace Hopper").WithTimeSpentHours(1).WithRole(domain.RoleReview).Build(),
	)
	var buffer bytes.Buffer

	// Act
	err := cli.NewRenderer(&buffer, cli.RenderOptions{}, fr()).Render(report)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := buffer.String()
	for _, expected := range []string{"dont développement", "dont revue", "Revue, sur les tickets d'autres devs", "ticket de Grace Hopper"} {
		if !strings.Contains(output, expected) {
			t.Fatalf("expected %q in output, got:\n%s", expected, output)
		}
	}
	if strings.Contains(output, "en tant qu'assigné") {
		t.Fatalf("expected the assignee-only caveat gone, got:\n%s", output)
	}
	if strings.Index(output, "HT-1  ·") > strings.Index(output, "HT-2  ·") {
		t.Fatalf("expected own work before review in the ticket list, got:\n%s", output)
	}
}

func TestRenderKeepsThePlainLabelForTheWholeBoard(t *testing.T) {
	t.Parallel()
	// Arrange — no --user: every assignee of the board, so nothing is scoped out.
	report := buildReport(t, testsupport.NewTask().WithTimeSpentHours(2).Build())
	report.Assignees = nil
	var buffer bytes.Buffer

	// Act
	err := cli.NewRenderer(&buffer, cli.RenderOptions{}, fr()).Render(report)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	output := buffer.String()
	if strings.Contains(output, "en tant qu'assigné") || strings.Contains(output, "quelqu'un d'autre") {
		t.Fatalf("expected no assignee caveat for a board-wide report, got:\n%s", output)
	}
	if !strings.Contains(output, "Temps loggé") {
		t.Fatalf("expected the plain label, got:\n%s", output)
	}
}
