package command

import gloo "github.com/gloo-foo/framework"

// Option is one setting of [Comm].
type Option = gloo.Option[Settings]

// commSuppress1Flag suppresses column 1 (-1).
type commSuppress1Flag bool

const (
	CommSuppressColumn1   commSuppress1Flag = true
	CommNoSuppressColumn1 commSuppress1Flag = false
)

// commSuppress2Flag suppresses column 2 (-2).
type commSuppress2Flag bool

const (
	CommSuppressColumn2   commSuppress2Flag = true
	CommNoSuppressColumn2 commSuppress2Flag = false
)

// commSuppress3Flag suppresses column 3 (-3).
type commSuppress3Flag bool

const (
	CommSuppressColumn3   commSuppress3Flag = true
	CommNoSuppressColumn3 commSuppress3Flag = false
)

// Settings is what the options of one [Comm] call select.
type Settings struct {
	isColumn1Hidden commSuppress1Flag
	isColumn2Hidden commSuppress2Flag
	isColumn3Hidden commSuppress3Flag
}

// Configure returns the settings with v in effect.
func (v commSuppress1Flag) Configure(s Settings) Settings { s.isColumn1Hidden = v; return s }

// Configure returns the settings with v in effect.
func (v commSuppress2Flag) Configure(s Settings) Settings { s.isColumn2Hidden = v; return s }

// Configure returns the settings with v in effect.
func (v commSuppress3Flag) Configure(s Settings) Settings { s.isColumn3Hidden = v; return s }
