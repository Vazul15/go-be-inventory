package restserver

import "errors"

// ErrConfiguration identifies invalid construction or typed route wiring.
var ErrConfiguration = errors.New("restserver: invalid configuration")

// ErrLifecycle identifies a call forbidden after Entry has been admitted.
var ErrLifecycle = errors.New("restserver: operation not allowed after Entry admission")
