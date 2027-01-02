package senses

import "math"

const (
	atanTanPi8  = 0.41421356237309503
	atanTanPi12 = 0.26794919243112271
	atanSqrt3   = 1.7320508075688772
)

func atanUnit(value float64) float64 {
	offset := 0.0
	if value > atanTanPi8 {
		value = (value - 1) / (value + 1)
		offset = math.Pi / 4
	}
	if value > atanTanPi12 {
		value = (atanSqrt3*value - 1) / (atanSqrt3 + value)
		offset += math.Pi / 6
	} else if value < -atanTanPi12 {
		value = (atanSqrt3*value + 1) / (atanSqrt3 - value)
		offset -= math.Pi / 6
	}
	return offset + atanReduced(value)
}

func atanReduced(value float64) float64 {
	square := value * value
	return value * (0.9999999984358041 + square*(-0.33333289452139403+square*(0.199965408230611+square*(-0.14173614876933438+square*0.09493302046696743))))
}

func bearingDegrees(left, forward float64) float64 {
	absoluteLeft := math.Abs(left)
	absoluteForward := math.Abs(forward)
	angle := 0.0
	if absoluteForward >= absoluteLeft {
		if absoluteForward != 0 {
			angle = atanUnit(absoluteLeft / absoluteForward)
		}
	} else {
		angle = math.Pi/2 - atanUnit(absoluteForward/absoluteLeft)
	}
	if forward < 0 {
		angle = math.Pi - angle
	}
	if left < 0 {
		angle = -angle
	}
	return angle * 180 / math.Pi
}
