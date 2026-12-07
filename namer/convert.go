package namer

import "strings"

func convertToValidName(name string, keepDots bool) string {
	validName := strings.ReplaceAll(name, ":", "_")
	if !keepDots {
		validName = strings.ReplaceAll(validName, ".", "_")
	}
	validName = strings.Join(strings.Fields(validName), "_")
	return validName
}

func (n *RealNamer) dotsAllowed() bool {
	return n.keepDots != nil && n.keepDots()
}
