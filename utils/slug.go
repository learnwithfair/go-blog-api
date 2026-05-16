package utils

import (
	"fmt"

	"github.com/gosimple/slug"
)

func GenerateSlug(title string) string {
	return slug.Make(title)
}

func GenerateUniqueSlug(title string, count int) string {
	base := slug.Make(title)
	if count == 0 {
		return base
	}
	return fmt.Sprintf("%s-%d", base, count)
}
