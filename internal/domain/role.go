package domain

// Role is what the selected people did on a ticket: build it, or review the
// work of the developer it belongs to. The zero value is development, so a
// board-wide report needs no classification.
type Role int

const (
	RoleDevelopment Role = iota
	RoleReview
)

// Roles lists every role in reading order: own work first.
var Roles = []Role{RoleDevelopment, RoleReview}

// Selection is the set of Jira accountIds a report is about. Empty means the
// whole board: nobody's tickets are someone else's.
type Selection struct {
	accountIDs map[string]bool
}

func NewSelection(accountIDs []string) Selection {
	set := make(map[string]bool, len(accountIDs))
	for _, id := range accountIDs {
		set[id] = true
	}
	return Selection{accountIDs: set}
}

func (s Selection) IsEmpty() bool {
	return len(s.accountIDs) == 0
}

func (s Selection) Includes(accountID string) bool {
	return s.accountIDs[accountID]
}
