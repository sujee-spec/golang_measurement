package measurement

import (
	"errors"
	"math"
)

type Adder interface {
	Add(a Adder) (Adder, error)
}

type TemperatureUnit struct {
	name                 string
	baseConversionFactor float64
	baseAdditionFactor   float64
}

type DistanceUnit struct {
	name                 string
	baseConversionFactor float64
}

type WeightUnit struct {
	name                 string
	baseConversionFactor float64
}

var (
	Celsius    = TemperatureUnit{name: "celsius", baseConversionFactor: 1, baseAdditionFactor: 0}
	Kelvin     = TemperatureUnit{name: "kelvin", baseConversionFactor: 1, baseAdditionFactor: -273.15}
	Fahrenheit = TemperatureUnit{name: "fahrenheit", baseConversionFactor: math.Round(float64(5.0 / 9.0)), baseAdditionFactor: math.Round(-32 * (math.Round(float64(5.0 / 9.0))))}
	Meter      = DistanceUnit{name: "meter", baseConversionFactor: 1}
	Kilometer  = DistanceUnit{name: "kilometer", baseConversionFactor: 1000}
	Centimeter = DistanceUnit{name: "centimeter", baseConversionFactor: 0.01}
	Gram       = WeightUnit{name: "gram", baseConversionFactor: 1}
	Kilogram   = WeightUnit{name: "kilogram", baseConversionFactor: 1000}
	Milligram  = WeightUnit{name: "milligram", baseConversionFactor: 0.001}
)

type Temperature struct {
	value float64
	Unit  TemperatureUnit
}

type Distance struct {
	value float64
	unit  DistanceUnit
}

type Weight struct {
	value float64
	unit  WeightUnit
}

func (u *TemperatureUnit) toCelsius(value float64) float64 {
	return value*u.baseConversionFactor + u.baseAdditionFactor
}
func NewTemperature(value float64, unit TemperatureUnit) (*Temperature, error) {
	celsiusValue := unit.toCelsius(value)
	if celsiusValue < (-273.15) {
		return nil, errors.New("temperarture cannot be creted with this value")
	}
	return &Temperature{value: value, Unit: unit}, nil

}

func NewDistance(value float64, unit DistanceUnit) (*Distance, error) { //creating new Distance struct
	if value < 0 {
		return nil, errors.New("distance cannot be negative")
	}
	if unit == Meter || unit == Kilometer || unit == Centimeter {
		return &Distance{value: value, unit: unit}, nil
	}
	return nil, errors.New("invalid unit")
}

func NewWeight(value float64, unit WeightUnit) (*Weight, error) { //creating new Weight struct
	if value < 0 {
		return nil, errors.New("distance cannot be negative")
	}
	if unit == Gram || unit == Kilogram || unit == Milligram {
		return &Weight{value: value, unit: unit}, nil
	}
	return nil, errors.New("invalid unit")
}

func (t1 *Temperature) equals(t2 *Temperature) bool {
	return (t1.inBase()).value == (t2.inBase()).value
}

func (d1 *Distance) equals(d2 *Distance) bool { //Checking equality between the distances
	return (d1.value * d1.unit.baseConversionFactor) == (d2.value * d2.unit.baseConversionFactor)
}
func (w1 *Weight) equals(w2 *Weight) bool { //Checking equality between the wegihts
	return (w1.value * w1.unit.baseConversionFactor) == (w2.value * w2.unit.baseConversionFactor)
}

func (t *Temperature) inBase() *Temperature {
	return &Temperature{value: (t.value * t.Unit.baseConversionFactor) + t.Unit.baseAdditionFactor}
}

func (t1 *Temperature) Add(t2 *Temperature) error {
	return errors.New("Add can't performed on temperature")
}

func (d *DistanceUnit) inMeter(value float64) float64 {
	return value * d.baseConversionFactor
}

func (d1 *Distance) Add(m Adder) (Adder, error) {
	m1 := d1.unit.inMeter(d1.value)
	d2, ok := m.(*Distance)
	if ok {
		m2 := d2.unit.inMeter(d2.value)
		baseResult := m1 + m2
		resultInSelfUnit := baseResult / d1.unit.baseConversionFactor
		return &Distance{value: resultInSelfUnit, unit: d1.unit}, nil
	}
	return nil, errors.New("want adder of type *Distance")

}

func (w1 *Weight) Add(m Adder) (Adder, error) {
	w2, ok := m.(*Weight)
	d1 := w1.value * w1.unit.baseConversionFactor
	if ok {
		d2 := w2.value * w2.unit.baseConversionFactor
		baseResult := d1 + d2
		resultInSelfUnit := baseResult / w1.unit.baseConversionFactor
		return &Weight{value: resultInSelfUnit, unit: w1.unit}, nil
	}
	return nil, errors.New("want adder of type *Weight")
}
