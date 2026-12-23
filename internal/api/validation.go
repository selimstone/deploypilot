package api

import "regexp"

var uuidRoutePattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func validUUID(value string) bool {
 return uuidRoutePattern.MatchString(value)
}
