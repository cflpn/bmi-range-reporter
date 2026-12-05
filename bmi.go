package main

import (
	"errors"
	"math"
)

// Category is the WHO weight classification derived from a BMI value.
type Category string

// The four WHO bands, ordered from lowest to highest BMI.
const (
	CategoryUnderweight Category = "underweight"
	CategoryNormal      Category = "normal"
	CategoryOverweight  Category = "overweight"
	CategoryObese       Category = "obese"
)

// ErrInvalidMeasurement is returned when a measurement is missing, partial
// or not strictly positive.
var ErrInvalidMeasurement = errors.New("measurement must be positive")

// Input holds the raw measurements supplied on the command line. The metric
// pair takes precedence whenever at least one metric field is non-zero.
type Input struct {
	Kilograms float64
	Centims   float64
	Pounds    float64
	Inches    float64
}

// BMI returns the body mass index for the given input, expressed in kg/m^2.
// It returns ErrInvalidMeasurement when the input pair is incomplete.
func BMI(in Input) (float64, error) {
	kg, cm, err := normalize(in)
	if err != nil {
		return 0, err
	}
	metres := cm / 100
	return kg / (metres * metres), nil
}

// normalize converts any accepted input pair into kilograms and centimetres.
func normalize(in Input) (float64, float64, error) {
	switch {
	case in.Kilograms != 0 || in.Centims != 0:
		if in.Kilograms <= 0 || in.Centims <= 0 {
			return 0, 0, ErrInvalidMeasurement
		}
		return in.Kilograms, in.Centims, nil
	case in.Pounds != 0 || in.Inches != 0:
		if in.Pounds <= 0 || in.Inches <= 0 {
			return 0, 0, ErrInvalidMeasurement
		}
		return in.Pounds * 0.45359237, in.Inches * 2.54, nil
	}
	return 0, 0, ErrInvalidMeasurement
}

// Classify maps a BMI value onto its WHO category. Boundaries belong to the
// higher band, so 25.0 is classified as overweight.
func Classify(bmi float64) Category {
	switch {
	case bmi < 18.5:
		return CategoryUnderweight
	case bmi < 25:
		return CategoryNormal
	case bmi < 30:
		return CategoryOverweight
	default:
		return CategoryObese
	}
}

// Round trims a BMI value to one decimal place for display.
func Round(bmi float64) float64 {
	return math.Round(bmi*10) / 10
}

// Report is the machine-readable summary emitted by the CLI.
type Report struct {
	BMI      float64  `json:"bmi"`
	Category Category `json:"category"`
	Unit     string   `json:"unit"`
}

// BuildReport validates the input and assembles a rounded report. The unit
// field records which measurement pair was actually used.
func BuildReport(in Input) (Report, error) {
	bmi, err := BMI(in)
	if err != nil {
		return Report{}, err
	}
	unit := "metric"
	if in.Kilograms == 0 && in.Pounds != 0 {
		unit = "imperial"
	}
	return Report{BMI: Round(bmi), Category: Classify(bmi), Unit: unit}, nil
}
