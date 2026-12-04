package camera

import "errors"

var (
	errNilDest     = errors.New("camera: Dest is nil")
	errUnsupported = errors.New("camera: take-photo not implemented on this platform")
)
