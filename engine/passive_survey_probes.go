package engine

const SensorFuelDivisor int64 = 20

// ApproximateLog10 returns the floor(log10(n)) approximation defined by the
// rules (0..9 -> 0, 10..99 -> 1, 100..999 -> 2, ...).
func ApproximateLog10(n int64) int64 {
	if n < 10 {
		return 0
	}

	var approx int64
	for n >= 10 {
		n /= 10
		approx++
	}
	return approx
}

// SensorFuelRequired returns the whole fuel units required to operate a single
// sensor unit of the given tech level for a turn (ceil(TL / 20)).
func SensorFuelRequired(techLevel int64) int64 {
	if techLevel <= 0 {
		return 0
	}

	return (techLevel + SensorFuelDivisor - 1) / SensorFuelDivisor
}
