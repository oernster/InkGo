package look

import "remarkablepro-common/ui/screens"

// Credits are what About says of where things are from. A build without an engine program says so there (FR-084).
func Credits(engine bool) []screens.Credit {
	program := screens.Credit{Project: "Computer player: GNU Go 3.8", Terms: "GPL-3.0-or-later"}
	if !engine {
		program = screens.Credit{Project: "Computer player: GNU Go 3.8", Terms: "Not in this copy"}
	}
	return []screens.Credit{
		{Project: "Pictures of the board and the stones", Terms: "Drawn for InkGo"},
		{Project: "Rules: John Tromp, Bill Taylor", Terms: "In InkGo's own words"},
		program,
	}
}
