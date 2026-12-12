package routing

import "math"

func latLng(pair [2]float64) point {
	return point{pair[0], pair[1]}
}

// Local projection for short route segments around the reference point.
func offset(p, from point) (x, y float64) {
	return (p.Lng - from.Lng) * 111320 * math.Cos(from.Lat*math.Pi/180), (p.Lat - from.Lat) * 111320
}

func meters(a, b point) float64 {
	x, y := offset(a, b)
	return math.Hypot(x, y)
}

func length(line [][2]float64) float64 {
	var total float64
	for i := 1; i < len(line); i++ {
		total += meters(latLng(line[i]), latLng(line[i-1]))
	}
	return total
}

func distanceToLine(p point, line [][2]float64) float64 {
	nearest := math.Inf(1)
	for i := 1; i < len(line); i++ {
		ax, ay := offset(latLng(line[i-1]), p)
		bx, by := offset(latLng(line[i]), p)
		dx, dy := bx-ax, by-ay
		t := 0.0
		if square := dx*dx + dy*dy; square > 0 {
			t = max(0, min(1, -(ax*dx+ay*dy)/square))
		}
		nearest = min(nearest, math.Hypot(ax+t*dx, ay+t*dy))
	}
	return nearest
}

func checkClosures(candidate *route, closed []point) bool {
	for _, closure := range closed {
		distance := distanceToLine(closure, candidate.Line)
		if distance <= 40 {
			return false
		}
		if distance <= 250 {
			candidate.Nearby++
		}
	}
	return true
}
