package washer_test

import (
	"testing"

	sc "github.com/paulvollmer/solidcraft-go"
	"github.com/paulvollmer/solidcraft-go-washer/washer"
	"github.com/paulvollmer/solidcraft-go/design"
)

func TestBuildGeneric(t *testing.T) {
	plain := washer.Spec{
		Description:     "test",
		InsideDiameter:  6.4,
		OutsideDiameter: 12,
		Thickness:       1.6,
		Chamfer:         0,
	}
	chamfered := plain
	chamfered.Description = "test chamfer"
	chamfered.Chamfer = 0.48

	t.Run("plain", func(t *testing.T) {
		part := washer.WasherGeneric(plain)

		err := design.Build(part, "./generic.sc")
		if err != nil {
			t.Errorf("failed to build WasherGeneric %v", err)
		}

		err = sc.Render(part, "./generic.png", &sc.RenderOptions{Width: 960, Height: 600})
		if err != nil {
			t.Errorf("failed to render WasherGeneric %v", err)
		}
	})

	t.Run("chamfered", func(t *testing.T) {
		part := washer.WasherGeneric(chamfered)

		err := design.Build(part, "./generic-chamfer.sc")
		if err != nil {
			t.Errorf("failed to build WasherGeneric %v", err)
		}

		err = sc.Render(part, "./generic-chamfer.png", &sc.RenderOptions{Width: 960, Height: 600})
		if err != nil {
			t.Errorf("failed to render WasherGeneric %v", err)
		}
	})
}
