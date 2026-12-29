module inkgo

go 1.26.0

require remarkablepro-common v0.0.0

require (
	golang.org/x/image v0.43.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)

// The shared code is a sibling clone, so a build needs both side by side
// (REQUIREMENTS.md C-5).
replace remarkablepro-common => ../reMarkablePro-common
