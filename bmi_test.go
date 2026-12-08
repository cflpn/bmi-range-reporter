package main

import (
	"bytes"
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func closeEnough(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestBMIMetric(t *testing.T) {
	got, err := BMI(Input{Kilograms: 70, Centims: 175})
	if err != nil {
		t.Fatalf("BMI returned error: %v", err)
	}
	if !closeEnough(got, 22.857142857142858) {
		t.Fatalf("BMI = %v, want about 22.857", got)
	}
}

func TestBMIImperial(t *testing.T) {
	got, err := BMI(Input{Pounds: 154, Inches: 69})
	if err != nil {
		t.Fatalf("BMI returned error: %v", err)
	}
	if got < 22.7 || got > 22.8 {
		t.Fatalf("BMI = %v, want about 22.74", got)
	}
}

func TestBMIRejectsBadInput(t *testing.T) {
	cases := []Input{
		{},
		{Kilograms: 70},
		{Centims: 175},
		{Kilograms: -1, Centims: 175},
		{Pounds: 154},
		{Inches: 69},
		{Pounds: 154, Inches: -69},
	}
	for _, in := range cases {
		if _, err := BMI(in); err == nil {
			t.Fatalf("BMI(%+v) accepted invalid input", in)
		}
	}
}

func TestClassify(t *testing.T) {
	cases := []struct {
		bmi  float64
		want Category
	}{
		{17.0, CategoryUnderweight},
		{18.5, CategoryNormal},
		{24.9, CategoryNormal},
		{25.0, CategoryOverweight},
		{29.9, CategoryOverweight},
		{30.0, CategoryObese},
	}
	for _, tc := range cases {
		if got := Classify(tc.bmi); got != tc.want {
			t.Fatalf("Classify(%v) = %q, want %q", tc.bmi, got, tc.want)
		}
	}
}

func TestBuildReportUnit(t *testing.T) {
	metric, err := BuildReport(Input{Kilograms: 70, Centims: 175})
	if err != nil {
		t.Fatalf("metric report: %v", err)
	}
	if metric.Unit != "metric" || metric.BMI != 22.9 || metric.Category != CategoryNormal {
		t.Fatalf("metric report = %+v", metric)
	}

	imperial, err := BuildReport(Input{Pounds: 154, Inches: 69})
	if err != nil {
		t.Fatalf("imperial report: %v", err)
	}
	if imperial.Unit != "imperial" || imperial.BMI != 22.7 {
		t.Fatalf("imperial report = %+v", imperial)
	}
}

func TestRunPlain(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"--kg", "70", "--cm", "175"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "BMI 22.9 (normal)") {
		t.Fatalf("stdout = %q", out.String())
	}
}

func TestRunJSON(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"--lb", "154", "--in", "69", "--json"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %q", code, errOut.String())
	}
	var report Report
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if report.Category != CategoryNormal || report.Unit != "imperial" {
		t.Fatalf("report = %+v", report)
	}
}

func TestRunErrors(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"--kg", "70"}, &out, &errOut); code != 1 {
		t.Fatalf("incomplete pair exit = %d", code)
	}
	out.Reset()
	errOut.Reset()
	if code := run([]string{"--nope"}, &out, &errOut); code != 2 {
		t.Fatalf("bad flag exit = %d", code)
	}
}
