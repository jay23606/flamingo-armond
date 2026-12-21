package repository

import "strings"

var likeEscaper = strings.NewReplacer(
	`\`, `\\`,
	`_`, `\_`,
	`%`, `\%`,
)

func escapeLikePattern(s string) string {
	return likeEscaper.Replace(s)
}
