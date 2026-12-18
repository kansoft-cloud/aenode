package websocket

import (
	"strings"

	"github.com/kansoft-cloud/aenode/internal/modules/user"
)

func CanSubscribeTopic(u *user.User, topic string) bool {
	if u == nil || u.Role == nil {
		return false
	}
	perms := u.Role.Permissions
	if perms == nil {
		return false
	}

	// 1. Wildcard admin check
	if perms["*"] == "*" || perms["*"] == "manage" {
		return true
	}

	// 2. Resource check from topic prefix (e.g. "controller.status" -> "controller")
	parts := strings.Split(topic, ".")
	resource := parts[0]

	if resource == "iopoint" {
		return hasTopicReadAccess(perms["iopoint"]) ||
			hasTopicReadAccess(perms["controller"]) ||
			hasTopicReadAccess(perms["device"])
	}

	return hasTopicReadAccess(perms[resource])
}

func hasTopicReadAccess(val string) bool {
	return val == "*" || val == "manage" || val == "operate" || val == "read"
}
