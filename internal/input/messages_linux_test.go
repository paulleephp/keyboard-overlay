package input

import "testing"

func TestNoticesUseOnlyCharactersTheFontHas(t *testing.T) {
	assertDrawable(t, noPermissionProblem)
	assertDrawable(t, noKeyboardProblem)
}
