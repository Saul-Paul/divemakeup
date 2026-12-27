package classic

import (
	"math"
	"testing"

	"github.com/web-casa/divemakeup/internal/domain"
)

func testDownscaledLayout() domain.CompositionLayout {
	return domain.CompositionLayout{
		EncodedSize: domain.Size{Width: 1920, Height: 1080},
		Tiles: []domain.DisplayTransform{{
			DisplayID:          "DISPLAY3",
			Authorized:         true,
			IsPrimaryActive:    true,
			TileRect:           domain.Rect{X: 0, Y: 0, Width: 1920, Height: 1080},
			UnrotatedPanelSize: domain.Size{Width: 2560, Height: 1440},
			CropRect:           domain.Rect{X: 0, Y: 0, Width: 2560, Height: 1440},
			PhysicalBounds:     domain.Rect{X: 0, Y: 0, Width: 2560, Height: 1440},
			LogicalBounds:      domain.Rect{X: 0, Y: 0, Width: 2560, Height: 1440},
			ScaleFactor:        1,
			RotationDegrees:    0,
			OverlayOrigin:      domain.Point{X: 0, Y: 0},
		}},
	}
}

func TestMapModelActionToDesktopScalesDownscaledFrame(t *testing.T) {
	obs := domain.ObservationSnapshot{Layout: testDownscaledLayout()}

	click := domain.Action{
		Kind:        domain.ActionClick,
		TargetPoint: domain.Point{X: 107.25, Y: 337.5},
	}
	mapModelActionToDesktop(&click, obs)
	if math.Abs(click.TargetPoint.X-143) > 1e-6 || math.Abs(click.TargetPoint.Y-450) > 1e-6 {
		t.Fatalf("click mapped to (%v,%v), want (143,450)", click.TargetPoint.X, click.TargetPoint.Y)
	}

	drag := domain.Action{
		Kind:        domain.ActionDrag,
		TargetPoint: domain.Point{X: 100, Y: 100},
		EndPoint:    domain.Point{X: 500, Y: 500},
	}
	mapModelActionToDesktop(&drag, obs)
	if math.Abs(drag.TargetPoint.X-100*2560.0/1920.0) > 1e-6 || math.Abs(drag.TargetPoint.Y-100*1440.0/1080.0) > 1e-6 {
		t.Fatalf("drag start mapped to (%v,%v)", drag.TargetPoint.X, drag.TargetPoint.Y)
	}
	if math.Abs(drag.EndPoint.X-500*2560.0/1920.0) > 1e-6 || math.Abs(drag.EndPoint.Y-500*1440.0/1080.0) > 1e-6 {
		t.Fatalf("drag end mapped to (%v,%v)", drag.EndPoint.X, drag.EndPoint.Y)
	}
}

func TestMapModelActionToDesktopClampsEdgeEstimates(t *testing.T) {
	obs := domain.ObservationSnapshot{Layout: testDownscaledLayout()}
	click := domain.Action{
		Kind:        domain.ActionClick,
		TargetPoint: domain.Point{X: 1920, Y: 1080},
	}
	mapModelActionToDesktop(&click, obs)
	if click.TargetPoint.X <= 2559 || click.TargetPoint.X >= 2560 || click.TargetPoint.Y <= 1439 || click.TargetPoint.Y >= 1440 {
		t.Fatalf("edge point not clamped inside desktop bounds: (%v,%v)", click.TargetPoint.X, click.TargetPoint.Y)
	}
}

func TestMapModelActionToDesktopNoOps(t *testing.T) {
	// No layout: legacy fixtures pass coordinates through unchanged.
	noLayout := domain.Action{Kind: domain.ActionClick, TargetPoint: domain.Point{X: 10, Y: 20}}
	mapModelActionToDesktop(&noLayout, domain.ObservationSnapshot{})
	if noLayout.TargetPoint.X != 10 || noLayout.TargetPoint.Y != 20 {
		t.Fatalf("no-layout point changed to (%v,%v)", noLayout.TargetPoint.X, noLayout.TargetPoint.Y)
	}

	// Non-pointer actions are untouched even with a layout.
	obs := domain.ObservationSnapshot{Layout: testDownscaledLayout()}
	press := domain.Action{Kind: domain.ActionPress, Keys: []string{"return"}}
	mapModelActionToDesktop(&press, obs)
	if press.TargetPoint.X != 0 || press.TargetPoint.Y != 0 {
		t.Fatalf("press action point changed to (%v,%v)", press.TargetPoint.X, press.TargetPoint.Y)
	}

	// Coordinate-less scrolls are resolved by the broker and must stay untouched.
	scroll := domain.Action{Kind: domain.ActionScroll, CoordinateLess: true}
	mapModelActionToDesktop(&scroll, obs)
	if scroll.TargetPoint.X != 0 || scroll.TargetPoint.Y != 0 {
		t.Fatalf("coordinate-less scroll point changed to (%v,%v)", scroll.TargetPoint.X, scroll.TargetPoint.Y)
	}
}
