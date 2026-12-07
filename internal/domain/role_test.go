package domain_test

import (
	"testing"

	"github.com/LucasLaurens/todo-activity-report/internal/domain"
	"github.com/LucasLaurens/todo-activity-report/internal/testsupport"
)

func TestClassifyForReadsTheTicketOwner(t *testing.T) {
	t.Parallel()
	const selected, colleague = "712020:selected", "712020:colleague"
	cases := []struct {
		name      string
		assignee  string
		selection []string
		expected  domain.Role
	}{
		{"assigned to the selection", selected, []string{selected}, domain.RoleDevelopment},
		{"assigned to another dev", colleague, []string{selected}, domain.RoleReview},
		{"unassigned", "", []string{selected}, domain.RoleDevelopment},
		{"whole board, nobody selected", colleague, nil, domain.RoleDevelopment},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			task := testsupport.NewTask().WithAssigneeAccountID(tc.assignee).Build()

			// Act
			role := task.ClassifyFor(domain.NewSelection(tc.selection))

			// Assert
			if role != tc.expected {
				t.Fatalf("expected %v, got %v", tc.expected, role)
			}
		})
	}
}
