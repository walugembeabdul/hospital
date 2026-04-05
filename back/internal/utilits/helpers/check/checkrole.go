package check

func HasPermission(role string, allowed map[string]bool) bool {
	_, ok := allowed[role]
	return ok
}
