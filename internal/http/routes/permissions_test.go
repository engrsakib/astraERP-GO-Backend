package routes

import (
	"strings"
	"testing"

	"github.com/engrsakib/erp-system/internal/constants"
)

func TestUpdateRoutePermissionsUseUpdateSuffix(t *testing.T) {
	updateSlugs := []constants.PermissionSlug{
		constants.FaqUpdate,
		constants.GroupUpdate,
		constants.GroupTypeUpdate,
		constants.MemberUpdate,
		constants.GeofenceUpdate,
		constants.GeofencePointUpdate,
	}

	for _, slug := range updateSlugs {
		s := string(slug)
		if strings.HasSuffix(s, ".edit") {
			t.Fatalf("permission slug %q still uses deprecated .edit suffix", s)
		}
		if !strings.HasSuffix(s, ".update") {
			t.Fatalf("permission slug %q must end with .update", s)
		}
	}
}

func TestUserUpdateRouteUsesMatchingConstant(t *testing.T) {
	if string(constants.UserUpdate) != "user.update" {
		t.Fatalf("unexpected user update slug: %s", constants.UserUpdate)
	}
}
