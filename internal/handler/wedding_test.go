package handler

import "testing"

func TestValidScheduleTime(t *testing.T) {
	tests := []struct {
		value string
		want  bool
	}{
		{value: "00:00", want: true},
		{value: "15:30", want: true},
		{value: "23:59", want: true},
		{value: "24:00", want: false},
		{value: "15:60", want: false},
		{value: "9:00", want: false},
		{value: "", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			if got := validScheduleTime(tt.value); got != tt.want {
				t.Fatalf("validScheduleTime(%q) = %v, want %v", tt.value, got, tt.want)
			}
		})
	}
}
