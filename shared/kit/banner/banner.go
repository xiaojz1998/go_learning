package banner

import "fmt"

func LessonHeader(title string) string {
	return fmt.Sprintf("== %s ==", title)
}
