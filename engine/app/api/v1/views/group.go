package views

import (
	"sort"

	"github.com/z46-dev/tallyscore/engine/config"
)

type Group struct {
	ID          string                      `json:"id"`
	Name        string                      `json:"name"`
	Description string                      `json:"description"`
	Schedule    *config.GroupScheduleConfig `json:"schedule,omitempty"`
	Groups      []Group                     `json:"groups"`
	Checks      []Check                     `json:"checks"`
}

// GroupView builds a public recursive group view with path-based group and check IDs.
func GroupView(group *config.GroupConfig, id string) (view Group) {
	view = Group{
		ID:          id,
		Name:        group.Name,
		Description: group.Description,
		Schedule:    group.Schedule,
		Groups:      make([]Group, 0, len(group.Groups)),
		Checks:      make([]Check, 0, len(group.Checks)),
	}

	var checkIDs []string
	for checkID := range group.Checks {
		checkIDs = append(checkIDs, checkID)
	}

	sort.Strings(checkIDs)
	for _, checkID := range checkIDs {
		view.Checks = append(view.Checks, CheckView(group.Checks[checkID], id+"/"+checkID))
	}

	var groupIDs []string
	for groupID := range group.Groups {
		groupIDs = append(groupIDs, groupID)
	}

	sort.Strings(groupIDs)
	for _, groupID := range groupIDs {
		view.Groups = append(view.Groups, GroupView(group.Groups[groupID], id+"/"+groupID))
	}

	return
}
