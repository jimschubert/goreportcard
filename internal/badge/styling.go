package badge

import (
	"fmt"

	"github.com/jimschubert/goreportcard/internal/check"
)

func ForGradeAndStyle(grade check.Grade, style string) string {
	return fmt.Sprintf("https://img.shields.io/badge/go%%20report-%s-%s.svg?style=%s", grade, colorForGrade(grade), style)
}

func colorForGrade(grade check.Grade) string {
	switch grade {
	case check.GradeAPlus:
		return "brightgreen"
	case check.GradeA:
		return "green"
	case check.GradeB:
		return "yellowgreen"
	case check.GradeC:
		return "yellow"
	case check.GradeD:
		return "orange"
	case check.GradeE, check.GradeF:
		return "red"
	default:
		return ""
	}
}
