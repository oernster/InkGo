// Package kept is where the app keeps its games, its players, its notes and what it remembers between runs.
package kept

import (
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/infrastructure/gamefiles"

	"inkgo/internal/application"
)

// formats are the versions of the app's files.
var formats = gamefiles.Formats{State: 1, Games: 1}

// In is all of it in a folder, with the clock, the chance and the log the app is to use.
func In(folder string, now func() time.Time, seed func() uint64, log logging.Logger) (gamedesk.Deps[application.Set], application.Keeper) {
	return gamefiles.Kept[application.Set, application.State](folder, formats, application.Check, now, seed, log)
}
