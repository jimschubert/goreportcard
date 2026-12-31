package badge

import (
	"testing"

	"github.com/jimschubert/goreportcard/internal/check"
)

func TestForGradeAndStyle(t *testing.T) {
	type args struct {
		grade check.Grade
		style string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "A+ / flat",
			args: args{grade: check.GradeAPlus, style: "flat"},
			want: "https://img.shields.io/badge/go%20report-A+-brightgreen.svg?style=flat",
		},
		{
			name: "A+ / custom style",
			args: args{grade: check.GradeAPlus, style: "custom-style"},
			want: "https://img.shields.io/badge/go%20report-A+-brightgreen.svg?style=custom-style",
		},
		{
			name: "A / flat",
			args: args{grade: check.GradeA, style: "flat"},
			want: "https://img.shields.io/badge/go%20report-A-green.svg?style=flat",
		},
		{
			name: "A / custom style",
			args: args{grade: check.GradeA, style: "custom-style"},
			want: "https://img.shields.io/badge/go%20report-A-green.svg?style=custom-style",
		},
		{
			name: "B / flat",
			args: args{grade: check.GradeB, style: "flat"},
			want: "https://img.shields.io/badge/go%20report-B-yellowgreen.svg?style=flat",
		},
		{
			name: "B / custom style",
			args: args{grade: check.GradeB, style: "custom-style"},
			want: "https://img.shields.io/badge/go%20report-B-yellowgreen.svg?style=custom-style",
		},
		{
			name: "C / flat",
			args: args{grade: check.GradeC, style: "flat"},
			want: "https://img.shields.io/badge/go%20report-C-yellow.svg?style=flat",
		},

		{
			name: "C / custom style",
			args: args{grade: check.GradeC, style: "custom-style"},
			want: "https://img.shields.io/badge/go%20report-C-yellow.svg?style=custom-style",
		},
		{
			name: "D / flat",
			args: args{grade: check.GradeD, style: "flat"},
			want: "https://img.shields.io/badge/go%20report-D-orange.svg?style=flat",
		},
		{
			name: "D / custom style",
			args: args{grade: check.GradeD, style: "custom-style"},
			want: "https://img.shields.io/badge/go%20report-D-orange.svg?style=custom-style",
		},
		{
			name: "E / flat",
			args: args{grade: check.GradeE, style: "flat"},
			want: "https://img.shields.io/badge/go%20report-E-red.svg?style=flat",
		},
		{
			name: "E / custom style",
			args: args{grade: check.GradeE, style: "custom-style"},
			want: "https://img.shields.io/badge/go%20report-E-red.svg?style=custom-style",
		},
		{
			name: "F / flat",
			args: args{grade: check.GradeF, style: "flat"},
			want: "https://img.shields.io/badge/go%20report-F-red.svg?style=flat",
		},
		{
			name: "F / custom style",
			args: args{grade: check.GradeF, style: "custom-style"},
			want: "https://img.shields.io/badge/go%20report-F-red.svg?style=custom-style",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ForGradeAndStyle(tt.args.grade, tt.args.style); got != tt.want {
				t.Errorf("ForGradeAndStyle() = %v, want %v", got, tt.want)
			}
		})
	}
}
