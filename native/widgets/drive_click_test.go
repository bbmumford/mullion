package widgets

import (
	"sync"
	"testing"
	"time"

	"github.com/bbmumford/mullion/native"
	"github.com/bbmumford/mullion/native/drive"
)

func TestDriveClickCheckbox(t *testing.T) {
	initFontsOnce.Do(native.InitFontSubsystem)
	native.ResetInputSession()
	native.GetHost().WindowSize = native.Vec2{600, 400}

	port, err := drive.FreePort()
	if err != nil {
		t.Fatal(err)
	}
	native.AcceptInputCommands(port)

	on := false
	scope := new(int)
	view := func() {
		native.ContainerWithKey(scope, native.Attrs(native.Pad(8)), func() {
			native.NextAccessName("ts")
			CheckBox(&on, "Show")
		})
	}

	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
				native.RunFrameFn(view)
				time.Sleep(8 * time.Millisecond)
			}
		}
	}()

	time.Sleep(40 * time.Millisecond) // a few produces so the tree exists
	_, clickErr := drive.ClickOne(port, "ts")
	close(stop)
	wg.Wait()
	if clickErr != nil {
		t.Fatal(clickErr)
	}
	if !on {
		t.Fatal("checkbox did not toggle")
	}
}
