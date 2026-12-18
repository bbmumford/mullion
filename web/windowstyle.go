package web

// windowStyle is what Options asks of the window itself, read once when the
// window is built.
type windowStyle struct {
	undecorated, overlay, quiet, centered bool
}

func styleOf(o Options) windowStyle {
	return windowStyle{undecorated: o.Undecorated, overlay: o.Overlay, quiet: o.Quiet, centered: o.Centered}
}
